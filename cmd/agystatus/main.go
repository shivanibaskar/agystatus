package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/shivanibaskar/agystatus/internal/cache"
	"github.com/shivanibaskar/agystatus/internal/config"
	"github.com/shivanibaskar/agystatus/internal/installer"
	"github.com/shivanibaskar/agystatus/internal/payload"
	"github.com/shivanibaskar/agystatus/internal/render"
	"github.com/shivanibaskar/agystatus/internal/tui"
	"github.com/shivanibaskar/agystatus/internal/widgets"
)

var version = "dev"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "_refresh-git":
			if len(os.Args) > 2 {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				widgets.RefreshGitCache(ctx, os.Args[2])
			}
			return
		case "init":
			runInit(os.Args[2:])
			return
		case "uninstall":
			runUninstall(os.Args[2:])
			return
		case "preview":
			runPreview(os.Args[2:])
			return
		case "inspect":
			runInspect()
			return
		case "export":
			runExport(os.Args[2:])
			return
		case "import":
			runImport(os.Args[2:])
			return
		case "bench":
			runBench(os.Args[2:])
			return
		case "doctor":
			runDoctor()
			return
		case "version", "--version", "-v":
			fmt.Printf("agystatus %s\n", version)
			return
		case "help", "--help", "-h":
			printHelp()
			return
		}
	}

	// Piped stdin => render mode (invoked by agy or Claude Code on every status refresh).
	if !isTTY(os.Stdin) {
		runRenderMode()
		return
	}

	// Interactive TTY => launch live-preview Bubble Tea configurator.
	cfgPath := config.DefaultPath()
	cfg, _ := config.Load(cfgPath)
	binPath, _ := os.Executable()
	if err := tui.Run(cfg, cfgPath, binPath); err != nil {
		fmt.Fprintf(os.Stderr, "agystatus tui error: %v\n", err)
		os.Exit(1)
	}
}

func runRenderMode() {
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()

	// Never exit non-zero in render mode so agy never auto-disables the status line.
	raw, _ := io.ReadAll(io.LimitReader(os.Stdin, 1<<20))
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) > 2 {
		cache.SaveLastPayload(trimmed)
	}
	in, _ := payload.Parse(bytes.NewReader(trimmed))
	cfg, _ := config.Load(config.DefaultPath())
	out := render.Render(ctx, in, cfg, render.Options{})
	if out != "" {
		fmt.Println(out)
	}
}

func runInit(args []string) {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	preset := fs.String("preset", "powerline", "Preset name (powerline, minimal, developer, quota-guard, compact)")
	target := fs.String("target", "agy", "CLI target: agy, claude, or all")
	stack := fs.Bool("stack", false, "Stack custom status line with default agy status line")
	forceNerd := fs.Bool("nerd-font", false, "Force Nerd Font Powerline glyphs")
	noNerd := fs.Bool("no-nerd-font", false, "Use clean Unicode/ASCII icons instead of Nerd Font glyphs")
	_ = fs.Parse(args)

	cfg := config.ByPreset(*preset)
	if *forceNerd {
		cfg.NerdFont = true
	} else if *noNerd {
		cfg.NerdFont = false
	} else if cfg.NerdFont {
		// Smart auto-detection: avoid rendering tofu boxes when no Nerd Font is installed.
		if found, fontName := installer.DetectNerdFont(); !found {
			cfg.NerdFont = false
			fmt.Println("ℹ No Nerd Font detected — enabled clean Unicode icons (pass --nerd-font to force Powerline glyphs).")
		} else {
			fmt.Printf("✓ Detected Nerd Font (%s)\n", fontName)
		}
	}

	cfgPath := config.DefaultPath()
	if err := config.Save(cfgPath, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "error saving config: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✓ Wrote config: %s (preset=%s, nerd_font=%v)\n", cfgPath, cfg.Preset, cfg.NerdFont)

	binPath, err := os.Executable()
	if err != nil {
		binPath = "agystatus"
	}
	if resolved, err := filepath.EvalSymlinks(binPath); err == nil {
		binPath = resolved
	}

	for _, t := range resolveTargets(*target) {
		sp, err := installer.SettingsPath(t)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error resolving %s settings path: %v\n", t, err)
			continue
		}
		backup, err := installer.Install(sp, binPath, *stack && t == installer.TargetAgy)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error installing into %s: %v\n", t, err)
			os.Exit(1)
		}
		if backup != "" {
			fmt.Printf("  backed up existing settings to %s\n", backup)
		}
		fmt.Printf("✓ Installed agystatus into %s (%s)\n", t, sp)
	}
	fmt.Println("\nRun `agystatus` anytime to customize widgets & themes live.")
}

