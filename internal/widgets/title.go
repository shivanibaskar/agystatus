package widgets

import (
	"strings"
)

// TitleWidget renders the active conversation_title so parallel agy tabs are instantly identifiable.
// Cleanly hidden until the conversation has a title.
type TitleWidget struct{}

func (TitleWidget) ID() string           { return "title" }
func (TitleWidget) Label() string        { return "Conversation Title" }
func (TitleWidget) Description() string  { return "Active conversation title (great for parallel tabs)" }
func (TitleWidget) DefaultPriority() int { return 50 }

func (TitleWidget) Render(rc RenderContext) *Segment {
	if rc.Input == nil {
		return nil
	}
	title := strings.TrimSpace(rc.Input.ConversationTitle)
	if title == "" {
		return nil
	}
	// Flatten newlines/tabs if any.
	title = strings.Join(strings.Fields(title), " ")

	return &Segment{
		ID:       "title",
		Full:     truncateRunes(title, 28),
		Compact:  truncateRunes(title, 16),
		Icon:     truncateRunes(title, 10),
		Priority: 50,
		Role:     RoleBase,
		AltBg:    true,
	}
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return "…"
	}
	return string(r[:max-1]) + "…"
}
