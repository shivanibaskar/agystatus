package tui

import (
	"context"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/shivanibaskar/agystatus/internal/config"
	"github.com/shivanibaskar/agystatus/internal/installer"
	"github.com/shivanibaskar/agystatus/internal/payload"
	"github.com/shivanibaskar/agystatus/internal/render"
	"github.com/shivanibaskar/agystatus/internal/theme"
	"github.com/shivanibaskar/agystatus/internal/widgets"
)

type section int

const (
	secPresets section = iota
	secWidgets
	secAppearance
)

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#cba6f7"))
	tabActive    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#1e1e2e")).Background(lipgloss.Color("#cba6f7")).Padding(0, 2)
	tabInactive  = lipgloss.NewStyle().Foreground(lipgloss.Color("#a6adc8")).Padding(0, 2)
	previewBox   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#585b70")).Padding(1, 2)
	selectedRow  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#a6e3a1"))
	mutedText    = lipgloss.NewStyle().Foreground(lipgloss.Color("#7f849c"))
	statusBanner = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#a6e3a1"))
	errBanner    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#f38ba8"))
)

type model struct {
	cfg          config.Config
	cfgPath      string
	binaryPath   string
	sec          section
	cursor       int
	presets      []config.PresetInfo
	allWidgets   []widgets.Widget
	themes       []string
	previewWidth int
	highLoad     bool
	termWidth    int
	statusMsg    string
	isErr        bool
}

// Run launches the interactive live-preview configurator TUI.
func Run(cfg config.Config, cfgPath, binaryPath string) error {
	m := model{
		cfg:          cfg,
		cfgPath:      cfgPath,
		binaryPath:   binaryPath,
		presets:      config.Presets(),
		allWidgets:   widgets.All(),
		themes:       theme.Names(),
		previewWidth: 100,
		termWidth:    100,
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.termWidth = msg.Width
		if m.previewWidth > msg.Width-8 && msg.Width > 30 {
			m.previewWidth = msg.Width - 8
		}
		return m, nil

	case tea.KeyMsg:
		m.statusMsg = ""
		m.isErr = false

		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "tab", "right", "l":
			m.sec = (m.sec + 1) % 3
			m.cursor = 0
			return m, nil

		case "shift+tab", "left", "h":
			m.sec = (m.sec + 2) % 3
			m.cursor = 0
			return m, nil

		case "1":
			m.sec = secPresets
			m.cursor = 0
			return m, nil
		case "2":
			m.sec = secWidgets
			m.cursor = 0
			return m, nil
		case "3":
			m.sec = secAppearance
			m.cursor = 0
			return m, nil

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil

		case "down", "j":
			if m.cursor < m.maxCursor()-1 {
				m.cursor++
			}
			return m, nil

		case "w":
			widths := []int{110, 80, 58, 42}
			next := widths[0]
			for i, w := range widths {
				if m.previewWidth >= w {
					next = widths[(i+1)%len(widths)]
					break
				}
			}
			m.previewWidth = next
			m.statusMsg = fmt.Sprintf("Simulated pane width: %d cols", m.previewWidth)
			return m, nil

		case "d":
			m.highLoad = !m.highLoad
			if m.highLoad {
				m.statusMsg = "Preview scenario: High Load (85% ctx, 200k+, subagent, low quota)"
			} else {
				m.statusMsg = "Preview scenario: Normal Session"
			}
			return m, nil

		case "s":
			if err := config.Save(m.cfgPath, m.cfg); err != nil {
				m.statusMsg = "Save failed: " + err.Error()
				m.isErr = true
			} else {
				m.statusMsg = "Saved config to " + m.cfgPath
			}
			return m, nil

		case "i":
			if err := config.Save(m.cfgPath, m.cfg); err != nil {
				m.statusMsg = "Save failed: " + err.Error()
				m.isErr = true
				return m, nil
			}
			sp, err := installer.SettingsPath(installer.TargetAgy)
			if err != nil {
				m.statusMsg = "Install failed: " + err.Error()
				m.isErr = true
				return m, nil
			}
			bin := m.binaryPath
			if bin == "" {
				bin, _ = os.Executable()
			}
			if _, err := installer.Install(sp, bin, false); err != nil {
				m.statusMsg = "Install failed: " + err.Error()
				m.isErr = true
			} else {
				m.statusMsg = "Saved config & installed into agy (" + sp + ")"
			}
			return m, nil

		case "enter", " ":
			m.handleSelect()
			return m, nil

		case "K": // Move widget up on line 1
			if m.sec == secWidgets {
				m.moveWidget(-1)
			}
			return m, nil
		case "J": // Move widget down on line 1
			if m.sec == secWidgets {
				m.moveWidget(1)
			}
			return m, nil
		}
	}
	return m, nil
}

func (m model) maxCursor() int {
	switch m.sec {
	case secPresets:
		return len(m.presets)
	case secWidgets:
		return len(m.allWidgets)
	default:
		return 5 // Theme, Style, NerdFont, ContextBar, SubagentCost
	}
}