func runUninstall(args []string) {
	fs := flag.NewFlagSet("uninstall", flag.ExitOnError)
	target := fs.String("target", "agy", "CLI target: agy, claude, or all")
	_ = fs.Parse(args)

	for _, t := range resolveTargets(*target) {
		sp, err := installer.SettingsPath(t)
		if err != nil {
			continue
		}
		removed, err := installer.Uninstall(sp)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error uninstalling from %s: %v\n", t, err)
			os.Exit(1)
		}
		if removed {
			fmt.Printf("✓ Removed statusLine from %s (%s)\n", t, sp)
		} else {
			fmt.Printf("· No statusLine configured in %s (%s)\n", t, sp)
		}
	}
}

func runPreview(args []string) {
	fs := flag.NewFlagSet("preview", flag.ExitOnError)
	width := fs.Int("width", 100, "Simulated terminal width in columns")
	preset := fs.String("preset", "", "Preview a specific preset without saving")
	themeName := fs.String("theme", "", "Override theme name")
	highLoad := fs.Bool("high-load", false, "Use stressed session mock (85% context, 200k+, subagent, low quota)")
	live := fs.Bool("live", false, "Use the last captured live agy payload")
	allPresets := fs.Bool("all", false, "Preview all built-in presets")
	noColor := fs.Bool("no-color", false, "Disable ANSI colors")
	_ = fs.Parse(args)

	var in *payload.Input
	disableExternal := true
	if *live {
		raw, ok := cache.ReadLastPayload()
		if !ok {
			fmt.Fprintf(os.Stderr, "no live payload captured yet (%s); run agy with agystatus active first\n", cache.LastPayloadPath())
			os.Exit(1)
		}
		in, _ = payload.Parse(bytes.NewReader(raw))
		disableExternal = false
	} else if *highLoad {
		in = payload.MockHighLoad(*width)
	} else {
		in = payload.MockAgy(*width)
	}

	if *allPresets {
		for _, p := range config.Presets() {
			cfg := p.Config
			if *themeName != "" {
				cfg.Theme = *themeName
			}
			fmt.Printf("\n[%s] (%s)\n", p.Name, p.Description)
			fmt.Println(render.Render(context.Background(), in, cfg, render.Options{
				DisableExternal: disableExternal,
				NoColor:         *noColor,
				WidthOverride:   *width,
			}))
		}
		fmt.Println()
		return
	}

	var cfg config.Config
	if *preset != "" {
		cfg = config.ByPreset(*preset)
	} else {
		cfg, _ = config.Load(config.DefaultPath())
	}
	if *themeName != "" {
		cfg.Theme = *themeName
	}
	fmt.Println(render.Render(context.Background(), in, cfg, render.Options{
		DisableExternal: disableExternal,
		NoColor:         *noColor,
		WidthOverride:   *width,
	}))
}

func runInspect() {
	raw, ok := cache.ReadLastPayload()
	if !ok {
		fmt.Printf("No live payload captured yet at %s.\nOnce agy invokes agystatus, run `agystatus inspect` to inspect the live JSON fields.\n", cache.LastPayloadPath())
		return
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, raw, "", "  "); err != nil {
		fmt.Println(string(raw))
		return
	}
	fmt.Println(pretty.String())
}

func runExport(args []string) {
	fs := flag.NewFlagSet("export", flag.ExitOnError)
	rawToml := fs.Bool("toml", false, "Print raw config.toml instead of compact agystatus:// URI")
	_ = fs.Parse(args)

	cfg, err := config.Load(config.DefaultPath())
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}
	if *rawToml {
		data, err := os.ReadFile(config.DefaultPath())
		if err != nil {
			fmt.Fprintf(os.Stderr, "no config file yet; run `agystatus init` first\n")
			os.Exit(1)
		}
		fmt.Print(string(data))
		return
	}
	uri, err := config.ExportString(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "export failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(uri)
}

