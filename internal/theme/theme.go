package theme

import (
	"fmt"
	"strconv"
	"strings"
)

// RGB represents a 24-bit color.
type RGB struct {
	R, G, B uint8
}

// Palette defines semantic colors for statusline segments and thresholds.
type Palette struct {
	Name       string
	BgBase     RGB // Default segment background
	BgAlt      RGB // Alternate segment background for contrast
	FgBase     RGB // Primary text on BgBase
	FgDark     RGB // Dark text for bright accent pills
	FgMuted    RGB // Subtle separators and secondary labels
	Accent     RGB // Model / primary highlight
	Secondary  RGB // Git / workspace accent
	Info       RGB // Agent / speed / misc highlight
	Good       RGB // Healthy context / quota
	Warn       RGB // Medium threshold (55-79%)
	Crit       RGB // Critical threshold (80%+)
}

// Style defines how segments are joined visually.
type Style string

const (
	StylePowerline Style = "powerline"
	StyleRound     Style = "round"
	StylePipe      Style = "pipe"
	StylePlain     Style = "plain"
)

// AllStyles lists available rendering styles in display order.
var AllStyles = []Style{StylePowerline, StyleRound, StylePipe, StylePlain}

// Builtin palettes (5 crisp, curated palettes).
var palettes = map[string]Palette{
	"catppuccin": {
		Name:      "catppuccin",
		BgBase:    mustHex("#313244"),
		BgAlt:     mustHex("#45475a"),
		FgBase:    mustHex("#cdd6f4"),
		FgDark:    mustHex("#1e1e2e"),
		FgMuted:   mustHex("#9399b2"),
		Accent:    mustHex("#cba6f7"), // Mauve
		Secondary: mustHex("#89b4fa"), // Blue
		Info:      mustHex("#94e2d5"), // Teal
		Good:      mustHex("#a6e3a1"), // Green
		Warn:      mustHex("#f9e2af"), // Yellow
		Crit:      mustHex("#f38ba8"), // Red
	},
	"tokyo-night": {
		Name:      "tokyo-night",
		BgBase:    mustHex("#24283b"),
		BgAlt:     mustHex("#414868"),
		FgBase:    mustHex("#c0caf5"),
		FgDark:    mustHex("#1a1b26"),
		FgMuted:   mustHex("#7aa2f7"),
		Accent:    mustHex("#bb9af7"),
		Secondary: mustHex("#7aa2f7"),
		Info:      mustHex("#7dcfff"),
		Good:      mustHex("#9ece6a"),
		Warn:      mustHex("#e0af68"),
		Crit:      mustHex("#f7768e"),
	},
	"nord": {
		Name:      "nord",
		BgBase:    mustHex("#3b4252"),
		BgAlt:     mustHex("#4c566a"),
		FgBase:    mustHex("#eceff4"),
		FgDark:    mustHex("#2e3440"),
		FgMuted:   mustHex("#d8dee9"),
		Accent:    mustHex("#88c0d0"),
		Secondary: mustHex("#81a1c1"),
		Info:      mustHex("#8fbcbb"),
		Good:      mustHex("#a3be8c"),
		Warn:      mustHex("#ebcb8b"),
		Crit:      mustHex("#bf616a"),
	},
	"gruvbox": {
		Name:      "gruvbox",
		BgBase:    mustHex("#3c3836"),
		BgAlt:     mustHex("#504945"),
		FgBase:    mustHex("#ebdbb2"),
		FgDark:    mustHex("#282828"),
		FgMuted:   mustHex("#a89984"),
		Accent:    mustHex("#d3869b"),
		Secondary: mustHex("#83a598"),
		Info:      mustHex("#8ec07c"),
		Good:      mustHex("#b8bb26"),
		Warn:      mustHex("#fabd2f"),
		Crit:      mustHex("#fb4934"),
	},
	"ansi": {
		Name:      "ansi",
		BgBase:    mustHex("#262626"),
		BgAlt:     mustHex("#3a3a3a"),
		FgBase:    mustHex("#e4e4e4"),
		FgDark:    mustHex("#121212"),
		FgMuted:   mustHex("#8a8a8a"),
		Accent:    mustHex("#5fafd7"),
		Secondary: mustHex("#87afff"),
		Info:      mustHex("#5fd7d7"),
		Good:      mustHex("#5fd787"),
		Warn:      mustHex("#ffd75f"),
		Crit:      mustHex("#ff5f5f"),
	},
}

// Names returns all built-in theme names in canonical order.
func Names() []string {
	return []string{"catppuccin", "tokyo-night", "nord", "gruvbox", "ansi"}
}

// Get returns a palette by name, falling back to catppuccin.
func Get(name string) Palette {
	if p, ok := palettes[strings.ToLower(strings.TrimSpace(name))]; ok {
		return p
	}
	return palettes["catppuccin"]
}

// ANSI escape builders (zero external deps, works even when stdout is piped).
func Fg(c RGB) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", c.R, c.G, c.B)
}

func Bg(c RGB) string {
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", c.R, c.G, c.B)
}

const (
	Reset = "\x1b[0m"
	Bold  = "\x1b[1m"
	Dim   = "\x1b[2m"
)

// Icons returns either Nerd Font glyphs or clean Unicode/ASCII fallbacks.
type IconSet struct {
	Model     string
	Dir       string
	Git       string
	Context   string
	Quota     string
	Cost      string
	Agent     string
	Speed     string
	Warn      string
	PowerSep  string
	RoundL    string
	RoundR    string
	PipeSep   string
}

func Icons(nerdFont bool) IconSet {
	if nerdFont {
		return IconSet{
			Model:    "\uf0e7", // nf-fa-bolt
			Dir:      "\uf07c", // nf-fa-folder_open
			Git:      "\ue0a0", // nf-pl-branch
			Context:  "\uf2db", // nf-fa-microchip
			Quota:    "\uf017", // nf-fa-clock_o
			Cost:     "$",
			Agent:    "\uf544", // nf-fa-robot
			Speed:    "\uf0e4", // nf-fa-tachometer
			Warn:     "\uf071", // nf-fa-warning
			PowerSep: "\ue0b0", // Powerline right triangle
			RoundL:   "\ue0b6", // Powerline round left
			RoundR:   "\ue0b4", // Powerline round right
			PipeSep:  "│",
		}
	}
	return IconSet{
		Model:    "✦",
		Dir:      "▸",
		Git:      "⎇",
		Context:  "◔",
		Quota:    "◷",
		Cost:     "$",
		Agent:    "⚙",
		Speed:    "⚡",
		Warn:     "!",
		PowerSep: "▶",
		RoundL:   "",
		RoundR:   "",
		PipeSep:  "│",
	}
}

func mustHex(s string) RGB {
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return RGB{}
	}
	r, _ := strconv.ParseUint(s[0:2], 16, 8)
	g, _ := strconv.ParseUint(s[2:4], 16, 8)
	b, _ := strconv.ParseUint(s[4:6], 16, 8)
	return RGB{R: uint8(r), G: uint8(g), B: uint8(b)}
}
