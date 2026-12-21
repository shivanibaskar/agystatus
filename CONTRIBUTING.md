# Contributing to `agystatus`

Contributions are welcome—especially new widgets, themes, and presets!

## Adding a New Widget (in ~30 lines)

1. Create a file in `internal/widgets/<your_widget>.go` implementing `widgets.Widget`:

```go
package widgets

type MyWidget struct{}

func (MyWidget) ID() string           { return "mywidget" }
func (MyWidget) Label() string        { return "My Widget" }
func (MyWidget) Description() string  { return "Short description shown in TUI" }
func (MyWidget) DefaultPriority() int { return 50 } // Higher = survives narrower panes

func (MyWidget) Render(rc RenderContext) *Segment {
	// Return nil whenever data is unavailable—never render "?" placeholders.
	return &Segment{
		ID:       "mywidget",
		Full:     "Full display text",
		Compact:  "Short",
		Icon:     "S",
		Priority: 50,
		Role:     RoleInfo,
	}
}
```

2. Register `MyWidget{}` in `builtins` inside `internal/widgets/widget.go`.
3. Add a unit test and run `make test`.

## Guidelines

- **Stay fast**: Never block longer than 80–100ms; cache external shell lookups via `internal/cache`.
- **Degrade cleanly**: Always supply `Full`, `Compact`, and `Icon` text so narrow tmux panes never clip.
- **No `"?"` placeholders**: Return `nil` when a field is missing or unavailable.
