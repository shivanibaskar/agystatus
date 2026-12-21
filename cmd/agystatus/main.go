package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/shivanibaskar/agystatus/internal/config"
	"github.com/shivanibaskar/agystatus/internal/installer"
	"github.com/shivanibaskar/agystatus/internal/payload"
	"github.com/shivanibaskar/agystatus/internal/render"
	"github.com/shivanibaskar/agystatus/internal/tui"
)

var version = "dev"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "init":
			runInit(os.Args[2:])
			return
		case "uninstall":
			runUninstall(os.Args[2:])
			return
		case "preview":
			runPreview(os.Args[2:])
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
	in, _ := payload.Parse(os.Stdin)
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
	noNerd := fs.Bool("no-nerd-font", false, "Use clean Unicode/ASCII icons instead of Nerd Font glyphs")
	_ = fs.Parse(args)

	cfg := config.ByPreset(*preset)
	if *noNerd {
		cfg.NerdFont = false
	}

	cfgPath := config.DefaultPath()
	if err := config.Save(cfgPath, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "error saving config: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✓ Wrote config: %s (preset=%s)\n", cfgPath, cfg.Preset)

	binPath, err := os.Executable()
	if err != nil {
		binPath = "agystatus"
	}
	if resolved, err := filepath.EvalSymlinks(binPath); err == nil {
		binPath = resolved
	}

	targets := resolveTargets(*target)
	for _, t := range targets {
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
	allPresets := fs.Bool("all", false, "Preview all built-in presets")
	noColor := fs.Bool("no-color", false, "Disable ANSI colors")
	_ = fs.Parse(args)

	var in *payload.Input
	if *highLoad {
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
				DisableExternal: true,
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
		DisableExternal: true,
		NoColor:         *noColor,
		WidthOverride:   *width,
	}))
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
  agystatus bench [-n 1000]           Measure average render latency
  agystatus doctor                    Verify binary, config, and CLI installations
  agystatus version                   Print version

Piped mode (used automatically by agy / Claude Code):
  echo '{"model":{"display_name":"Gemini 4 Neon"}}' | agystatus

Examples:
  agystatus init --preset powerline
  agystatus init --preset minimal --no-nerd-font --target all
  agystatus preview --all --width 90
  agystatus preview --high-load --width 60
`)
}
