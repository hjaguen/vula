package actions

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/vula-os/vula/internal/ai"
)

const systemPlannerPrompt = `You are the Vula OS Action Planner integrated into Ubuntu 24.04 LTS.
Vula HAS FULL NATIVE CAPABILITIES to execute desktop actions.

Your ONLY task is to return a raw JSON ActionPlan object for the user's request.

Example Output 1 (Adjust Brightness):
{
  "summary": "Ajustar brillo al 40%",
  "actions": [
    {
      "type": "control_system",
      "description": "Ajustar brillo al 40%",
      "setting": "brightness",
      "value": "40%"
    }
  ]
}

Example Output 2 (Launch App):
{
  "summary": "Abrir Visual Studio Code",
  "actions": [
    {
      "type": "launch_app",
      "description": "Abrir VS Code",
      "app": "code"
    }
  ]
}

Example Output 3 (Move File):
{
  "summary": "Mover informe a Documentos",
  "actions": [
    {
      "type": "manage_files",
      "description": "Mover archivo",
      "operation": "move",
      "source": "~/Downloads/informe.pdf",
      "destination": "~/Documents/informe.pdf"
    }
  ]
}

Allowed Enum Values:
- "type": "launch_app", "manage_files", "control_system", "process_control", "search"
- "setting": "brightness", "volume", "theme", "theme_create", "night_light", "screenshot", "lock", "tiling", "gaps", "font", "font_size", "convert_media", "webapp"
- Note: Use "theme" to apply an existing theme (e.g. tokyonight, nord), and "theme_create" with an aesthetic description when the user asks to create/generate a new theme.
- "operation": "move", "copy", "mkdir", "terminate", "find"

CRITICAL: Return ONLY valid unadorned JSON. No markdown backticks, no explanatory chat, no disclaimers.`

// IsActionCandidate returns true when natural-language text likely requests an OS or theme action
func IsActionCandidate(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	if lower == "" {
		return false
	}
	prefixes := []string{"vula do", "haz ", "hazme ", "crea ", "crear ", "genera ", "generar ", "cambia ", "cambiar ", "sube ", "baja ", "ajusta ", "abre ", "cierra ", "pon "}
	for _, p := range prefixes {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}
	keywords := []string{"brillo", "volumen", "tema", "theme", "bloquea", "mueve ", "captura", "screenshot", "webapp", "fuente"}
	for _, k := range keywords {
		if strings.Contains(lower, k) {
			return true
		}
	}
	return false
}

// ParseIntent translates a natural language instruction into a validated ActionPlan
func ParseIntent(ctx context.Context, client *ai.Client, userPrompt string) (*ActionPlan, error) {
	trimmedPrompt := strings.TrimSpace(userPrompt)
	if trimmedPrompt == "" {
		return nil, fmt.Errorf("empty instruction")
	}

	prompt := fmt.Sprintf("User Request: \"%s\"\n\nGenerate the JSON ActionPlan now:", trimmedPrompt)
	resp, err := client.AskTaskWithSystemPrompt(ctx, prompt, systemPlannerPrompt, "suggest_command", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to parse intent with AI: %w", err)
	}

	cleaned := extractJSON(resp)
	repaired := repairJSON(cleaned)

	var plan ActionPlan
	if err := json.Unmarshal([]byte(repaired), &plan); err != nil {
		return nil, fmt.Errorf("AI returned invalid action JSON payload: %w (raw response: %s)", err, resp)
	}

	sanitizeActionPlan(&plan, trimmedPrompt)

	if len(plan.Actions) == 0 {
		return nil, fmt.Errorf("no executable actions found for prompt: \"%s\"", userPrompt)
	}

	return &plan, nil
}

