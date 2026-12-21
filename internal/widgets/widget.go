package widgets

import (
	"context"

	"github.com/shivanibaskar/agystatus/internal/config"
	"github.com/shivanibaskar/agystatus/internal/payload"
	"github.com/shivanibaskar/agystatus/internal/theme"
)

// Role maps a segment to a semantic color in the active theme palette.
type Role int

const (
	RoleBase Role = iota
	RoleAccent
	RoleSecondary
	RoleInfo
	RoleGood
	RoleWarn
	RoleCrit
)

// Segment is the responsive output of a single widget.
// The renderer chooses Full, Compact, or Icon depending on available terminal_width,
// or drops the lowest-priority segments cleanly if space is still tight.
type Segment struct {
	ID       string
	Full     string // Preferred rich text (e.g. "Gemini 4 Neon (High)")
	Compact  string // Medium width text (e.g. "Neon·H")
	Icon     string // Ultra-compact text (e.g. "N")
	Priority int    // Higher = kept longer when terminal shrinks (1..100)
	Role     Role
	Bold     bool
	AltBg    bool
}

// RenderContext provides everything a widget needs to render.
type RenderContext struct {
	Ctx     context.Context
	Input   *payload.Input
	Config  config.Config
	Palette theme.Palette
	Icons   theme.IconSet
	// DisableExternal prevents spawning subprocesses (used for deterministic benchmarks/tests).
	DisableExternal bool
}

// Widget is the plugin interface for built-in and community widgets.
// Returning nil cleanly hides the widget (never renders "?" or empty pills).
type Widget interface {
	ID() string
	Label() string
	Description() string
	DefaultPriority() int
	Render(rc RenderContext) *Segment
}

// Registry holds all built-in widgets in canonical display order.
var builtins = []Widget{
	ModelWidget{},
	AgentWidget{},
	DirWidget{},
	GitWidget{},
	ContextWidget{},
	QuotaWidget{},
	CostWidget{},
	TitleWidget{},
	SpeedWidget{},
}

var byID = func() map[string]Widget {
	m := make(map[string]Widget, len(builtins))
	for _, w := range builtins {
		m[w.ID()] = w
	}
	return m
}()

// All returns all built-in widgets in display order.
func All() []Widget {
	out := make([]Widget, len(builtins))
	copy(out, builtins)
	return out
}

// Resolve returns a widget by ID, checking both built-in and user custom shell widgets.
func Resolve(id string, cfg config.Config) Widget {
	if w, ok := byID[id]; ok {
		return w
	}
	for _, cw := range cfg.Custom {
		if cw.ID == id {
			return CustomShellWidget{Spec: cw}
		}
	}
	return nil
}
