package main

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefview"
)

// runs has the agent's plugin run the image in a generation of its resource.
func (f *activationFixture) runs(image string, generation int64) {
	f.agents.records[0].Image, f.agents.records[0].Generation = image, generation
}

// upgraded makes a round and checks how many upgrades of the fief were told of by then, what its
// page says its agent runs, and that the fief is active.
func (f *activationFixture) upgraded(t *testing.T, when string, told int, image string) {
	t.Helper()
	f.round(t, when, map[fiefs.ID]fiefs.State{"fief-1": fiefs.StateActive})
	n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM river.river_job WHERE args->'event'->>'Kind' = 'fief.agent_upgraded' AND args->'event'->>'Fief' = 'fief-1'")
	got, err := f.pages().Fief(t.Context(), "fief-1")
	noErr(t, "reading the page", err)
	if n != told || got.AgentImage != image {
		t.Errorf("%s: %d upgrades are told of and the agent runs %q, want %d and %q", when, n, got.AgentImage, told, image)
	}
}

// upgradesOf are the upgrades in the fief's history, the latest first.
func (f *activationFixture) upgradesOf(t *testing.T) []views.FiefAgentUpgrade {
	t.Helper()
	entries, _, err := fiefview.New(everyone{}, f.pages(), f.pages()).History(t.Context(), fiefview.Caller{}, "fief-1", fiefview.Page{})
	noErr(t, "reading the history", err)
	var out []views.FiefAgentUpgrade
	for i := range entries {
		if u := entries[i].Upgrade; u != nil {
			out = append(out, *u)
		}
	}
	return out
}

// TestAnUpgradeOfAFiefsAgentIsTold upgrades the agent of an active fief under the same install:
// the fief goes on with no approval, its page and its history show the new image, and the audit
// log has one entry, also while no agent may run. An older sight of the plugin, a change that
// leaves the image and another install under the name are no upgrade.
func TestAnUpgradeOfAFiefsAgentIsTold(t *testing.T) {
	t.Parallel()
	const one, two, three = "made-up/agent:1", "made-up/agent:2", "made-up/agent:3"
	f := newActivationFixture(t)
	f.runs(one, 3)
	f.approves(t, "fief-1")
	f.upgraded(t, "as it was approved", 0, one)
	f.later()
	f.runs(one, 4)
	f.upgraded(t, "with a change of its grants", 0, one)
	f.runs(two, 5)
	f.upgraded(t, "upgraded", 1, two)
	f.upgraded(t, "a round later", 1, two)
	f.runs(one, 3)
	f.upgraded(t, "as another core still sees it", 1, two)
	f.later()
	f.stops = errAgentsToggleOff
	f.runs(three, 6)
	f.upgraded(t, "upgraded again while no agent may run", 2, three)
	if d := cmp.Diff([]views.FiefAgentUpgrade{{From: two, To: three}, {From: one, To: two}}, f.upgradesOf(t)); d != "" {
		t.Errorf("the history's upgrades (-want +got):\n%s", d)
	}
	f.agents.unsynced = true
	f.upgraded(t, "while the plugins aren't known", 2, three)
	f.agents.unsynced = false
	f.agents.records[0].UID = "uid-two"
	f.runs(one, 7)
	f.upgraded(t, "with another install", 2, three)
	_, err := f.ledger.Revoke(t.Context(), "fief-1", ownerSessionID)
	noErr(t, "revoking", err)
	if got, err := f.pages().Fief(t.Context(), "fief-1"); err != nil || got.AgentImage != "" {
		t.Errorf("once it is over the page says the agent runs %q, %v, want nothing", got.AgentImage, err)
	}
}

// TestUpgradesOfFiefsNotFollowedBefore checks that a proposed fief has none, that the first image
// of a fief approved before images were kept is no upgrade, and that the next is one.
func TestUpgradesOfFiefsNotFollowedBefore(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	f.approves(t, "fief-1") // Its agent's image isn't known.
	f.propose(t, "proposed", "1000")
	f.upgraded(t, "with no image", 0, "")
	f.runs("made-up/agent:1", 2)
	f.upgraded(t, "with its first", 0, "made-up/agent:1")
	f.runs("made-up/agent:2", 3)
	f.upgraded(t, "with its second", 1, "made-up/agent:2")
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM fiefs.agent_image WHERE fief_id = 'proposed'"); n != 0 {
		t.Errorf("the proposed fief has %d images, want none", n)
	}
}

// TestCoresTellOfAnUpgradeOnce has several cores see an upgrade at once, after one that couldn't
// tell of it: nothing is kept without its audit entry, and there is one.
func TestCoresTellOfAnUpgradeOnce(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	f.runs("made-up/agent:1", 1)
	f.approves(t, "fief-1")
	f.upgraded(t, "as it was approved", 0, "made-up/agent:1")
	f.runs("made-up/agent:2", 2)
	f.outbox.fails = fiefsapp.EventAgentUpgraded
	f.upgraded(t, "while no entry can be made", 0, "made-up/agent:1")
	f.outbox.fails = ""
	const cores = 8
	upgraded, errs := make([]int, cores), make([]error, cores)
	atOnce(cores, func(i int) {
		var ids []fiefs.ID
		ids, errs[i] = f.fiefs.FollowUpgrades(context.WithoutCancel(t.Context()), f.store)
		upgraded[i] = len(ids)
	})
	noErr(t, "at once", errors.Join(errs...))
	total := 0
	for _, n := range upgraded {
		total += n
	}
	if total != 1 {
		t.Errorf("%d cores say that they entered it, want one", total)
	}
	f.upgraded(t, "after that", 1, "made-up/agent:2")
}
