package widgets

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DirWidget renders the current workspace directory with smart path shortening.
type DirWidget struct{}

func (DirWidget) ID() string           { return "dir" }
func (DirWidget) Label() string        { return "Directory" }
func (DirWidget) Description() string  { return "Active workspace path (smartly shortened)" }
func (DirWidget) DefaultPriority() int { return 65 }

func (DirWidget) Render(rc RenderContext) *Segment {
	dir := rc.Input.EffectiveDir()
	if dir == "" {
		return nil
	}

	home, _ := os.UserHomeDir()
	display := dir
	if home != "" && strings.HasPrefix(display, home) {
		display = "~" + strings.TrimPrefix(display, home)
	}

	base := filepath.Base(dir)
	if base == "" || base == "." || base == string(filepath.Separator) {
		base = display
	}

	fullPath := shortenPath(display, 2)
	return &Segment{
		ID:       "dir",
		Full:     fmt.Sprintf("%s %s", rc.Icons.Dir, fullPath),
		Compact:  fmt.Sprintf("%s %s", rc.Icons.Dir, base),
		Icon:     base,
		Priority: 65,
		Role:     RoleSecondary,
		AltBg:    true,
	}
}

// shortenPath keeps the last keepTail segments full and abbreviates parent segments to 1 char.
func shortenPath(p string, keepTail int) string {
	parts := strings.Split(filepath.ToSlash(p), "/")
	if len(parts) <= keepTail+1 {
		return p
	}
	out := make([]string, 0, len(parts))
	cutoff := len(parts) - keepTail
	for i, seg := range parts {
		if i < cutoff && len(seg) > 1 && seg != "~" {
			out = append(out, seg[:1])
		} else {
			out = append(out, seg)
		}
	}
	return strings.Join(out, "/")
}
