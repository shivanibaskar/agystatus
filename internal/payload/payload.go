package payload

import (
	"encoding/json"
	"io"
	"strings"
)

// Input represents the unified JSON payload piped to stdin by Antigravity CLI (agy)
// or Claude Code. All pointer/optional fields are handled defensively so partial or
// empty payloads never fail rendering.
type Input struct {
	Product           string         `json:"product,omitempty"`
	Version           string         `json:"version,omitempty"`
	CWD               string         `json:"cwd,omitempty"`
	SessionID         string         `json:"session_id,omitempty"`
	ConversationID    string         `json:"conversation_id,omitempty"`
	ConversationTitle string         `json:"conversation_title,omitempty"`
	TranscriptPath    string         `json:"transcript_path,omitempty"`
	TerminalWidth     int            `json:"terminal_width,omitempty"`
	Exceeds200kTokens *bool          `json:"exceeds_200k_tokens,omitempty"`
	Model             *ModelInfo     `json:"model,omitempty"`
	Workspace         *WorkspaceInfo `json:"workspace,omitempty"`
	ContextWindow     *ContextWindow `json:"context_window,omitempty"`
	Agent             *AgentInfo     `json:"agent,omitempty"`
	Quota             QuotaMap       `json:"quota,omitempty"`
	RateLimits        *RateLimits    `json:"rate_limits,omitempty"`
	Cost              *CostInfo      `json:"cost,omitempty"`
}

type ModelInfo struct {
	ID          string `json:"id,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
	Effort      string `json:"effort,omitempty"`
}

type WorkspaceInfo struct {
	CurrentDir string `json:"current_dir,omitempty"`
	ProjectDir string `json:"project_dir,omitempty"`
}

type ContextWindow struct {
	TotalInputTokens    int64         `json:"total_input_tokens,omitempty"`
	TotalOutputTokens   int64         `json:"total_output_tokens,omitempty"`
	TotalTokens         int64         `json:"total_tokens,omitempty"`
	UsedTokens          int64         `json:"used_tokens,omitempty"`
	ContextWindowSize   int64         `json:"context_window_size,omitempty"`
	UsedPercentage      *float64      `json:"used_percentage,omitempty"`
	RemainingPercentage *float64      `json:"remaining_percentage,omitempty"`
	CurrentUsage        *CurrentUsage `json:"current_usage,omitempty"`
}

type CurrentUsage struct {
	InputTokens              int64 `json:"input_tokens,omitempty"`
	OutputTokens             int64 `json:"output_tokens,omitempty"`
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens,omitempty"`
	CacheReadInputTokens     int64 `json:"cache_read_input_tokens,omitempty"`
}

type AgentInfo struct {
	Name string `json:"name,omitempty"`
}

// QuotaBucket models an agy quota bucket (e.g. "gemini-5h").
type QuotaBucket struct {
	RemainingFraction *float64 `json:"remaining_fraction,omitempty"`
	UsedFraction      *float64 `json:"used_fraction,omitempty"`
	ResetInSeconds    *int64   `json:"reset_in_seconds,omitempty"`
	Label             string   `json:"label,omitempty"`
}

type QuotaMap map[string]QuotaBucket

// RateLimits models Claude Code's rate_limits structure for seamless cross-CLI support.
type RateLimits struct {
	FiveHour *RateLimitWindow `json:"five_hour,omitempty"`
	SevenDay *RateLimitWindow `json:"seven_day,omitempty"`
}

type RateLimitWindow struct {
	UsedPercentage *float64 `json:"used_percentage,omitempty"`
	ResetInSeconds *int64   `json:"reset_in_seconds,omitempty"`
}

type CostInfo struct {
	TotalUSD       *float64 `json:"total_usd,omitempty"`
	TotalCostUSD   *float64 `json:"total_cost_usd,omitempty"`
	SubagentUSD    *float64 `json:"subagent_usd,omitempty"`
	Estimated      bool     `json:"estimated,omitempty"`
	TotalDurationS float64  `json:"total_duration_ms,omitempty"`
}

// Parse reads JSON from r defensively. If input is empty or malformed, it returns
// an empty Input and the error so callers can decide whether to degrade gracefully.
func Parse(r io.Reader) (*Input, error) {
	data, err := io.ReadAll(io.LimitReader(r, 1<<20)) // 1MB safety cap
	if err != nil {
		return &Input{}, err
	}
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return &Input{}, nil
	}
	var in Input
	if err := json.Unmarshal([]byte(trimmed), &in); err != nil {
		return &Input{}, err
	}
	return &in, nil
}

// EffectiveDir returns the best available working directory.
func (in *Input) EffectiveDir() string {
	if in == nil {
		return ""
	}
	if in.Workspace != nil {
		if in.Workspace.CurrentDir != "" {
			return in.Workspace.CurrentDir
		}
		if in.Workspace.ProjectDir != "" {
			return in.Workspace.ProjectDir
		}
	}
	return in.CWD
}