func (m *model) handleSelect() {
	switch m.sec {
	case secPresets:
		if m.cursor >= 0 && m.cursor < len(m.presets) {
			m.cfg = config.ByPreset(m.presets[m.cursor].Name)
			m.statusMsg = "Applied preset: " + m.presets[m.cursor].Name
		}

	case secWidgets:
		if m.cursor < 0 || m.cursor >= len(m.allWidgets) {
			return
		}
		id := m.allWidgets[m.cursor].ID()
		if m.hasWidget(id) {
			m.removeWidget(id)
		} else {
			if len(m.cfg.Lines) == 0 {
				m.cfg.Lines = [][]string{{id}}
			} else {
				m.cfg.Lines[0] = append(m.cfg.Lines[0], id)
			}
		}

	case secAppearance:
		switch m.cursor {
		case 0: // Cycle theme
			idx := 0
			for i, t := range m.themes {
				if t == m.cfg.Theme {
					idx = (i + 1) % len(m.themes)
					break
				}
			}
			m.cfg.Theme = m.themes[idx]
		case 1: // Cycle style
			idx := 0
			for i, st := range theme.AllStyles {
				if st == m.cfg.Style {
					idx = (i + 1) % len(theme.AllStyles)
					break
				}
			}
			m.cfg.Style = theme.AllStyles[idx]
		case 2:
			m.cfg.NerdFont = !m.cfg.NerdFont
		case 3:
			m.cfg.ContextBar = !m.cfg.ContextBar
		case 4:
			m.cfg.ShowSubagent = !m.cfg.ShowSubagent
		}
	}
}

func (m model) hasWidget(id string) bool {
	for _, line := range m.cfg.Lines {
		for _, w := range line {
			if w == id {
				return true
			}
		}
	}
	return false
}

func (m *model) removeWidget(id string) {
	for i, line := range m.cfg.Lines {
		filtered := make([]string, 0, len(line))
		for _, w := range line {
			if w != id {
				filtered = append(filtered, w)
			}
		}
		m.cfg.Lines[i] = filtered
	}
}

func (m *model) moveWidget(delta int) {
	if len(m.cfg.Lines) == 0 || m.cursor < 0 || m.cursor >= len(m.allWidgets) {
		return
	}
	id := m.allWidgets[m.cursor].ID()
	line := m.cfg.Lines[0]
	for i, w := range line {
		if w == id {
			j := i + delta
			if j >= 0 && j < len(line) {
				line[i], line[j] = line[j], line[i]
				m.statusMsg = fmt.Sprintf("Reordered %s", id)
			}
			return
		}
	}
}

func (m model) View() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("⚡ agystatus"))
	b.WriteString("  ")
	b.WriteString(mutedText.Render("Responsive native status line for Antigravity CLI (agy) & Claude Code"))
	b.WriteString("\n\n")

	// Live preview pane
	var mock *payload.Input
	scenario := "Normal"
	if m.highLoad {
		mock = payload.MockHighLoad(m.previewWidth)
		scenario = "High Load"
	} else {
		mock = payload.MockAgy(m.previewWidth)
	}
	rendered := render.Render(context.Background(), mock, m.cfg, render.Options{
		DisableExternal: true,
		WidthOverride:   m.previewWidth,
	})
	previewHeader := mutedText.Render(fmt.Sprintf("Live Preview  ·  %d cols  ·  %s  (press [w] width, [d] scenario)", m.previewWidth, scenario))
	boxWidth := m.previewWidth + 6
	if m.termWidth > 10 && boxWidth > m.termWidth-2 {
		boxWidth = m.termWidth - 2
	}
	b.WriteString(previewHeader + "\n")
	b.WriteString(previewBox.Width(boxWidth).Render(rendered))
	b.WriteString("\n\n")

	// Section tabs
	tabs := []string{"1 Presets", "2 Widgets", "3 Appearance"}
	for i, label := range tabs {
		if section(i) == m.sec {
			b.WriteString(tabActive.Render(label))
		} else {
			b.WriteString(tabInactive.Render(label))
		}
		b.WriteString(" ")
	}
	b.WriteString("\n\n")

	// Section body
	switch m.sec {
	case secPresets:
		for i, p := range m.presets {
			prefix := "  "
			if i == m.cursor {
				prefix = "▸ "
			}
			active := ""
			if m.cfg.Preset == p.Name {
				active = " (active)"
			}
			line := fmt.Sprintf("%s%-13s %s%s", prefix, p.Name, p.Description, active)
			if i == m.cursor {
				b.WriteString(selectedRow.Render(line))
			} else {
				b.WriteString(line)
			}
			b.WriteString("\n")
		}

	case secWidgets:
		b.WriteString(mutedText.Render("Space/Enter toggle  ·  Shift+K/J reorder on Line 1") + "\n")
		for i, w := range m.allWidgets {
			prefix := "  "
			if i == m.cursor {
				prefix = "▸ "
			}
			check := "[ ]"
			if m.hasWidget(w.ID()) {
				check = "[x]"
			}
			line := fmt.Sprintf("%s%s %-10s %s", prefix, check, w.ID(), w.Description())
			if i == m.cursor {
				b.WriteString(selectedRow.Render(line))
			} else {
				b.WriteString(line)
			}
			b.WriteString("\n")
		}

	case secAppearance:
		rows := []struct{ k, v string }{
			{"Theme", m.cfg.Theme},
			{"Separator Style", string(m.cfg.Style)},
			{"Nerd Font Icons", fmt.Sprintf("%v", m.cfg.NerdFont)},
			{"Context Progress Bar", fmt.Sprintf("%v", m.cfg.ContextBar)},
			{"Show Subagent Cost", fmt.Sprintf("%v", m.cfg.ShowSubagent)},
		}
		for i, r := range rows {
			prefix := "  "
			if i == m.cursor {
				prefix = "▸ "
			}
			line := fmt.Sprintf("%s%-22s %s", prefix, r.k+":", r.v)
			if i == m.cursor {
				b.WriteString(selectedRow.Render(line))
			} else {
				b.WriteString(line)
			}
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	if m.statusMsg != "" {
		if m.isErr {
			b.WriteString(errBanner.Render("✗ " + m.statusMsg))
		} else {
			b.WriteString(statusBanner.Render("✓ " + m.statusMsg))
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(mutedText.Render("↑/↓ move · Tab switch tab · Enter select · [w] width · [d] load · [s] save · [i] save & install to agy · [q] quit"))
	b.WriteString("\n")
	return b.String()
}
