package app

import (
	"context"
	"errors"
	"fmt"
)

// ErrAgentsOff reports a fief that can't become active, or an intent that isn't taken, because
// agents may not run, or because nobody can tell whether they may (D-212).
var ErrAgentsOff = errors.New("agents are off, so no fief becomes active and no intent is taken")

// ErrAgentsNotEnforced says why agents may not run, with ErrAgentsOff, on a core that enforces no agent's
// permissions, whatever the owner's switch says (D-261). An AgentSwitch answers with it.
var ErrAgentsNotEnforced = errors.New("this core enforces no agent's permissions, so none runs")

// AgentSwitch says whether fiefs may become active and their agents send intents: the owner's switch for agents and
// models with the toggle for agents under it. It is asked in the transaction of the
// change, so it makes no network call. An error says why not, and one it can't tell for
// is a no too.
type AgentSwitch interface {
	MayActivate(ctx context.Context) error
}

// WithAgentSwitch returns s making a fief active only while agents allows it. Without
// one no fief becomes active and no intent is taken. A fief that is active already stays so whatever the
// switch says.
func (s *Fiefs) WithAgentSwitch(agents AgentSwitch) *Fiefs {
	out := *s
	out.agents = agents
	return &out
}

// AgentsOn fails with ErrAgentsOff unless agents may run now, for the order gateway, which takes
// no intent while they may not.
func (s *Fiefs) AgentsOn(ctx context.Context) error { return s.mayActivate(ctx) }

// mayActivate fails with ErrAgentsOff unless agents may run. Every step that makes a
// fief active asks it: its activation, and its approval again after a suspension
// (CheckReapproval).
func (s *Fiefs) mayActivate(ctx context.Context) error {
	if s.agents == nil {
		return ErrAgentsOff
	}
	if err := s.agents.MayActivate(ctx); err != nil {
		return fmt.Errorf("%w: %w", ErrAgentsOff, err)
	}
	return nil
}
