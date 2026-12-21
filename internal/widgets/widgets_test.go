package widgets

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shivanibaskar/agystatus/internal/config"
	"github.com/shivanibaskar/agystatus/internal/payload"
	"github.com/shivanibaskar/agystatus/internal/theme"
)

func testRC(in *payload.Input) RenderContext {
	cfg := config.Default()
	return RenderContext{
		Ctx:             context.Background(),
		Input:           in,
		Config:          cfg,
		Palette:         theme.Get(cfg.Theme),
		Icons:           theme.Icons(false),
		DisableExternal: true,
	}
}

func TestModelWidgetShorteningAndEffort(t *testing.T) {
	in := &payload.Input{
		Model: &payload.ModelInfo{ID: "gemini-4-neon", DisplayName: "Gemini 4 Neon", Effort: "high"},
	}
	seg := (ModelWidget{}).Render(testRC(in))
	if seg == nil {
		t.Fatal("expected segment")
	}
	if !strings.Contains(seg.Full, "Gemini 4 Neon (High)") {
		t.Errorf("unexpected Full: %q", seg.Full)
	}
	if !strings.Contains(seg.Compact, "Neon·H") {
		t.Errorf("unexpected Compact: %q", seg.Compact)
	}
}

func TestContextWidgetThresholds(t *testing.T) {
	pct := 83.0
	over := true
	in := &payload.Input{
		Exceeds200kTokens: &over,
		ContextWindow:     &payload.ContextWindow{UsedPercentage: &pct},
	}
	seg := (ContextWidget{}).Render(testRC(in))
	if seg == nil || seg.Role != RoleCrit || !strings.Contains(seg.Full, "200k+") {
		t.Fatalf("expected RoleCrit with 200k+ alert, got %+v", seg)
	}
}

func TestQuotaWidgetPicksLowestBucket(t *testing.T) {
	hi := 0.85
	lo := 0.12
	sec := int64(1800)
	in := &payload.Input{
		Quota: payload.QuotaMap{
			"gemini-7d": {RemainingFraction: &hi},
			"gemini-5h": {RemainingFraction: &lo, ResetInSeconds: &sec},
		},
	}
	seg := (QuotaWidget{}).Render(testRC(in))
	if seg == nil || seg.Role != RoleCrit {
		t.Fatalf("expected RoleCrit for 12%% remaining quota, got %+v", seg)
	}
	if !strings.Contains(seg.Full, "12%") || !strings.Contains(seg.Full, "30m") {
		t.Errorf("unexpected Full: %q", seg.Full)
	}
}

func TestAgentWidgetHidesOnDefault(t *testing.T) {
	if seg := (AgentWidget{}).Render(testRC(&payload.Input{})); seg != nil {
		t.Fatalf("expected nil when agent omitted, got %+v", seg)
	}
	if seg := (AgentWidget{}).Render(testRC(&payload.Input{Agent: &payload.AgentInfo{Name: "default"}})); seg != nil {
		t.Fatalf("expected nil on default agent, got %+v", seg)
	}
	seg := (AgentWidget{}).Render(testRC(&payload.Input{Agent: &payload.AgentInfo{Name: "research"}}))
	if seg == nil || !strings.Contains(seg.Full, "research") {
		t.Fatalf("expected research agent badge, got %+v", seg)
	}
}

func TestSpeedWidgetTailRead(t *testing.T) {
	p := filepath.Join(t.TempDir(), "transcript.jsonl")
	content := "{\"usage\":{\"output_tokens\":100},\"duration_ms\":2000}\n{\"usage\":{\"output_tokens\":240},\"duration_ms\":3000}\n"
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	tps, ok := estimateTokPerSec(p)
	if !ok || tps != 80 {
		t.Fatalf("estimateTokPerSec = (%v, %v), want (80, true)", tps, ok)
	}
}

func TestQuotaPaceAlertTriggersWhenBurningHot(t *testing.T) {
	// 5h window (18000s): 1h elapsed (reset in 14400s => 20% elapsed), 60% used (40% remaining).
	rem := 0.40
	reset := int64(14400)
	in := &payload.Input{
		Quota: payload.QuotaMap{
			"gemini-5h": {RemainingFraction: &rem, ResetInSeconds: &reset},
		},
	}
	seg := (QuotaWidget{}).Render(testRC(in))
	if seg == nil {
		t.Fatal("expected quota segment")
	}
	if seg.Role != RoleWarn {
		t.Errorf("expected RoleWarn when burning ahead of pace, got %v", seg.Role)
	}
	if !strings.Contains(seg.Full, "left") {
		t.Errorf("expected burn-rate ETA hint in Full, got %q", seg.Full)
	}
}

func TestTitleWidgetTruncation(t *testing.T) {
	in := &payload.Input{ConversationTitle: "Refactor authentication middleware and add OAuth2 PKCE"}
	seg := (TitleWidget{}).Render(testRC(in))
	if seg == nil {
		t.Fatal("expected title segment")
	}
	if len([]rune(seg.Full)) > 28 || len([]rune(seg.Compact)) > 16 {
		t.Errorf("title exceeded bounds: full=%q compact=%q", seg.Full, seg.Compact)
	}
}

func TestDetectWorktree(t *testing.T) {
	dir := t.TempDir()
	gitFile := filepath.Join(dir, ".git")
	if err := os.WriteFile(gitFile, []byte("gitdir: /repo/.git/worktrees/feature-auth\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := detectWorktree(dir); got != "feature-auth" {
		t.Fatalf("detectWorktree = %q, want feature-auth", got)
	}
}
