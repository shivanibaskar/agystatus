package widgets

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/shivanibaskar/agystatus/internal/cache"
)

// GitWidget renders git branch, dirty/staged/untracked counts, upstream sync, and worktree badge.
// Uses stale-while-revalidate caching: serves cached status in <0.2ms and refreshes asynchronously
// in the background so large monorepos never stall agy's 300ms refresh cycle.
type GitWidget struct{}

type gitSnapshot struct {
	Branch    string `json:"b"`
	Worktree  string `json:"w,omitempty"`
	Staged    int    `json:"s"`
	Modified  int    `json:"m"`
	Untracked int    `json:"u"`
	Ahead     int    `json:"a"`
	Behind    int    `json:"d"`
}

const (
	gitFreshTTL = 2 * time.Second
	gitStaleTTL = 5 * time.Minute
)

func (GitWidget) ID() string           { return "git" }
func (GitWidget) Label() string        { return "Git Status" }
func (GitWidget) Description() string  { return "Branch, worktree, dirty counts & sync (async cached)" }
func (GitWidget) DefaultPriority() int { return 80 }

func (GitWidget) Render(rc RenderContext) *Segment {
	dir := rc.Input.EffectiveDir()
	if dir == "" {
		return nil
	}

	// Deterministic preview fallback when external subprocesses are disabled (TUI preview / bench).
	if rc.DisableExternal {
		return formatGitSegment(rc, gitSnapshot{Branch: "main", Modified: 2, Staged: 1, Ahead: 1})
	}

	key := "git:" + dir
	if raw, age, exists := cache.GetWithAge(key); exists && age <= gitStaleTTL {
		if age > gitFreshTTL {
			triggerAsyncGitRefresh(dir)
		}
		if raw == "" {
			return nil
		}
		var snap gitSnapshot
		if err := json.Unmarshal([]byte(raw), &snap); err == nil && snap.Branch != "" {
			return formatGitSegment(rc, snap)
		}
	}

	// Cold cache: probe inline within an 80ms budget.
	snap, ok := RefreshGitCache(rc.Ctx, dir)
	if !ok {
		return nil
	}
	return formatGitSegment(rc, snap)
}

// RefreshGitCache probes git synchronously (called on cold cache or by background `_refresh-git`).
func RefreshGitCache(ctx context.Context, dir string) (gitSnapshot, bool) {
	key := "git:" + dir
	snap, ok := probeGit(ctx, dir)
	if !ok {
		cache.Set(key, "")
		return gitSnapshot{}, false
	}
	if data, err := json.Marshal(snap); err == nil {
		cache.Set(key, string(data))
	}
	return snap, true
}

