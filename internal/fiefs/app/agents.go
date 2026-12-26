package app

import (
	"context"
	"errors"
	"fmt"
)

// ErrAgentsOff reports a fief that can't become active because agents may not run, or
// because nobody can tell whether they may (D-212).
var ErrAgentsOff = errors.New("agents are off, so no fief becomes active")

// AgentSwitch says whether fiefs may become active: the owner's switch for agents and
// models with the toggle for agents under it. It is asked in the transaction of the
// change, so it makes no network call. An error says why not, and one it can't tell for
// is a no too.
type AgentSwitch interface {
	MayActivate(ctx context.Context) error
}

// WithAgentSwitch returns s making a fief active only while agents allows it. Without
// one no fief becomes active. A fief that is active already stays so whatever the
// switch says.
func (s *Fiefs) WithAgentSwitch(agents AgentSwitch) *Fiefs {
	out := *s
	out.agents = agents
	return &out
}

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
