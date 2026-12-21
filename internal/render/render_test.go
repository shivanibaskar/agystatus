package render

import (
	"context"
	"strings"
	"testing"

	"github.com/shivanibaskar/agystatus/internal/config"
	"github.com/shivanibaskar/agystatus/internal/payload"
)

func TestRenderNeverEmitsQuestionMarkOnEmptyPayload(t *testing.T) {
	in := &payload.Input{}
	cfg := config.ByPreset("powerline")
	out := Render(context.Background(), in, cfg, Options{DisableExternal: true})
	if strings.Contains(out, "?") {
		t.Fatalf("empty payload should not render placeholder '?': %q", out)
	}
	if out != "" {
		t.Fatalf("expected empty string on empty payload, got %q", out)
	}
}

func TestResponsiveWidthDegradation(t *testing.T) {
	cfg := config.ByPreset("powerline")
	for _, width := range []int{120, 80, 55, 35} {
		in := payload.MockHighLoad(width)
		out := Render(context.Background(), in, cfg, Options{
			DisableExternal: true,
			WidthOverride:   width,
		})
		if out == "" {
			t.Fatalf("width %d produced empty output", width)
		}
		gotW := VisibleWidth(out)
		if gotW > width {
			t.Errorf("width=%d overflowed: visible width=%d, raw=%q", width, gotW, out)
		}
		// High-priority Model or Context should survive even at narrow widths.
		if width >= 35 && !strings.Contains(out, "Neon") && !strings.Contains(out, "85%") {
			t.Errorf("width=%d dropped highest priority segments unexpectedly: %q", width, out)
		}
	}
}

func TestAllPresetsRenderCleanly(t *testing.T) {
	in := payload.MockAgy(100)
	for _, p := range config.Presets() {
		out := Render(context.Background(), in, p.Config, Options{DisableExternal: true})
		if strings.TrimSpace(out) == "" {
			t.Errorf("preset %q rendered empty output", p.Name)
		}
	}
}

func TestNoColorStripsANSI(t *testing.T) {
	in := payload.MockAgy(100)
	cfg := config.ByPreset("minimal")
	out := Render(context.Background(), in, cfg, Options{
		DisableExternal: true,
		NoColor:         true,
	})
	if strings.Contains(out, "\x1b[") {
		t.Fatalf("NoColor output should not contain ANSI escapes: %q", out)
	}
}

func TestVisibleWidthHandlesWideEmojisAndANSI(t *testing.T) {
	styled := "\x1b[38;2;203;166;247m⚡ Neon\x1b[0m"
	// ⚡ is 2 cells wide + " Neon" (5 cells) = 7 cells.
	if got := VisibleWidth(styled); got != 7 {
		t.Fatalf("VisibleWidth(%q) = %d, want 7", styled, got)
	}
}

func BenchmarkRenderPowerline(b *testing.B) {
	cfg := config.ByPreset("powerline")
	in := payload.MockAgy(100)
	ctx := context.Background()
	opts := Options{DisableExternal: true}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Render(ctx, in, cfg, opts)
	}
}

func BenchmarkRenderNarrowResponsive(b *testing.B) {
	cfg := config.ByPreset("powerline")
	in := payload.MockHighLoad(52)
	ctx := context.Background()
	opts := Options{DisableExternal: true, WidthOverride: 52}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Render(ctx, in, cfg, opts)
	}
}
