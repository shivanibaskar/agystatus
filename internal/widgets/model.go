package widgets

import (
	"fmt"
	"strings"
)

// ModelWidget renders the active model name and effort/thinking level.
type ModelWidget struct{}

func (ModelWidget) ID() string           { return "model" }
func (ModelWidget) Label() string        { return "Model" }
func (ModelWidget) Description() string  { return "Active AI model & effort level" }
func (ModelWidget) DefaultPriority() int { return 95 }

func (ModelWidget) Render(rc RenderContext) *Segment {
	if rc.Input == nil || rc.Input.Model == nil {
		return nil
	}
	m := rc.Input.Model
	name := strings.TrimSpace(m.DisplayName)
	if name == "" {
		name = strings.TrimSpace(m.ID)
	}
	if name == "" {
		return nil
	}

	effortFull, effortShort := formatEffort(m.Effort)
	shortName := shortenModel(name)

	full := fmt.Sprintf("%s %s", rc.Icons.Model, name)
	if effortFull != "" && !strings.Contains(strings.ToLower(name), strings.ToLower(effortFull)) {
		full = fmt.Sprintf("%s %s (%s)", rc.Icons.Model, name, effortFull)
	}

	compact := fmt.Sprintf("%s %s", rc.Icons.Model, shortName)
	if effortShort != "" {
		compact = fmt.Sprintf("%s %s·%s", rc.Icons.Model, shortName, effortShort)
	}

	icon := shortName
	if len(icon) > 6 {
		icon = icon[:6]
	}

	return &Segment{
		ID:       "model",
		Full:     full,
		Compact:  compact,
		Icon:     icon,
		Priority: 95,
		Role:     RoleAccent,
		Bold:     true,
	}
}

func formatEffort(effort string) (full string, short string) {
	switch strings.ToLower(strings.TrimSpace(effort)) {
	case "low":
		return "Low", "L"
	case "medium", "med":
		return "Med", "M"
	case "high":
		return "High", "H"
	case "xhigh", "extra", "max":
		return "Max", "X"
	default:
		return "", ""
	}
}

func shortenModel(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "neon"):
		return "Neon"
	case strings.Contains(lower, "carbon"):
		return "Carbon"
	case strings.Contains(lower, "hydrogen"):
		return "Hydrogen"
	case strings.Contains(lower, "orchestrator"):
		return "Orch"
	case strings.Contains(lower, "opus"):
		return "Opus"
	case strings.Contains(lower, "sonnet"):
		return "Sonnet"
	case strings.Contains(lower, "haiku"):
		return "Haiku"
	case strings.Contains(lower, "flash"):
		return "Flash"
	case strings.Contains(lower, "pro"):
		return "Pro"
	}
	// Strip verbose prefixes like "Gemini 4 " or "Claude 3.7 "
	parts := strings.Fields(name)
	if len(parts) >= 2 {
		return parts[len(parts)-1]
	}
	return name
}
