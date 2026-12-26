package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// EventAgentUpgraded is the kind of the event that a fief's agent runs another image than it
// did, under the same install.
const EventAgentUpgraded = "fief.agent_upgraded"

// AgentImage is an image that a fief's agent was seen to run.
type AgentImage struct {
	Image string
	// Generation is the one of the plugin's resource then (RunningAgent.Generation).
	Generation int64
	At         time.Time
}

// AgentImages keeps the images that the fiefs' agents were seen to run.
type AgentImages interface {
	// KeepAgentImage stores that the agent of the fief runs the image of its install now.
	// upgraded says that it ran another one before.
	KeepAgentImage(ctx context.Context, id fiefs.ID, now *RunningAgent, upgraded bool, at time.Time) error
}

// upgrades says whether now, an install of the fief's agent, runs something that a doesn't
// know of: another image than the one seen last, in a later generation of the resource. A
// replica may still see an older one. The first image of a fief that has none is news too.
func (a *Access) upgrades(now *RunningAgent) bool {
	if a.ActingAgent(now.UID) == "" || now.Image == "" {
		return false
	}
	return a.Runs.Image == "" || (now.Image != a.Runs.Image && now.Generation > a.Runs.Generation)
}

// FollowUpgrades enters each leased fief whose agent was upgraded: it is the install that the
// owner leased the fief to and runs another image since. That needs no approval (D-307), as whoever
// upgrades a plugin is the owner in their cluster, so the fief goes on, and its history and the
// audit log have an entry. It returns those fiefs. Cores that do it at once enter an upgrade
// once.
//
// One that fails keeps no other from it. It fails with ErrAgentUnknown while the installed
// plugins aren't known.
func (s *Fiefs) FollowUpgrades(ctx context.Context, all AccessStore) ([]fiefs.ID, error) {
	of, err := all.AccessOfAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs' agents: %w", err)
	}
	var (
		out    []fiefs.ID
		failed []error
	)
	for i := range of {
		if !of[i].Leased() {
			continue
		}
		upgraded, err := s.followUpgrade(ctx, &of[i])
		if err != nil {
			failed = append(failed, fmt.Errorf("fief %s: %w", of[i].ID, err))
		}
		if upgraded {
			out = append(out, of[i].ID)
		}
	}
	return out, errors.Join(failed...)
}

// followUpgrade is FollowUpgrades for the fief of a, which was read before.
func (s *Fiefs) followUpgrade(ctx context.Context, a *Access) (bool, error) {
	if s.installs == nil {
		return false, ErrAgentUnknown
	}
	now, err := s.installs.AgentInstall(ctx, a.Agent)
	if err != nil {
		return false, fmt.Errorf("%w: %w", ErrAgentUnknown, err)
	}
	if !a.upgrades(&now) {
		return false, nil
	}
	upgraded := false
	err = s.store.InTx(ctx, func(ctx context.Context) error {
		upgraded, err = s.enterUpgrade(ctx, a.ID, &now)
		return err
	})
	return upgraded && err == nil, err
}

// enterUpgrade enters now in the transaction of ctx, unless another core did or the owner approved
// the fief again meanwhile. It reports whether that is an upgrade: a fief's first image isn't.
func (s *Fiefs) enterUpgrade(ctx context.Context, id fiefs.ID, now *RunningAgent) (bool, error) {
	r, err := s.store.Lock(ctx, id)
	if err != nil {
		return false, fmt.Errorf("locking the fief: %w", err)
	}
	held, err := s.store.AccessOf(ctx, id)
	if err != nil {
		return false, fmt.Errorf("reading what the agent ran: %w", err)
	}
	if !held.upgrades(now) {
		return false, nil
	}
	at, err := s.now(ctx)
	if err != nil {
		return false, err
	}
	upgraded := held.Runs.Image != ""
	if err := s.store.KeepAgentImage(ctx, id, now, upgraded, at); err != nil {
		return false, fmt.Errorf("keeping what the agent runs: %w", err)
	}
	if !upgraded {
		return false, nil
	}
	return true, s.publish(ctx, &Event{Kind: EventAgentUpgraded, Fief: id, Thesis: r.Thesis, At: at})
}
