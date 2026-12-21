package widgets

import (
	"fmt"
	"strings"
)

// CostWidget renders session USD cost and optional subagent spend split.
type CostWidget struct{}

func (CostWidget) ID() string           { return "cost" }
func (CostWidget) Label() string        { return "Session Cost" }
func (CostWidget) Description() string  { return "Estimated session & subagent USD spend" }
func (CostWidget) DefaultPriority() int { return 55 }

func (CostWidget) Render(rc RenderContext) *Segment {
	total, ok := rc.Input.EffectiveCostUSD()
	if !ok {
		return nil
	}

	prefix := "$"
	if rc.Input.Cost != nil && rc.Input.Cost.Estimated {
		prefix = "~$"
	}
	base := fmt.Sprintf("%s%.2f", prefix, total)

	full := base
	if rc.Config.ShowSubagent && rc.Input.Cost != nil && rc.Input.Cost.SubagentUSD != nil && *rc.Input.Cost.SubagentUSD >= 0.01 {
		full = fmt.Sprintf("%s (+$%.2f sub)", base, *rc.Input.Cost.SubagentUSD)
	}

	role := RoleBase
	if total >= 5.0 {
		role = RoleWarn
	}

	return &Segment{
		ID:       "cost",
		Full:     full,
		Compact:  base,
		Icon:     fmt.Sprintf("$%.2f", total),
		Priority: 55,
		Role:     role,
		AltBg:    true,
	}
}

// AgentWidget renders the active subagent name (cleanly hidden on the default agent).
type AgentWidget struct{}

func (AgentWidget) ID() string           { return "agent" }
func (AgentWidget) Label() string        { return "Active Agent" }
func (AgentWidget) Description() string  { return "Active subagent badge (hidden on default)" }
func (AgentWidget) DefaultPriority() int { return 75 }

func (AgentWidget) Render(rc RenderContext) *Segment {
	if rc.Input == nil || rc.Input.Agent == nil {
		return nil
	}
	name := strings.TrimSpace(rc.Input.Agent.Name)
	if name == "" || strings.EqualFold(name, "default") {
		return nil
	}

	short := name
	if len(short) > 10 {
		short = short[:9] + "…"
	}

	return &Segment{
		ID:       "agent",
		Full:     fmt.Sprintf("%s %s", rc.Icons.Agent, name),
		Compact:  fmt.Sprintf("%s %s", rc.Icons.Agent, short),
		Icon:     rc.Icons.Agent,
		Priority: 75,
		Role:     RoleInfo,
		Bold:     true,
	}
}
