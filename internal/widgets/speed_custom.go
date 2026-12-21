package widgets

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/shivanibaskar/agystatus/internal/cache"
	"github.com/shivanibaskar/agystatus/internal/config"
)

// SpeedWidget estimates output token throughput (tok/s) from a fast O(1) tail seek
// on transcript_path (never reads the entire file).
type SpeedWidget struct{}

func (SpeedWidget) ID() string           { return "speed" }
func (SpeedWidget) Label() string        { return "Token Speed" }
func (SpeedWidget) Description() string  { return "Recent output token speed (tok/s)" }
func (SpeedWidget) DefaultPriority() int { return 45 }

func (SpeedWidget) Render(rc RenderContext) *Segment {
	if rc.DisableExternal {
		return &Segment{
			ID:       "speed",
			Full:     fmt.Sprintf("%s 68 tok/s", rc.Icons.Speed),
			Compact:  fmt.Sprintf("%s 68t/s", rc.Icons.Speed),
			Icon:     "68t/s",
			Priority: 45,
			Role:     RoleInfo,
		}
	}
	if rc.Input == nil || rc.Input.TranscriptPath == "" {
		return nil
	}
	tps, ok := estimateTokPerSec(rc.Input.TranscriptPath)
	if !ok || tps <= 0 {
		return nil
	}
	return &Segment{
		ID:       "speed",
		Full:     fmt.Sprintf("%s %.0f tok/s", rc.Icons.Speed, tps),
		Compact:  fmt.Sprintf("%s %.0ft/s", rc.Icons.Speed, tps),
		Icon:     fmt.Sprintf("%.0ft/s", tps),
		Priority: 45,
		Role:     RoleInfo,
	}
}

type transcriptLine struct {
	Timestamp string `json:"timestamp"`
	Usage     *struct {
		OutputTokens int64 `json:"output_tokens"`
	} `json:"usage"`
	DurationMs float64 `json:"duration_ms"`
}

func estimateTokPerSec(path string) (float64, bool) {
	f, err := os.Open(path)
	if err != nil {
		return 0, false
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.Size() == 0 {
		return 0, false
	}
	const tailBytes = 16 * 1024
	offset := info.Size() - tailBytes
	if offset < 0 {
		offset = 0
	}
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return 0, false
	}
	buf, err := io.ReadAll(io.LimitReader(f, tailBytes))
	if err != nil {
		return 0, false
	}

	lines := strings.Split(strings.TrimSpace(string(buf)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		var tl transcriptLine
		if err := json.Unmarshal([]byte(lines[i]), &tl); err != nil {
			continue
		}
		if tl.Usage != nil && tl.Usage.OutputTokens > 0 && tl.DurationMs > 50 {
			return float64(tl.Usage.OutputTokens) / (tl.DurationMs / 1000.0), true
		}
	}
	return 0, false
}

// CustomShellWidget executes a user-defined command from config.toml with caching and a 100ms timeout.
type CustomShellWidget struct {
	Spec config.CustomWidget
}

func (w CustomShellWidget) ID() string          { return w.Spec.ID }
func (w CustomShellWidget) Label() string       { return w.Spec.ID }
func (w CustomShellWidget) Description() string { return "Custom shell command widget" }
func (w CustomShellWidget) DefaultPriority() int {
	if w.Spec.Priority > 0 {
		return w.Spec.Priority
	}
	return 40
}

func (w CustomShellWidget) Render(rc RenderContext) *Segment {
	if strings.TrimSpace(w.Spec.Command) == "" || rc.DisableExternal {
		return nil
	}
	ttl := time.Duration(w.Spec.CacheTTLMs) * time.Millisecond
	if ttl <= 0 {
		ttl = 5 * time.Second
	}
	key := "custom:" + w.Spec.ID + ":" + w.Spec.Command
	var out string
	if val, fresh, exists := cache.Get(key, ttl); exists && fresh {
		out = val
	} else {
		ctx, cancel := context.WithTimeout(rc.Ctx, 100*time.Millisecond)
		defer cancel()
		var cmd *exec.Cmd
		if runtime.GOOS == "windows" {
			cmd = exec.CommandContext(ctx, "cmd", "/c", w.Spec.Command)
		} else {
			cmd = exec.CommandContext(ctx, "sh", "-c", w.Spec.Command)
		}
		if dir := rc.Input.EffectiveDir(); dir != "" {
			cmd.Dir = dir
		}
		b, err := cmd.Output()
		if err != nil {
			if exists {
				out = val
			} else {
				return nil
			}
		} else {
			out = strings.TrimSpace(strings.Split(string(b), "\n")[0])
			cache.Set(key, out)
		}
	}
	if out == "" {
		return nil
	}

	full := out
	if w.Spec.Icon != "" {
		full = w.Spec.Icon + " " + out
	}
	compact := full
	if len(compact) > 16 {
		compact = compact[:15] + "…"
	}

	return &Segment{
		ID:       w.Spec.ID,
		Full:     full,
		Compact:  compact,
		Icon:     compact,
		Priority: w.DefaultPriority(),
		Role:     parseRole(w.Spec.Color),
	}
}

func parseRole(name string) Role {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "accent":
		return RoleAccent
	case "secondary":
		return RoleSecondary
	case "info":
		return RoleInfo
	case "good":
		return RoleGood
	case "warn":
		return RoleWarn
	case "crit":
		return RoleCrit
	default:
		return RoleBase
	}
}
