package render

import (
	"context"
	"os"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/shivanibaskar/agystatus/internal/config"
	"github.com/shivanibaskar/agystatus/internal/payload"
	"github.com/shivanibaskar/agystatus/internal/theme"
	"github.com/shivanibaskar/agystatus/internal/widgets"
)

// Options controls rendering behavior.
type Options struct {
	DisableExternal bool
	NoColor         bool
	WidthOverride   int
}

type tier int

const (
	tierFull tier = iota
	tierCompact
	tierIcon
)

type resolvedSeg struct {
	seg  *widgets.Segment
	tier tier
	kept bool
}

// Render produces the final ANSI-formatted status line string (single or multi-line).
func Render(ctx context.Context, in *payload.Input, cfg config.Config, opts Options) string {
	if in == nil {
		in = &payload.Input{}
	}
	pal := theme.Get(cfg.Theme)
	icons := theme.Icons(cfg.NerdFont)
	noColor := opts.NoColor || os.Getenv("NO_COLOR") != ""

	maxWidth := effectiveWidth(in, cfg, opts)

	rc := widgets.RenderContext{
		Ctx:             ctx,
		Input:           in,
		Config:          cfg,
		Palette:         pal,
		Icons:           icons,
		DisableExternal: opts.DisableExternal,
	}

	var outLines []string
	for _, lineIDs := range cfg.Lines {
		segs := evaluateLineParallel(lineIDs, rc)
		if len(segs) == 0 {
			continue
		}
		fitted := fitToWidth(segs, cfg.Style, icons, maxWidth)
		if len(fitted) == 0 {
			continue
		}
		rendered := formatLine(fitted, cfg.Style, pal, icons, noColor)
		if rendered != "" {
			outLines = append(outLines, rendered)
		}
	}
	return strings.Join(outLines, "\n")
}

func effectiveWidth(in *payload.Input, cfg config.Config, opts Options) int {
	if opts.WidthOverride > 0 {
		return opts.WidthOverride
	}
	if cfg.MaxWidth > 0 {
		if in != nil && in.TerminalWidth > 0 && in.TerminalWidth < cfg.MaxWidth {
			return in.TerminalWidth
		}
		return cfg.MaxWidth
	}
	if in != nil && in.TerminalWidth > 0 {
		return in.TerminalWidth
	}
	return 120
}

// evaluateLineParallel resolves and runs all widgets on a line concurrently while preserving order.
func evaluateLineParallel(ids []string, rc widgets.RenderContext) []*widgets.Segment {
	results := make([]*widgets.Segment, len(ids))
	var wg sync.WaitGroup
	for i, id := range ids {
		w := widgets.Resolve(id, rc.Config)
		if w == nil {
			continue
		}
		wg.Add(1)
		go func(idx int, widget widgets.Widget) {
			defer wg.Done()
			defer func() {
				// Never crash on a panicking widget.
				_ = recover()
			}()
			seg := widget.Render(rc)
			if seg != nil && strings.TrimSpace(seg.Full) != "" {
				if seg.Compact == "" {
					seg.Compact = seg.Full
				}
				if seg.Icon == "" {
					seg.Icon = seg.Compact
				}
				results[idx] = seg
			}
		}(i, w)
	}
	wg.Wait()

	out := make([]*widgets.Segment, 0, len(ids))
	for _, s := range results {
		if s != nil {
			out = append(out, s)
		}
	}
	return out
}

// fitToWidth degrades segments gracefully from Full -> Compact -> Icon -> Dropped,
// always targeting the lowest-priority segments first so critical info (Model, Context, Quota) survives.
func fitToWidth(segs []*widgets.Segment, style theme.Style, icons theme.IconSet, maxWidth int) []resolvedSeg {
	items := make([]resolvedSeg, len(segs))
	for i, s := range segs {
		items[i] = resolvedSeg{seg: s, tier: tierFull, kept: true}
	}
	if maxWidth <= 0 {
		return items
	}

	fits := func() bool {
		return measureLineWidth(items, style, icons) <= maxWidth
	}
	if fits() {
		return items
	}

	// Phase 1: Full -> Compact (lowest priority first).
	for !fits() {
		idx := lowestPriorityAtTier(items, tierFull)
		if idx < 0 {
			break
		}
		items[idx].tier = tierCompact
	}
	if fits() {
		return items
	}

	// Phase 2: Compact -> Icon (lowest priority first).
	for !fits() {
		idx := lowestPriorityAtTier(items, tierCompact)
		if idx < 0 {
			break
		}
		items[idx].tier = tierIcon
	}
	if fits() {
		return items
	}

	// Phase 3: Drop lowest-priority segments until it fits (keep at least 1 if possible).
	for !fits() {
		idx := lowestPriorityKept(items)
		if idx < 0 || countKept(items) <= 1 {
			break
		}
		items[idx].kept = false
	}

	out := make([]resolvedSeg, 0, len(items))
	for _, it := range items {
		if it.kept {
			out = append(out, it)
		}
	}
	return out
}

