package config

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/shivanibaskar/agystatus/internal/theme"
)

// Config is the user configuration stored at ~/.config/agystatus/config.toml.
type Config struct {
	Preset       string         `toml:"preset"`
	Theme        string         `toml:"theme"`
	Style        theme.Style    `toml:"style"`
	NerdFont     bool           `toml:"nerd_font"`
	MaxWidth     int            `toml:"max_width,omitempty"`
	Lines        [][]string     `toml:"lines"`
	Custom       []CustomWidget `toml:"custom,omitempty"`
	ContextBar   bool           `toml:"context_bar"`
	ShowSubagent bool           `toml:"show_subagent_cost"`
}

// CustomWidget defines a user-supplied shell command widget.
type CustomWidget struct {
	ID         string `toml:"id"`
	Command    string `toml:"command"`
	Icon       string `toml:"icon,omitempty"`
	CacheTTLMs int    `toml:"cache_ttl_ms,omitempty"`
	Priority   int    `toml:"priority,omitempty"`
	Color      string `toml:"color,omitempty"` // "accent", "secondary", "info", "good", "warn", "crit"
}

// PresetInfo describes a curated built-in preset.
type PresetInfo struct {
	Name        string
	Description string
	Config      Config
}

// Presets returns the 5 curated built-in presets in display order.
func Presets() []PresetInfo {
	return []PresetInfo{
		{
			Name:        "powerline",
			Description: "Crisp Powerline pills: model, git, context bar, quota & cost",
			Config: Config{
				Preset:       "powerline",
				Theme:        "catppuccin",
				Style:        theme.StylePowerline,
				NerdFont:     true,
				ContextBar:   true,
				ShowSubagent: true,
				Lines: [][]string{
					{"model", "agent", "dir", "git", "context", "quota", "cost"},
				},
			},
		},
		{
			Name:        "minimal",
			Description: "Clean pipe-separated status line with zero Nerd Font requirement",
			Config: Config{
				Preset:       "minimal",
				Theme:        "tokyo-night",
				Style:        theme.StylePipe,
				NerdFont:     false,
				ContextBar:   false,
				ShowSubagent: false,
				Lines: [][]string{
					{"model", "git", "context", "quota"},
				},
			},
		},
		{
			Name:        "developer",
			Description: "Two-line full telemetry: workspace/git/speed + model/context/quota/cost",
			Config: Config{
				Preset:       "developer",
				Theme:        "tokyo-night",
				Style:        theme.StyleRound,
				NerdFont:     true,
				ContextBar:   true,
				ShowSubagent: true,
				Lines: [][]string{
					{"model", "agent", "context", "quota", "speed"},
					{"dir", "git", "cost"},
				},
			},
		},
		{
			Name:        "quota-guard",
			Description: "Focused on context ceiling, quota pace/reset & session spend",
			Config: Config{
				Preset:       "quota-guard",
				Theme:        "gruvbox",
				Style:        theme.StylePowerline,
				NerdFont:     true,
				ContextBar:   true,
				ShowSubagent: true,
				Lines: [][]string{
					{"model", "context", "quota", "cost", "speed"},
				},
			},
		},
		{
			Name:        "compact",
			Description: "Ultra-tight layout built for narrow tmux splits & IDE panes",
			Config: Config{
				Preset:       "compact",
				Theme:        "nord",
				Style:        theme.StylePlain,
				NerdFont:     false,
				ContextBar:   false,
				ShowSubagent: false,
				Lines: [][]string{
					{"model", "git", "context", "quota"},
				},
			},
		},
	}
}

// ByPreset returns a copy of the named preset config, defaulting to "powerline".
func ByPreset(name string) Config {
	for _, p := range Presets() {
		if p.Name == name {
			return cloneConfig(p.Config)
		}
	}
	return cloneConfig(Presets()[0].Config)
}

// Default returns the default configuration.
func Default() Config {
	return ByPreset("powerline")
}

// DefaultPath returns ~/.config/agystatus/config.toml (respecting XDG_CONFIG_HOME).
func DefaultPath() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "agystatus", "config.toml")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "agystatus.toml"
	}
	return filepath.Join(home, ".config", "agystatus", "config.toml")
}

// Load reads config from path, returning Default() if the file does not exist.
func Load(path string) (Config, error) {
	if path == "" {
		path = DefaultPath()
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Default(), nil
		}
		return Default(), err
	}
	cfg := Default()
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return Default(), err
	}
	if len(cfg.Lines) == 0 {
		cfg.Lines = Default().Lines
	}
	if cfg.Style == "" {
		cfg.Style = theme.StylePowerline
	}
	return cfg, nil
}

// Save writes config atomically to path.
func Save(path string, cfg Config) error {
	if path == "" {
		path = DefaultPath()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.WriteString("# agystatus configuration — edit directly or run `agystatus` for the live TUI\n\n")
	enc := toml.NewEncoder(&buf)
	if err := enc.Encode(cfg); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func cloneConfig(c Config) Config {
	out := c
	if c.Lines != nil {
		out.Lines = make([][]string, len(c.Lines))
		for i, line := range c.Lines {
			out.Lines[i] = append([]string(nil), line...)
		}
	}
	if c.Custom != nil {
		out.Custom = append([]CustomWidget(nil), c.Custom...)
	}
	return out
}