// triggerAsyncGitRefresh spawns a detached `agystatus _refresh-git <dir>` process at most once per 2s.
func triggerAsyncGitRefresh(dir string) {
	if cache.ShouldThrottle("git-refresh:"+dir, gitFreshTTL) {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(exe, "_refresh-git", dir)
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	_ = cmd.Start()
	// Intentionally do not Wait(); child exits in ~10-40ms after updating the cache file.
}

func formatGitSegment(rc RenderContext, s gitSnapshot) *Segment {
	if s.Branch == "" {
		return nil
	}

	var markers []string
	if s.Staged > 0 {
		markers = append(markers, fmt.Sprintf("+%d", s.Staged))
	}
	if s.Modified > 0 {
		markers = append(markers, fmt.Sprintf("~%d", s.Modified))
	}
	if s.Untracked > 0 {
		markers = append(markers, fmt.Sprintf("?%d", s.Untracked))
	}
	if s.Ahead > 0 {
		markers = append(markers, fmt.Sprintf("↑%d", s.Ahead))
	}
	if s.Behind > 0 {
		markers = append(markers, fmt.Sprintf("↓%d", s.Behind))
	}

	dirty := s.Staged+s.Modified+s.Untracked > 0
	role := RoleSecondary
	if dirty {
		role = RoleWarn
	}

	full := fmt.Sprintf("%s %s", rc.Icons.Git, s.Branch)
	if s.Worktree != "" && s.Worktree != s.Branch {
		full += fmt.Sprintf(" [wt:%s]", s.Worktree)
	} else if s.Worktree != "" {
		full += " [wt]"
	}
	if len(markers) > 0 {
		full += " " + strings.Join(markers, " ")
	}

	shortBranch := s.Branch
	if len(shortBranch) > 16 {
		shortBranch = shortBranch[:15] + "…"
	}
	compact := fmt.Sprintf("%s %s", rc.Icons.Git, shortBranch)
	if s.Worktree != "" {
		compact += "·wt"
	}
	if dirty {
		compact += "*"
	}

	icon := shortBranch
	if len(icon) > 10 {
		icon = icon[:9] + "…"
	}

	return &Segment{
		ID:       "git",
		Full:     full,
		Compact:  compact,
		Icon:     icon,
		Priority: 80,
		Role:     role,
	}
}

func probeGit(parent context.Context, dir string) (gitSnapshot, bool) {
	ctx, cancel := context.WithTimeout(parent, 80*time.Millisecond)
	defer cancel()

	// Single git invocation returns branch, ahead/behind, and porcelain file states.
	cmd := exec.CommandContext(ctx, "git", "-C", dir, "--no-optional-locks", "status", "--porcelain=v2", "--branch")
	out, err := cmd.Output()
	if err != nil {
		return gitSnapshot{}, false
	}

	var snap gitSnapshot
	snap.Worktree = detectWorktree(dir)

	for _, line := range strings.Split(string(out), "\n") {
		switch {
		case strings.HasPrefix(line, "# branch.head "):
			snap.Branch = strings.TrimSpace(strings.TrimPrefix(line, "# branch.head "))
		case strings.HasPrefix(line, "# branch.ab "):
			fields := strings.Fields(strings.TrimPrefix(line, "# branch.ab "))
			for _, f := range fields {
				if strings.HasPrefix(f, "+") {
					_, _ = fmt.Sscanf(f, "+%d", &snap.Ahead)
				} else if strings.HasPrefix(f, "-") {
					_, _ = fmt.Sscanf(f, "-%d", &snap.Behind)
				}
			}
		case strings.HasPrefix(line, "1 ") || strings.HasPrefix(line, "2 "):
			fields := strings.Fields(line)
			if len(fields) >= 2 && len(fields[1]) == 2 {
				xy := fields[1]
				if xy[0] != '.' {
					snap.Staged++
				}
				if xy[1] != '.' {
					snap.Modified++
				}
			}
		case strings.HasPrefix(line, "? "):
			snap.Untracked++
		}
	}

	if snap.Branch == "(detached)" {
		ctx2, cancel2 := context.WithTimeout(parent, 40*time.Millisecond)
		defer cancel2()
		if sha, err := exec.CommandContext(ctx2, "git", "-C", dir, "rev-parse", "--short", "HEAD").Output(); err == nil {
			snap.Branch = "@" + strings.TrimSpace(string(sha))
		}
	}
	return snap, snap.Branch != ""
}

// detectWorktree checks ancestor directories for a `.git` file pointing to `.git/worktrees/<name>`
// with zero extra subprocess overhead.
func detectWorktree(dir string) string {
	cur := dir
	for i := 0; i < 8; i++ {
		gitPath := filepath.Join(cur, ".git")
		info, err := os.Stat(gitPath)
		if err == nil {
			if info.IsDir() {
				return "" // Normal main repo checkout
			}
			data, err := os.ReadFile(gitPath)
			if err != nil {
				return ""
			}
			line := strings.TrimSpace(string(data))
			if strings.HasPrefix(line, "gitdir:") {
				target := filepath.ToSlash(strings.TrimSpace(strings.TrimPrefix(line, "gitdir:")))
				if idx := strings.Index(target, "/.git/worktrees/"); idx >= 0 {
					wt := target[idx+len("/.git/worktrees/"):]
					if slash := strings.Index(wt, "/"); slash >= 0 {
						wt = wt[:slash]
					}
					return wt
				}
			}
			return ""
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	return ""
}
