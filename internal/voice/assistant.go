package voice

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/vula-os/vula/internal/actions"
	"github.com/vula-os/vula/internal/ai"
	"github.com/vula-os/vula/internal/config"
)

type Assistant struct {
	cfg         *config.Config
	voiceEngine *Engine
	aiClient    *ai.Client
}

func NewAssistant(cfg *config.Config) *Assistant {
	return &Assistant{
		cfg:         cfg,
		voiceEngine: NewEngine(cfg),
		aiClient:    ai.NewClient(cfg),
	}
}

func sendAssistantNotification(icon, title, body string, expireMs int) {
	_ = exec.Command("notify-send", "-a", "Vula AI", "-i", icon, "-e", "-t", fmt.Sprintf("%d", expireMs), title, body).Start()
}

// IsExitPhrase returns true when the spoken text is a natural farewell or stop command
func IsExitPhrase(text string) bool {
	lower := strings.ToLower(strings.Trim(strings.TrimSpace(text), ".,!?¡¿ "))
	if lower == "" {
		return false
	}
	exitExact := []string{
		"salir", "terminar", "adiós", "adios", "chao", "chau",
		"stop", "detener", "hasta luego", "nos vemos", "eso es todo",
		"gracias", "muchas gracias", "listo", "listo, gracias",
		"cerrar", "cerrar conversación", "ya terminamos",
	}
	for _, phrase := range exitExact {
		if lower == phrase {
			return true
		}
	}
	exitContains := []string{
		"eso es todo", "hasta luego", "nos vemos", "ya terminamos",
		"cerrar conversación", "terminar conversación", "quiero salir",
		"gracias, chao", "muchas gracias, adiós", "muchas gracias, adios",
	}
	for _, sub := range exitContains {
		if strings.Contains(lower, sub) {
			return true
		}
	}
	return false
}

// ListenAndRespond triggers active speech capture, queries AI or OS Actions, and speaks back the answer
func (a *Assistant) ListenAndRespond(ctx context.Context, durationSec int) (string, string, error) {
	q, ans, _, err := a.ListenAndRespondWithHistory(ctx, durationSec, nil)
	return q, ans, err
}