func lowestPriorityAtTier(items []resolvedSeg, t tier) int {
	bestIdx := -1
	bestPrio := 1 << 30
	for i, it := range items {
		if !it.kept || it.tier != t {
			continue
		}
		// Skip if degrading wouldn't actually shorten the segment.
		cur := textForTier(it.seg, t)
		next := textForTier(it.seg, t+1)
		if visibleWidth(next) >= visibleWidth(cur) {
			continue
		}
		if it.seg.Priority < bestPrio {
			bestPrio = it.seg.Priority
			bestIdx = i
		}
	}
	return bestIdx
}

func lowestPriorityKept(items []resolvedSeg) int {
	bestIdx := -1
	bestPrio := 1 << 30
	for i, it := range items {
		if !it.kept {
			continue
		}
		if it.seg.Priority < bestPrio {
			bestPrio = it.seg.Priority
			bestIdx = i
		}
	}
	return bestIdx
}

func countKept(items []resolvedSeg) int {
	n := 0
	for _, it := range items {
		if it.kept {
			n++
		}
	}
	return n
}

func textForTier(s *widgets.Segment, t tier) string {
	switch t {
	case tierFull:
		return s.Full
	case tierCompact:
		return s.Compact
	default:
		return s.Icon
	}
}

func measureLineWidth(items []resolvedSeg, style theme.Style, icons theme.IconSet) int {
	total := 0
	count := 0
	for _, it := range items {
		if !it.kept {
			continue
		}
		w := visibleWidth(textForTier(it.seg, it.tier))
		switch style {
		case theme.StylePowerline:
			total += w + 2 // " text "
			if count > 0 {
				total += 1 // separator glyph
			}
		case theme.StyleRound:
			total += w + 2
			if icons.RoundL != "" {
				total += 2 // left + right cap
			}
			if count > 0 {
				total += 1 // space between pills
			}
		case theme.StylePipe:
			total += w
			if count > 0 {
				total += 3 // " │ "
			}
		default: // plain
			total += w
			if count > 0 {
				total += 2 // "  "
			}
		}
		count++
	}
	if style == theme.StylePowerline && count > 0 {
		total += 1 // trailing arrow
	}
	return total
}

