package payload

import (
	"strings"
	"testing"
)

func TestParseAgyPayload(t *testing.T) {
	raw := `{
		"product": "antigravity",
		"cwd": "/tmp/demo",
		"terminal_width": 96,
		"exceeds_200k_tokens": true,
		"model": {"id": "gemini-4-neon", "display_name": "Gemini 4 Neon", "effort": "high"},
		"workspace": {"current_dir": "/Users/dev/app", "project_dir": "/Users/dev/app"},
		"context_window": {"used_percentage": 61.5, "context_window_size": 300000},
		"agent": {"name": "research"},
		"quota": {"gemini-5h": {"remaining_fraction": 0.42, "reset_in_seconds": 3600}},
		"cost": {"total_usd": 0.45, "subagent_usd": 0.12, "estimated": true}
	}`
	in, err := Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !in.IsAntigravity() {
		t.Fatalf("expected IsAntigravity()=true")
	}
	if got := in.EffectiveDir(); got != "/Users/dev/app" {
		t.Fatalf("EffectiveDir() = %q, want /Users/dev/app", got)
	}
	pct, ok := in.EffectiveUsedPct()
	if !ok || pct != 61.5 {
		t.Fatalf("EffectiveUsedPct() = (%v, %v), want (61.5, true)", pct, ok)
	}
	cost, ok := in.EffectiveCostUSD()
	if !ok || cost != 0.45 {
		t.Fatalf("EffectiveCostUSD() = (%v, %v), want (0.45, true)", cost, ok)
	}
}

func TestParseClaudeCodePayload(t *testing.T) {
	raw := `{
		"cwd": "/Users/dev/claude-app",
		"model": {"id": "claude-opus-4", "display_name": "Opus 4"},
		"context_window": {"total_tokens": 200000, "used_tokens": 50000},
		"rate_limits": {"five_hour": {"used_percentage": 25.0}},
		"cost": {"total_cost_usd": 0.22}
	}`
	in, err := Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	pct, ok := in.EffectiveUsedPct()
	if !ok || pct != 25.0 {
		t.Fatalf("EffectiveUsedPct() = (%v, %v), want (25.0, true)", pct, ok)
	}
	cost, ok := in.EffectiveCostUSD()
	if !ok || cost != 0.22 {
		t.Fatalf("EffectiveCostUSD() = (%v, %v), want (0.22, true)", cost, ok)
	}
}

func TestParseEmptyAndMalformedAreDefensive(t *testing.T) {
	in, err := Parse(strings.NewReader(""))
	if err != nil || in == nil {
		t.Fatalf("empty input should succeed cleanly, got in=%v err=%v", in, err)
	}
	in2, err2 := Parse(strings.NewReader("{bad json"))
	if err2 == nil || in2 == nil {
		t.Fatalf("malformed input should return empty Input + err, got in=%v err=%v", in2, err2)
	}
}