func runImport(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: agystatus import <agystatus://v1/... | path/to/config.toml>")
		os.Exit(1)
	}
	src := args[0]
	if data, err := os.ReadFile(src); err == nil {
		src = string(data)
	}
	cfg, err := config.ImportString(src)
	if err != nil {
		fmt.Fprintf(os.Stderr, "import failed: %v\n", err)
		os.Exit(1)
	}
	cfgPath := config.DefaultPath()
	if err := config.Save(cfgPath, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "error saving config: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✓ Imported preset into %s (theme=%s, style=%s)\n", cfgPath, cfg.Theme, cfg.Style)
}

func runBench(args []string) {
	fs := flag.NewFlagSet("bench", flag.ExitOnError)
	iters := fs.Int("n", 1000, "Number of render iterations")
	_ = fs.Parse(args)

	cfg, _ := config.Load(config.DefaultPath())
	in := payload.MockAgy(100)
	ctx := context.Background()

	start := time.Now()
	for i := 0; i < *iters; i++ {
		_ = render.Render(ctx, in, cfg, render.Options{DisableExternal: true})
	}
	elapsed := time.Since(start)
	avg := elapsed / time.Duration(*iters)
	fmt.Printf("Rendered %d frames in %v (avg %v / frame)\n", *iters, elapsed.Round(time.Microsecond), avg)
}

func runDoctor() {
	fmt.Printf("agystatus %s\n", version)
	bin, _ := os.Executable()
	fmt.Printf("Binary:  %s\n", bin)
	cfgPath := config.DefaultPath()
	if _, err := os.Stat(cfgPath); err == nil {
		fmt.Printf("Config:  %s (found)\n", cfgPath)
	} else {
		fmt.Printf("Config:  %s (using defaults; run `agystatus init` to create)\n", cfgPath)
	}
	if found, fontName := installer.DetectNerdFont(); found {
		fmt.Printf("Fonts:   Nerd Font detected (%s)\n", fontName)
	} else {
		fmt.Printf("Fonts:   No Nerd Font detected (use --no-nerd-font for clean Unicode icons)\n")
	}
	if _, ok := cache.ReadLastPayload(); ok {
		fmt.Printf("Live:    captured session payload at %s\n", cache.LastPayloadPath())
	} else {
		fmt.Printf("Live:    no session payload captured yet\n")
	}
	for _, t := range []installer.Target{installer.TargetAgy, installer.TargetClaude} {
		sp, err := installer.SettingsPath(t)
		if err != nil {
			continue
		}
		ok, cmd, err := installer.Status(sp)
		if err != nil {
			fmt.Printf("%-7s  error reading %s: %v\n", t+":", sp, err)
		} else if ok {
			fmt.Printf("%-7s  installed (%s -> %s)\n", t+":", sp, cmd)
		} else {
			fmt.Printf("%-7s  not configured (%s)\n", t+":", sp)
		}
	}
}

func resolveTargets(arg string) []installer.Target {
	switch strings.ToLower(strings.TrimSpace(arg)) {
	case "claude":
		return []installer.Target{installer.TargetClaude}
	case "all", "both":
		return []installer.Target{installer.TargetAgy, installer.TargetClaude}
	default:
		return []installer.Target{installer.TargetAgy}
	}
}

func isTTY(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func printHelp() {
	fmt.Print(`agystatus — Blazing-fast, responsive native status line for agy & Claude Code

Usage:
  agystatus                           Open interactive live-preview TUI configurator
  agystatus init [flags]              Write config & install into agy (or Claude Code)
  agystatus uninstall [flags]         Remove statusLine from settings.json
  agystatus preview [flags]           Preview rendered status line at any terminal width
  agystatus inspect                   Pretty-print the last live JSON payload from agy
  agystatus export [--toml]           Export shareable agystatus://v1/... preset string
  agystatus import <uri-or-file>      Import a shared preset string or config.toml
  agystatus bench [-n 1000]           Measure average render latency
  agystatus doctor                    Verify binary, fonts, config, and CLI wiring
  agystatus version                   Print version

Examples:
  agystatus init --preset powerline
  agystatus init --preset minimal --target all
  agystatus preview --all --width 90
  agystatus preview --live --width 72
  agystatus export
`)
}
