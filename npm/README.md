# ⚡ agystatus

**Blazing-fast, width-aware native status line for Google Antigravity CLI (`agy`) & Claude Code.**

This npm package is a zero-dependency launcher that downloads and caches the prebuilt native Go binary from [GitHub Releases](https://github.com/shivanibaskar/agystatus/releases), giving you instant `npx` setup with **~45µs native render latency** and zero Node/`nvm` path breakage.

## Quick Start

```bash
# Configure & install into agy (auto-detects Nerd Fonts)
npx agystatus init

# Launch the interactive live-preview TUI
npx agystatus

# Install into both agy and Claude Code
npx agystatus init --target all
```

Or install natively via Homebrew:
```bash
brew install shivanibaskar/tap/agystatus
```

Full documentation: [github.com/shivanibaskar/agystatus](https://github.com/shivanibaskar/agystatus)
