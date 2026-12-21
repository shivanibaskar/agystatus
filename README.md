# ⚡ agystatus

**Blazing-fast, width-aware native status line for Google Antigravity CLI (`agy`) & Claude Code.**

Written in Go as a single zero-dependency native binary for **macOS, Linux, and Windows**: **~45µs render time**, zero Node/`nvm` path breakage, responsive layout that adapts to narrow tmux splits, quota burn-rate alerts, and an interactive live-preview TUI.

---

## Why `agystatus`?

- **Single native binary (`<0.1ms` render)** — No `npx` cold start, no broken paths after `nvm`/`fnm` upgrades, never trips `agy`'s timeout or 30-failure auto-disable.
- **True responsive width layout** — Uses `agy`'s `terminal_width` and exact Unicode/emoji cell width (`ansi.StringWidth`) to step widgets from `Full → Compact → Icon → Drop` by priority so Model, Context, and Quota stay visible even in 48-column splits.
- **Zero `?` placeholders & smart Nerd Font detection** — Missing/`null` fields vanish cleanly; `agystatus init` automatically checks if you have a Nerd Font installed so fresh terminals never render broken box glyphs (`▯`).
- **Async stale-while-revalidate Git + Worktree detection** — Serves git status in `<0.2ms` from cache and refreshes in the background, with zero-subprocess linked worktree badges (`[wt]`) for parallel `/swarm` tabs.
- **Quota burn-rate pace alerts** — Flags when you're burning through your `5h`/`7d` quota faster than the window and estimates time-to-empty (`~48m left`) before you hit a wall.
- **Interactive multi-line Bubble Tea TUI** — Preview your **real live `agy` session** (or Normal / High Load mocks), toggle widgets across Line 1 & Line 2, view theme color swatches, test narrow widths (`w`), and install straight into `agy` (`i`).
- **One binary, both CLIs** — Built `agy`-first (`product: "antigravity"`), with automatic schema detection for Claude Code too.

---

## Quick Start

### Option 1: Homebrew (macOS & Linux)
```bash
brew install shivanibaskar/tap/agystatus
```

### Option 2: One-Line Installer (macOS & Linux)
```bash
curl -fsSL https://raw.githubusercontent.com/shivanibaskar/agystatus/main/scripts/install.sh | sh
```

### Option 3: Zero-Install via `npx` (runs the cached native binary)
```bash
npx agystatus init
```

### Option 4: Build from Source (Go 1.24+)
```bash
git clone https://github.com/shivanibaskar/agystatus.git
cd agystatus
make install
```

### 10-Second Setup
```bash
# Auto-detect Nerd Fonts, write config, and wire into ~/.gemini/antigravity-cli/settings.json
agystatus init

# Install into BOTH agy and Claude Code at once:
agystatus init --target all
```

### Interactive Live-Preview Configurator
```bash
agystatus
```
- `1/2/3` or `Tab`: switch between **Presets**, **Widgets** (Line 1 & Line 2), and **Appearance** (with color swatches)
- `m` / `[` `]`: move widgets between Line 1 & Line 2 · `Shift+K/J`: reorder
- `w`: simulate narrow panes (`110 → 80 → 58 → 42` cols)
- `d`: cycle **Live `agy` Session** → **Normal Mock** → **High Load Mock**
- `i`: save config & install into `agy`

---

## Built-in Presets

```bash
agystatus preview --all --width 90
agystatus preview --live --width 72
agystatus preview --high-load --width 48
```

| Preset | Style | Highlights |
|---|---|---|
| `powerline` | Powerline pills | Model + effort, agent, dir, git, context bar, quota & pace, cost |
| `minimal` | Clean `│` pipes | Zero Nerd Font required: model, git, context %, quota |
| `developer` | 2-line round pills | Line 1: model, agent, context, quota, tok/s · Line 2: dir, git, cost |
| `quota-guard` | Powerline pills | Focused on context ceiling (`200k+` alerts), quota burn-rate & spend |
| `compact` | Plain | Ultra-tight layout designed for narrow tmux / IDE splits |

---

## Built-in Widgets

| Widget ID | Description | Priority |
|---|---|---|
| `model` | Active model & effort level (`Gemini 4 Neon (High)` → `Neon·H`) | 95 |
| `context` | Context usage %, gradient bar & `200k+` warning alert | 90 |
| `quota` | Lowest remaining `agy` quota bucket + burn-rate ETA + reset timer (or Claude rate limits) | 85 |
| `git` | Branch, linked worktree (`[wt]`), staged/modified/untracked, ahead/behind (async cached) | 80 |
| `agent` | Active subagent badge (hidden cleanly on default agent) | 75 |
| `dir` | Workspace directory with smart parent shortening (`~/p/agystatus`) | 65 |
| `cost` | Estimated session USD spend + optional subagent cost split | 55 |
| `title` | Active `conversation_title` (ideal for parallel `agy` tabs) | 50 |
| `speed` | Recent output throughput (`tok/s`) via O(1) tail seek of `transcript_path` | 45 |

### Shareable Presets & Custom Shell Widgets
```bash
# Export a compact single-line preset to share on X/Reddit/dotfiles
agystatus export

# Import someone else's preset
agystatus import 'agystatus://v1/...'
```

Add custom shell widgets in `~/.config/agystatus/config.toml`:
```toml
lines = [["model", "git", "context", "quota", "k8s"]]

[[custom]]
id = "k8s"
command = "kubectl config current-context"
icon = "☸"
cache_ttl_ms = 10000
priority = 30
color = "info"
```

---

## CLI Commands

```bash
agystatus                      # Open interactive live-preview TUI
agystatus init [flags]         # Create config & install into agy / claude
agystatus uninstall [flags]    # Cleanly remove statusLine from settings.json
agystatus preview [flags]      # Preview layout at any --width / --preset / --live / --high-load
agystatus inspect              # Pretty-print the last captured live JSON payload from agy
agystatus export [--toml]      # Export shareable agystatus://v1/... preset string
agystatus import <uri-or-file> # Import a shared preset string or config.toml
agystatus bench [-n 1000]      # Benchmark average render latency
agystatus doctor               # Check binary, Nerd Fonts, live capture, config, and CLI wiring
```

## License

MIT
