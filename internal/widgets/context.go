package widgets

import (
	"fmt"
	"math"
	"strings"
)

// ContextWidget renders context window usage %, optional visual bar, and >200k warning.
type ContextWidget struct{}

func (ContextWidget) ID() string           { return "context" }
func (ContextWidget) Label() string        { return "Context Window" }
func (ContextWidget) Description() string  { return "Context usage %, gradient bar & 200k alert" }
func (ContextWidget) DefaultPriority() int { return 90 }

func (ContextWidget) Render(rc RenderContext) *Segment {
	pct, ok := rc.Input.EffectiveUsedPct()
	if !ok {
		return nil
	}

	exceeds200k := rc.Input.Exceeds200kTokens != nil && *rc.Input.Exceeds200kTokens
	role := RoleGood
	if pct >= 80 || exceeds200k {
		role = RoleCrit
	} else if pct >= 55 {
		role = RoleWarn
	}

	warnSuffix := ""
	if exceeds200k {
		warnSuffix = " " + rc.Icons.Warn + "200k+"
	}

	pctStr := fmt.Sprintf("%.0f%%", math.Round(pct))
	var full string
	if rc.Config.ContextBar {
		bar := renderBar(pct, 8)
		full = fmt.Sprintf("%s %s %s%s", rc.Icons.Context, bar, pctStr, warnSuffix)
	} else {
		full = fmt.Sprintf("%s %s%s", rc.Icons.Context, pctStr, warnSuffix)
	}

	compact := fmt.Sprintf("%s %s", rc.Icons.Context, pctStr)
	if exceeds200k {
		compact += "!"
	}

	return &Segment{
		ID:       "context",
		Full:     full,
		Compact:  compact,
		Icon:     pctStr,
		Priority: 90,
		Role:     role,
		Bold:     role == RoleCrit,
	}
}

func renderBar(pct float64, width int) string {
	filled := int(math.Round(pct / 100.0 * float64(width)))
	if filled < 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}