// EffectiveUsedPct returns context usage percentage in [0, 100], or (0, false) if unavailable.
func (in *Input) EffectiveUsedPct() (float64, bool) {
	if in == nil || in.ContextWindow == nil {
		return 0, false
	}
	cw := in.ContextWindow
	if cw.UsedPercentage != nil {
		return clampPct(*cw.UsedPercentage), true
	}
	if cw.RemainingPercentage != nil {
		return clampPct(100 - *cw.RemainingPercentage), true
	}
	if cw.ContextWindowSize > 0 {
		used := cw.UsedTokens
		if used == 0 && cw.CurrentUsage != nil {
			used = cw.CurrentUsage.InputTokens + cw.CurrentUsage.CacheCreationInputTokens + cw.CurrentUsage.CacheReadInputTokens
		}
		if used > 0 {
			return clampPct(float64(used) / float64(cw.ContextWindowSize) * 100), true
		}
	}
	if cw.TotalTokens > 0 && cw.UsedTokens > 0 {
		return clampPct(float64(cw.UsedTokens) / float64(cw.TotalTokens) * 100), true
	}
	return 0, false
}

// EffectiveCostUSD returns total session cost in USD across both agy and Claude Code payloads.
func (in *Input) EffectiveCostUSD() (float64, bool) {
	if in == nil || in.Cost == nil {
		return 0, false
	}
	if in.Cost.TotalUSD != nil {
		return *in.Cost.TotalUSD, true
	}
	if in.Cost.TotalCostUSD != nil {
		return *in.Cost.TotalCostUSD, true
	}
	return 0, false
}

// IsAntigravity returns true when the payload originates from agy (or is unspecified).
func (in *Input) IsAntigravity() bool {
	if in == nil || in.Product == "" {
		return true
	}
	return strings.EqualFold(in.Product, "antigravity")
}

func clampPct(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// MockAgy returns a realistic agy payload for TUI live previews and `agystatus preview`.
func MockAgy(width int) *Input {
	usedPct := 42.6
	remPct := 57.4
	remQuota := 0.72
	resetSec := int64(8280) // 2h18m
	totalUSD := 0.18
	subUSD := 0.04
	exceeds := false
	return &Input{
		Product:           "antigravity",
		Version:           "2.4.0",
		CWD:               "/Users/dev/projects/agystatus",
		ConversationID:    "conv-preview-001",
		ConversationTitle: "Build responsive statusline",
		TerminalWidth:     width,
		Exceeds200kTokens: &exceeds,
		Model: &ModelInfo{
			ID:          "gemini-4-neon",
			DisplayName: "Gemini 4 Neon",
			Effort:      "high",
		},
		Workspace: &WorkspaceInfo{
			CurrentDir: "/Users/dev/projects/agystatus",
			ProjectDir: "/Users/dev/projects/agystatus",
		},
		ContextWindow: &ContextWindow{
			TotalInputTokens:    128400,
			TotalOutputTokens:   19200,
			ContextWindowSize:   300000,
			UsedTokens:          127800,
			UsedPercentage:      &usedPct,
			RemainingPercentage: &remPct,
		},
		Quota: QuotaMap{
			"gemini-5h": {
				RemainingFraction: &remQuota,
				ResetInSeconds:    &resetSec,
			},
		},
		Cost: &CostInfo{
			TotalUSD:    &totalUSD,
			SubagentUSD: &subUSD,
			Estimated:   true,
		},
	}
}

// MockHighLoad returns a stressed agy session payload (high context, subagent active, low quota)
// useful for previewing warning colors and compact layouts.
func MockHighLoad(width int) *Input {
	usedPct := 84.5
	remQuota := 0.14
	resetSec := int64(1920) // 32m
	totalUSD := 1.42
	subUSD := 0.38
	exceeds := true
	return &Input{
		Product:           "antigravity",
		Version:           "2.4.0",
		CWD:               "/Users/dev/projects/agystatus/internal/render",
		TerminalWidth:     width,
		Exceeds200kTokens: &exceeds,
		Model: &ModelInfo{
			ID:          "gemini-4-neon",
			DisplayName: "Gemini 4 Neon",
			Effort:      "xhigh",
		},
		Workspace: &WorkspaceInfo{
			CurrentDir: "/Users/dev/projects/agystatus/internal/render",
			ProjectDir: "/Users/dev/projects/agystatus",
		},
		ContextWindow: &ContextWindow{
			ContextWindowSize: 250000,
			UsedTokens:        211250,
			UsedPercentage:    &usedPct,
		},
		Agent: &AgentInfo{Name: "research"},
		Quota: QuotaMap{
			"gemini-5h": {
				RemainingFraction: &remQuota,
				ResetInSeconds:    &resetSec,
			},
		},
		Cost: &CostInfo{
			TotalUSD:    &totalUSD,
			SubagentUSD: &subUSD,
			Estimated:   true,
		},
	}
}