func formatLine(items []resolvedSeg, style theme.Style, pal theme.Palette, icons theme.IconSet, noColor bool) string {
	var b strings.Builder
	switch style {
	case theme.StylePowerline:
		for i, it := range items {
			fg, bg := pillColors(it.seg, pal, i)
			txt := textForTier(it.seg, it.tier)
			if noColor {
				if i > 0 {
					b.WriteString(" > ")
				}
				b.WriteString(txt)
				continue
			}
			if i > 0 {
				_, prevBg := pillColors(items[i-1].seg, pal, i-1)
				b.WriteString(theme.Fg(prevBg))
				b.WriteString(theme.Bg(bg))
				b.WriteString(icons.PowerSep)
			}
			b.WriteString(theme.Bg(bg))
			b.WriteString(theme.Fg(fg))
			if it.seg.Bold {
				b.WriteString(theme.Bold)
			}
			b.WriteString(" ")
			b.WriteString(txt)
			b.WriteString(" ")
			b.WriteString(theme.Reset)
		}
		if !noColor && len(items) > 0 {
			_, lastBg := pillColors(items[len(items)-1].seg, pal, len(items)-1)
			b.WriteString(theme.Fg(lastBg))
			b.WriteString(icons.PowerSep)
			b.WriteString(theme.Reset)
		}

	case theme.StyleRound:
		for i, it := range items {
			fg, bg := pillColors(it.seg, pal, i)
			txt := textForTier(it.seg, it.tier)
			if i > 0 {
				b.WriteString(" ")
			}
			if noColor {
				b.WriteString("[")
				b.WriteString(txt)
				b.WriteString("]")
				continue
			}
			if icons.RoundL != "" {
				b.WriteString(theme.Fg(bg))
				b.WriteString(icons.RoundL)
			}
			b.WriteString(theme.Bg(bg))
			b.WriteString(theme.Fg(fg))
			if it.seg.Bold {
				b.WriteString(theme.Bold)
			}
			b.WriteString(" ")
			b.WriteString(txt)
			b.WriteString(" ")
			b.WriteString(theme.Reset)
			if icons.RoundR != "" {
				b.WriteString(theme.Fg(bg))
				b.WriteString(icons.RoundR)
				b.WriteString(theme.Reset)
			}
		}

	case theme.StylePipe:
		for i, it := range items {
			txt := textForTier(it.seg, it.tier)
			if i > 0 {
				if noColor {
					b.WriteString(" | ")
				} else {
					b.WriteString(" ")
					b.WriteString(theme.Fg(pal.FgMuted))
					b.WriteString(icons.PipeSep)
					b.WriteString(theme.Reset)
					b.WriteString(" ")
				}
			}
			if noColor {
				b.WriteString(txt)
				continue
			}
			fg := textColor(it.seg, pal)
			b.WriteString(theme.Fg(fg))
			if it.seg.Bold {
				b.WriteString(theme.Bold)
			}
			b.WriteString(txt)
			b.WriteString(theme.Reset)
		}

	default: // StylePlain
		for i, it := range items {
			txt := textForTier(it.seg, it.tier)
			if i > 0 {
				b.WriteString("  ")
			}
			if noColor {
				b.WriteString(txt)
				continue
			}
			fg := textColor(it.seg, pal)
			b.WriteString(theme.Fg(fg))
			if it.seg.Bold {
				b.WriteString(theme.Bold)
			}
			b.WriteString(txt)
			b.WriteString(theme.Reset)
		}
	}
	return b.String()
}

// pillColors returns crisp high-contrast (fg, bg) pairs for Powerline/Round pills.
func pillColors(s *widgets.Segment, pal theme.Palette, idx int) (fg, bg theme.RGB) {
	switch s.Role {
	case widgets.RoleAccent:
		return pal.FgDark, pal.Accent
	case widgets.RoleCrit:
		return pal.FgDark, pal.Crit
	case widgets.RoleWarn:
		return pal.FgDark, pal.Warn
	case widgets.RoleGood:
		if idx%2 == 0 {
			return pal.Good, pal.BgBase
		}
		return pal.Good, pal.BgAlt
	case widgets.RoleSecondary:
		if s.AltBg || idx%2 == 1 {
			return pal.Secondary, pal.BgAlt
		}
		return pal.Secondary, pal.BgBase
	case widgets.RoleInfo:
		return pal.FgDark, pal.Info
	default:
		if s.AltBg || idx%2 == 1 {
			return pal.FgBase, pal.BgAlt
		}
		return pal.FgBase, pal.BgBase
	}
}

func textColor(s *widgets.Segment, pal theme.Palette) theme.RGB {
	switch s.Role {
	case widgets.RoleAccent:
		return pal.Accent
	case widgets.RoleSecondary:
		return pal.Secondary
	case widgets.RoleInfo:
		return pal.Info
	case widgets.RoleGood:
		return pal.Good
	case widgets.RoleWarn:
		return pal.Warn
	case widgets.RoleCrit:
		return pal.Crit
	default:
		return pal.FgBase
	}
}

// visibleWidth counts printable column width while ignoring ANSI CSI sequences.
func visibleWidth(s string) int {
	w := 0
	inEsc := false
	for i := 0; i < len(s); {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			inEsc = true
			i += 2
			continue
		}
		if inEsc {
			if (s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z') {
				inEsc = false
			}
			i++
			continue
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		w++
		i += size
	}
	return w
}

// VisibleWidth exposes ANSI-stripped width measurement for tests and TUI layout.
func VisibleWidth(s string) int {
	return visibleWidth(s)
}
