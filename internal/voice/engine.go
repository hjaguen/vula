package voice

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/vula-os/vula/internal/config"
)

type Engine struct {
	cfg *config.Config
}

func NewEngine(cfg *config.Config) *Engine {
	return &Engine{
		cfg: cfg,
	}
}

// RecordAudio captures audio from the default microphone for a given duration or until stopped
func (e *Engine) RecordAudio(ctx context.Context, outputFile string, maxDuration time.Duration) error {
	dir := filepath.Dir(outputFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// 16kHz, 16-bit Mono WAV format optimal for Whisper
	var cmd *exec.Cmd
	durationSec := int(maxDuration.Seconds())
	if durationSec <= 0 {
		durationSec = 4
	}

	if _, err := exec.LookPath("ffmpeg"); err == nil {
		// Use only left channel (c0) to avoid phase cancellation on laptops with inverted stereo internal mics
		cmd = exec.CommandContext(ctx, "ffmpeg", "-y", "-f", "pulse", "-i", "@DEFAULT_SOURCE@", "-af", "pan=mono|c0=c0", "-ar", "16000", "-t", fmt.Sprintf("%d", durationSec), outputFile)
	} else if _, err := exec.LookPath("pw-record"); err == nil {
		recCtx, cancel := context.WithTimeout(ctx, time.Duration(durationSec)*time.Second)
		defer cancel()
		cmd = exec.CommandContext(recCtx, "pw-record", "--rate", "16000", "--channels", "1", outputFile)
		_ = cmd.Run()
		return nil
	} else if _, err := exec.LookPath("arecord"); err == nil {
		cmd = exec.CommandContext(ctx, "arecord", "-D", "default", "-f", "S16_LE", "-r", "16000", "-c", "1", "-d", fmt.Sprintf("%d", durationSec), outputFile)
	} else {
		return fmt.Errorf("no audio recorder (ffmpeg, pw-record or arecord) found in PATH")
	}

	return cmd.Run()
}

// TestMicrophone performs a 3-second diagnostic recording and returns volume stats
func (e *Engine) TestMicrophone(ctx context.Context) (float64, error) {
	tempFile := filepath.Join(os.TempDir(), fmt.Sprintf("vula_mictest_%d.wav", time.Now().UnixNano()))
	defer os.Remove(tempFile)

	if err := e.RecordAudio(ctx, tempFile, 3*time.Second); err != nil {
		return 0, err
	}

	out, err := exec.CommandContext(ctx, "ffmpeg", "-i", tempFile, "-af", "volumedetect", "-f", "null", "-").CombinedOutput()
	if err != nil {
		return 0, nil
	}

	outStr := string(out)
	for _, line := range strings.Split(outStr, "\n") {
		if strings.Contains(line, "max_volume:") {
			parts := strings.Split(line, "max_volume:")
			if len(parts) == 2 {
				valStr := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(parts[1]), "dB"))
				var maxVol float64
				if _, err := fmt.Sscanf(valStr, "%f", &maxVol); err == nil {
					return maxVol, nil
				}
			}
		}
	}

	return 0, nil
}

// Transcribe converts recorded WAV audio file into text using Groq Whisper (if hybrid/cloud) or local Whisper
func (e *Engine) Transcribe(ctx context.Context, audioFile string) (string, error) {
	// 1. Fast Cloud STT via Groq Whisper if configured in hybrid/cloud mode
	if e.cfg != nil && e.cfg.AI.Mode != "local" {
		if groqKey, ok := e.cfg.AI.APIKeys["groq"]; ok && strings.TrimSpace(groqKey) != "" {
			if text, err := transcribeWithGroq(ctx, groqKey, audioFile); err == nil {
				return cleanTranscription(text), nil
			}
		}
	}

	// 2. Local whisper.cpp with greedy decoding (-bs 1 -bo 1) for fast CPU inference
	if whisperPath, err := exec.LookPath("whisper-cpp"); err == nil {
		modelPath := filepath.Join(os.Getenv("HOME"), ".local/share/vula/models", "ggml-base.bin")
		cmd := exec.CommandContext(ctx, whisperPath,
			"-m", modelPath,
			"-f", audioFile,
			"--no-timestamps",
			"-bs", "1",
			"-bo", "1",
			"-t", "4",
			"-l", "auto",
		)
		home := os.Getenv("HOME")
		cmd.Env = append(os.Environ(),
			fmt.Sprintf("LD_LIBRARY_PATH=%s/.local/lib:%s", home, os.Getenv("LD_LIBRARY_PATH")),
			fmt.Sprintf("PATH=%s/.local/bin:%s", home, os.Getenv("PATH")),
		)
		out, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("whisper-cpp failed: %w", err)
		}
		return cleanTranscription(string(out)), nil
	}

	// 3. Fallback to python whisper CLI
	if whisperPath, err := exec.LookPath("whisper"); err == nil {
		cmd := exec.CommandContext(ctx, whisperPath, audioFile, "--model", e.cfg.Voice.STTModel, "--output_format", "txt")
		out, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("whisper CLI failed: %w", err)
		}
		return cleanTranscription(string(out)), nil
	}

	return "", fmt.Errorf("whisper binary not found. Run 'vula install --module voice' to setup the voice stack")
}

