# ⚡ agystatus

**Blazing-fast, width-aware native status line for Google Antigravity CLI (`agy`) & Claude Code.**

Written in Go as a single zero-dependency binary: **sub-millisecond render time**, zero Node/`nvm` path breakage, responsive layout that adapts to narrow tmux splits, and an interactive live-preview TUI.

---

## Why `agystatus`?

- **Single native binary (`<5ms`)** — No `npx` cold start, no broken paths after `nvm`/`fnm` upgrades, never trips `agy`'s timeout or 30-failure auto-disable.
- **True responsive width layout** — Uses `agy`'s `terminal_width` to gracefully step widgets from `Full → Compact → Icon → Drop` by priority so Model, Context, and Quota stay visible even in 50-column splits.
- **Zero `?` placeholders** — Missing or `null` fields vanish cleanly instead of rendering broken pills.
- **Interactive live-preview TUI** — Run `agystatus` to toggle presets, reorder widgets, test narrow widths (`w`), simulate high-load warnings (`d`), and install straight into `agy` (`i`).
- **One binary, both CLIs** — Built `agy`-first (`product: "antigravity"`), with automatic schema detection for Claude Code too.
- **Dotfiles-friendly TOML config** — Stored at `~/.config/agystatus/config.toml` with custom shell widget support.

---

## Quick Start

### Build & Install from Source
```bash
git clone https://github.com/shivanibaskar/agystatus.git
cd agystatus
make install
```

### 10-Second Setup
```bash
# Write default Powerline config and wire into ~/.gemini/antigravity-cli/settings.json
agystatus init

# Or pick a preset (no Nerd Font required for minimal/compact):
agystatus init --preset minimal --no-nerd-font

# Install into BOTH agy and Claude Code at once:
agystatus init --target all
```

### Interactive Live-Preview Configurator
```bash
agystatus
```
Use `1/2/3` or `Tab` to switch between **Presets**, **Widgets**, and **Appearance**, `w` to simulate narrow panes, `d` to toggle Normal vs. High Load preview, and `i` to save & install into `agy`.

---

## Built-in Presets

Preview all presets right in your terminal:
```bash
agystatus preview --all --width 100
agystatus preview --high-load --width 60
```

| Preset | Style | Highlights |
|---|---|---|
| `powerline` | Powerline pills | Model + effort, agent, dir, git, context bar, quota & reset, cost |
| `minimal` | Clean `│` pipes | Zero Nerd Font required: model, git, context %, quota |
| `developer` | 2-line round pills | Line 1: model, agent, context, quota, tok/s · Line 2: dir, git, cost |
| `quota-guard` | Powerline pills | Focused on context ceiling (`200k+` alerts), quota countdown & spend |
| `compact` | Plain | Ultra-tight layout designed for narrow tmux / IDE splits |

---

## Built-in Widgets

| Widget ID | Description | Priority |
|---|---|---|
| `model` | Active model & effort level (`Gemini 4 Neon (High)` → `Neon·H`) | 95 |
| `context` | Context usage %, gradient bar & `200k+` warning alert | 90 |
| `quota` | Lowest remaining `agy` quota bucket + reset countdown (or Claude rate limits) | 85 |
| `git` | Branch, staged/modified/untracked counts, ahead/behind (cached, 80ms budget) | 80 |
| `agent` | Active subagent badge (hidden cleanly on default agent) | 75 |
| `dir` | Workspace directory with smart parent shortening (`~/p/agystatus`) | 65 |
| `cost` | Estimated session USD spend + optional subagent cost split | 55 |
| `speed` | Recent output throughput (`tok/s`) via O(1) tail seek of `transcript_path` | 45 |

### Custom Shell Widgets (`~/.config/agystatus/config.toml`)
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
agystatus preview [flags]      # Preview layout at any --width / --preset / --high-load
agystatus bench [-n 1000]      # Benchmark average render latency
agystatus doctor               # Check binary, config, and CLI wiring
```

## License

MIT