// ListenAndRespondWithHistory captures one voice turn using multi-turn conversation history while preserving SystemPrompt
func (a *Assistant) ListenAndRespondWithHistory(ctx context.Context, durationSec int, history []ai.Message) (string, string, []ai.Message, error) {
	if durationSec <= 0 {
		durationSec = 4
	}

	tempAudio := filepath.Join(os.TempDir(), fmt.Sprintf("vula_listen_%d.wav", time.Now().UnixNano()))
	defer os.Remove(tempAudio)

	sendAssistantNotification("audio-input-microphone", "⚡ Vula AI Escuchando...", "Habla ahora con tu asistente", durationSec*1000+500)

	// 1. Record voice audio
	recordCtx, cancel := context.WithTimeout(ctx, time.Duration(durationSec+10)*time.Second)
	defer cancel()

	if err := a.voiceEngine.RecordAudio(recordCtx, tempAudio, time.Duration(durationSec)*time.Second); err != nil {
		return "", "", history, fmt.Errorf("error grabando audio: %w", err)
	}

	// 2. Transcribe voice audio with Whisper
	transcription, err := a.voiceEngine.Transcribe(ctx, tempAudio)
	if err != nil {
		return "", "", history, fmt.Errorf("error en transcripción: %w", err)
	}

	transcription = strings.TrimSpace(transcription)
	if transcription == "" {
		sendAssistantNotification("audio-input-microphone", "Vula AI", "No se detectó audio de voz en los segundos de grabación.", 2500)
		return "", "", history, fmt.Errorf("no se detectó audio de voz hablada. Habla cerca al micrófono o especifica más tiempo (ej. 'vula listen 6')")
	}

	if IsExitPhrase(transcription) {
		return transcription, "", history, nil
	}

	sendAssistantNotification("audio-input-microphone", fmt.Sprintf("🎙 \"%s\"", transcription), "Procesando intención...", 4000)

	// 3. Check if transcription is an OS action request
	if actions.IsActionCandidate(transcription) {
		actionText := strings.TrimPrefix(transcription, "vula do")
		actionText = strings.TrimPrefix(actionText, "vula")
		actionText = strings.TrimSpace(actionText)
		if actionText == "" {
			actionText = transcription
		}

		plan, planErr := actions.ParseIntent(ctx, a.aiClient, actionText)
		if planErr == nil && plan != nil && len(plan.Actions) > 0 {
			sendAssistantNotification("dialog-information", fmt.Sprintf("⚡ Acción: %s", plan.Summary), "Ejecutando acción del sistema...", 3000)
			execErr := actions.ExecutePlan(ctx, plan, a.cfg)
			if execErr == nil {
				respMsg := fmt.Sprintf("Listo, he ejecutado la acción: %s", plan.Summary)
				sendAssistantNotification("emblem-default", "✓ Acción Ejecutada", respMsg, 3500)
				_ = a.voiceEngine.Speak(ctx, respMsg)
				updated := append(history,
					ai.Message{Role: "user", Content: transcription},
					ai.Message{Role: "assistant", Content: respMsg},
				)
				return transcription, respMsg, updated, nil
			}
		}
	}

	// 4. Query AI model with SystemPrompt + multi-turn history
	systemPrompt := a.cfg.AI.SystemPrompt + "\nResponde de manera conversacional, muy concisa, precisa y amigable en 1 o 2 oraciones en español."
	messages := make([]ai.Message, 0, len(history)+1)
	messages = append(messages, history...)
	messages = append(messages, ai.Message{Role: "user", Content: transcription})

	aiResponse, err := a.aiClient.ChatWithSystemPrompt(ctx, messages, systemPrompt, "general", nil)
	if err != nil {
		return transcription, "", history, fmt.Errorf("error en respuesta de IA: %w", err)
	}

	aiResponse = strings.TrimSpace(aiResponse)
	updated := append(messages, ai.Message{Role: "assistant", Content: aiResponse})
	if len(updated) > 12 {
		updated = updated[len(updated)-12:]
	}

	sendAssistantNotification("dialog-information", fmt.Sprintf("⚡ Vula: %s", transcription), aiResponse, 4500)

	// 5. Speak response back through speakers with Piper
	_ = a.voiceEngine.Speak(ctx, aiResponse)

	return transcription, aiResponse, updated, nil
}

// StartConversation runs a continuous multi-turn voice dialogue until an exit phrase, 3 silent turns, or context cancellation
func (a *Assistant) StartConversation(ctx context.Context, durationSec int, onTurn func(role, text string)) error {
	if durationSec <= 0 {
		durationSec = 5
	}
	var history []ai.Message
	silentTurns := 0

	for {
		if ctx.Err() != nil {
			if onTurn != nil {
				onTurn("end", "Conversación finalizada.")
			}
			return nil
		}
		if onTurn != nil {
			onTurn("listening", fmt.Sprintf("Escuchando (%ds)...", durationSec))
		}
		q, ans, updated, err := a.ListenAndRespondWithHistory(ctx, durationSec, history)
		if err != nil {
			if ctx.Err() != nil {
				if onTurn != nil {
					onTurn("end", "Conversación finalizada.")
				}
				return nil
			}
			silentTurns++
			if silentTurns >= 3 {
				msg := "No detecté más voz, cierro el modo conversacional."
				if onTurn != nil {
					onTurn("system", msg)
					onTurn("end", "Conversación finalizada.")
				}
				_ = a.voiceEngine.Speak(ctx, msg)
				return nil
			}
			time.Sleep(300 * time.Millisecond)
			continue
		}

		silentTurns = 0
		if q != "" && IsExitPhrase(q) {
			bye := "Listo, hasta luego."
			if onTurn != nil {
				onTurn("user", q)
				onTurn("assistant", bye)
				onTurn("end", "Conversación finalizada.")
			}
			_ = a.voiceEngine.Speak(ctx, bye)
			return nil
		}

		history = updated
		if onTurn != nil {
			if q != "" {
				onTurn("user", q)
			}
			if ans != "" {
				onTurn("assistant", ans)
			}
		}
		time.Sleep(250 * time.Millisecond)
	}
}