func cleanTranscription(raw string) string {
	resText := strings.TrimSpace(raw)
	if strings.Trim(resText, ".,!?;:¡¿-_…\"' ") == "" {
		return ""
	}
	lowerRes := strings.ToLower(resText)
	switch lowerRes {
	case "[música]", "[musica]", "[blank_audio]", "(silencio)", "[silencio]", "(music)", "[gritos]", "(silence)", "[silence]":
		return ""
	}
	return resText
}

func detectPreferredLanguage() string {
	lang := strings.ToLower(os.Getenv("LANG"))
	if strings.HasPrefix(lang, "es") {
		return "es"
	}
	if strings.HasPrefix(lang, "en") {
		return "en"
	}
	return ""
}

func transcribeWithGroq(ctx context.Context, apiKey, audioFile string) (string, error) {
	f, err := os.Open(audioFile)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filepath.Base(audioFile))
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(part, f); err != nil {
		return "", err
	}
	_ = writer.WriteField("model", "whisper-large-v3-turbo")
	_ = writer.WriteField("response_format", "json")
	_ = writer.WriteField("temperature", "0")
	if lang := detectPreferredLanguage(); lang != "" {
		_ = writer.WriteField("language", lang)
	}
	if err := writer.Close(); err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.groq.com/openai/v1/audio/transcriptions", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("groq whisper status %s", resp.Status)
	}

	var parsed struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}
	return parsed.Text, nil
}

// Speak synthesizes text to speech using Piper neural TTS
func (e *Engine) Speak(ctx context.Context, text string) error {
	piperPath, err := exec.LookPath("piper")
	if err != nil {
		// Fallback to speech-dispatcher / espeak if piper is not installed yet
		if espeak, err := exec.LookPath("espeak"); err == nil {
			cmd := exec.CommandContext(ctx, espeak, text)
			return cmd.Run()
		}
		return fmt.Errorf("piper TTS binary not found")
	}

	voiceModel := filepath.Join(os.Getenv("HOME"), ".local/share/vula/voices", e.cfg.Voice.TTSVoice+".onnx")

	// Piper pipeline: echo text | piper --model voice.onnx --output-raw | aplay -r 22050 -f S16_LE -t raw
	piperCmd := exec.CommandContext(ctx, piperPath, "--model", voiceModel, "--output-raw")
	home := os.Getenv("HOME")
	piperCmd.Env = append(os.Environ(),
		fmt.Sprintf("LD_LIBRARY_PATH=%s/.local/lib:%s", home, os.Getenv("LD_LIBRARY_PATH")),
		fmt.Sprintf("PATH=%s/.local/bin:%s", home, os.Getenv("PATH")),
	)
	piperCmd.Stdin = strings.NewReader(text)

	aplayCmd := exec.CommandContext(ctx, "aplay", "-r", "22050", "-f", "S16_LE", "-t", "raw", "-")
	aplayCmd.Stdin, _ = piperCmd.StdoutPipe()

	if err := aplayCmd.Start(); err != nil {
		return err
	}
	if err := piperCmd.Run(); err != nil {
		return err
	}
	return aplayCmd.Wait()
}

// CopyToClipboard copies text to the system clipboard (Wayland or X11)
func CopyToClipboard(text string) error {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	if _, err := exec.LookPath("wl-copy"); err == nil {
		cmd := exec.Command("wl-copy", text)
		return cmd.Run()
	}
	if _, err := exec.LookPath("xclip"); err == nil {
		cmd := exec.Command("xclip", "-selection", "clipboard")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}
	if _, err := exec.LookPath("xsel"); err == nil {
		cmd := exec.Command("xsel", "--clipboard", "--input")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}
	return fmt.Errorf("no clipboard utility (wl-copy, xclip, xsel) found")
}

// TypeIntoActiveWindow copies text to clipboard and types it into the active window when supported
func TypeIntoActiveWindow(text string) error {
	if strings.TrimSpace(text) == "" {
		return nil
	}

	// Always copy to clipboard as a reliable fallback
	clipErr := CopyToClipboard(text)

	if _, err := exec.LookPath("ydotool"); err == nil {
		cmd := exec.Command("ydotool", "type", text)
		return cmd.Run()
	}

	isWayland := os.Getenv("WAYLAND_DISPLAY") != ""
	if isWayland {
		if _, err := exec.LookPath("wtype"); err == nil {
			cmd := exec.Command("wtype", text)
			return cmd.Run()
		}
		if clipErr == nil {
			return nil
		}
		return fmt.Errorf("wayland session requires ydotool or wtype for direct typing (clipboard fallback failed: %w)", clipErr)
	}

	if _, err := exec.LookPath("xdotool"); err == nil {
		cmd := exec.Command("xdotool", "type", "--delay", "10", text)
		return cmd.Run()
	}
	return clipErr
}