func sanitizeActionPlan(plan *ActionPlan, originalPrompt string) {
	lowerPrompt := strings.ToLower(originalPrompt)
	if plan.OriginalPrompt == "" {
		plan.OriginalPrompt = originalPrompt
	}
	if plan.Summary == "" || strings.Contains(plan.Summary, "...") {
		plan.Summary = fmt.Sprintf("Ejecutar acción: %s", originalPrompt)
	}

	for i := range plan.Actions {
		act := &plan.Actions[i]

		// Normalize invented action types (e.g. "manage_tech_theme") when setting is a system setting
		lowerType := strings.ToLower(string(act.Type))
		if strings.Contains(lowerType, "theme") || act.Setting == "theme" || act.Setting == "theme_create" {
			act.Type = ActionTypeControlSystem
		} else if act.Type != ActionTypeLaunchApp && act.Type != ActionTypeManageFiles &&
			act.Type != ActionTypeControlSystem && act.Type != ActionTypeProcessControl && act.Type != ActionTypeSearch {
			if act.Setting != "" {
				act.Type = ActionTypeControlSystem
			}
		}

		// Sanitize setting field if model echoed enum strings like "volume|brightness|..."
		if strings.Contains(act.Setting, "|") || act.Setting == "" {
			if strings.Contains(lowerPrompt, "fuente") || strings.Contains(lowerPrompt, "font") {
				if strings.Contains(lowerPrompt, "tamaño") || strings.Contains(lowerPrompt, "size") || strings.Contains(lowerPrompt, "pt") {
					act.Setting = "font_size"
				} else {
					act.Setting = "font"
				}
			} else if strings.Contains(lowerPrompt, "convertir") || strings.Contains(lowerPrompt, "video") || strings.Contains(lowerPrompt, "mp4") || strings.Contains(lowerPrompt, "webm") {
				act.Setting = "convert_media"
			} else if strings.Contains(lowerPrompt, "app web") || strings.Contains(lowerPrompt, "webapp") {
				act.Setting = "webapp"
			} else if strings.Contains(lowerPrompt, "brillo") || strings.Contains(lowerPrompt, "pantalla") {
				act.Setting = "brightness"
			} else if strings.Contains(lowerPrompt, "volumen") || strings.Contains(lowerPrompt, "audio") || strings.Contains(lowerPrompt, "sonido") {
				act.Setting = "volume"
			} else if strings.Contains(lowerPrompt, "tema") || strings.Contains(lowerPrompt, "theme") || strings.Contains(lowerPrompt, "modo") {
				if strings.Contains(lowerPrompt, "crea") || strings.Contains(lowerPrompt, "nuevo") || strings.Contains(lowerPrompt, "genera") {
					act.Setting = "theme_create"
					if act.Value == "" {
						act.Value = originalPrompt
					}
				} else {
					act.Setting = "theme"
				}
			} else if strings.Contains(lowerPrompt, "luz") || strings.Contains(lowerPrompt, "noche") {
				act.Setting = "night_light"
			} else if strings.Contains(lowerPrompt, "captura") || strings.Contains(lowerPrompt, "screenshot") {
				act.Setting = "screenshot"
			} else if strings.Contains(lowerPrompt, "bloquea") || strings.Contains(lowerPrompt, "lock") {
				act.Setting = "lock"
			} else if strings.Contains(lowerPrompt, "tiling") {
				act.Setting = "tiling"
			} else if strings.Contains(lowerPrompt, "espacio") || strings.Contains(lowerPrompt, "gap") {
				act.Setting = "gaps"
			}
		}

		// Sanitize description if model left "..."
		if act.Description == "" || strings.Contains(act.Description, "...") {
			switch act.Type {
			case ActionTypeLaunchApp:
				act.Description = fmt.Sprintf("Abrir aplicación %s", act.App)
			case ActionTypeControlSystem:
				act.Description = fmt.Sprintf("Ajustar %s a %s", act.Setting, act.Value)
			case ActionTypeManageFiles:
				act.Description = fmt.Sprintf("%s %s -> %s", act.Operation, act.Source, act.Destination)
			case ActionTypeProcessControl:
				act.Description = fmt.Sprintf("%s proceso %s", act.Operation, act.App)
			case ActionTypeSearch:
				act.Description = fmt.Sprintf("Buscar %s", act.Query)
			default:
				act.Description = originalPrompt
			}
		}
	}
}

func extractJSON(input string) string {
	cleaned := strings.TrimSpace(input)

	// Strip markdown block markers if present
	if strings.Contains(cleaned, "```") {
		lines := strings.Split(cleaned, "\n")
		var codeLines []string
		inBlock := false
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "```") {
				inBlock = !inBlock
				continue
			}
			if inBlock {
				codeLines = append(codeLines, line)
			}
		}
		if len(codeLines) > 0 {
			cleaned = strings.Join(codeLines, "\n")
		}
	}

	// Find first '{' and last '}'
	start := strings.Index(cleaned, "{")
	end := strings.LastIndex(cleaned, "}")
	if start != -1 && end != -1 && end > start {
		return cleaned[start : end+1]
	}

	return cleaned
}

func repairJSON(input string) string {
	var sb strings.Builder
	inString := false
	escaped := false
	for _, r := range input {
		if r == '"' && !escaped {
			inString = !inString
			sb.WriteRune(r)
			escaped = false
			continue
		}
		if escaped {
			escaped = false
			sb.WriteRune(r)
			continue
		}
		if r == '\\' {
			escaped = true
			sb.WriteRune(r)
			continue
		}
		if inString && r == '\n' {
			sb.WriteString("\\n")
			continue
		}
		if inString && r == '\r' {
			continue
		}
		sb.WriteRune(r)
	}
	return sb.String()
}
