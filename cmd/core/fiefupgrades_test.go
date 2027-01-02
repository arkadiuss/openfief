package main

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefview"
	viewskube "github.com/arkadiuss/openfief/internal/views/kube"
)

// runs has the agent's plugin run the image.
func (f *activationFixture) runs(image string) {
	f.agents.records[0].Image, f.agents.records[0].Running = image, image
}

// behind has the core's watch still say that image runs while do goes on, and the API server what
// it said before.
func (f *activationFixture) behind(image string, do func()) {
	records := f.agents.records
	f.live = &fakePlugins{records: slices.Clone(records)}
	f.runs(image)
	do()
	f.agents.records, f.live = f.live.records, f.agents
}

// asks has the owner ask for the image while running, if any, runs: the operator keeps that until
// the grant is there. While an outage lets nothing run, the operator says only what ran last. The resource's generation stays, as it does when a grant changes.
func (f *activationFixture) asks(image, running string) {
	u := &unstructured.Unstructured{Object: map[string]any{
		"metadata": map[string]any{"name": "agent-1", "uid": "uid-one", "generation": int64(2)},
		"spec":     map[string]any{"image": image},
	}}
	u.Object["status"] = map[string]any{"lastDeployed": map[string]any{"image": "made-up/agent:0"}}
	if running != "" {
		u.Object["status"] = map[string]any{"deployed": map[string]any{"image": running}}
	}
	f.agents.records[0] = viewskube.RecordOf(u)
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
	f.runs(one)
	f.approves(t, "fief-1")
	f.upgraded(t, "as it was approved", 0, one)
	f.later()
	f.runs(one)
	f.upgraded(t, "with a change of its grants", 0, one)
	f.runs(two)
	f.upgraded(t, "upgraded", 1, two)
	f.upgraded(t, "a round later", 1, two)
	f.behind(one, func() { f.upgraded(t, "as this core still sees it", 1, two) })
	f.later()
	f.stops = errAgentsToggleOff
	f.runs(three)
	f.upgraded(t, "upgraded again while no agent may run", 2, three)
	if d := cmp.Diff([]views.FiefAgentUpgrade{{From: two, To: three}, {From: one, To: two}}, f.upgradesOf(t)); d != "" {
		t.Errorf("the history's upgrades (-want +got):\n%s", d)
	}
	f.agents.unsynced = true
	f.upgraded(t, "while the plugins aren't known", 2, three)
	f.agents.unsynced = false
	f.agents.records[0].UID = "uid-two"
	f.runs(one)
	f.upgraded(t, "with another install", 2, three)
	_, err := f.ledger.Revoke(t.Context(), revoking("fief-1"))
	noErr(t, "revoking", err)
	if got, err := f.pages().Fief(t.Context(), "fief-1"); err != nil || got.AgentImage != "" {
		t.Errorf("once it is over the page says the agent runs %q, %v, want nothing", got.AgentImage, err)
	}
}

// TestAFiefsPageTellsAnUninstalledAgent reads the page while the agent is installed, once it isn't, once
// another has its name, while the plugins aren't known, and outside a cluster.
func TestAFiefsPageTellsAnUninstalledAgent(t *testing.T) {
	t.Parallel()
	const image = "made-up/agent:1"
	f := newActivationFixture(t)
	f.runs(image)
	f.approves(t, "fief-1")
	f.upgraded(t, "as it was approved", 0, image)
	pages := f.pages()
	pages.agents = fiefAccess{agents: f.agents}.installs()
	there, gone := true, false
	is := func(when string, want *bool) {
		t.Helper()
		got, err := pages.Fief(t.Context(), "fief-1")
		if d := cmp.Diff(want, got.AgentInstalled); err != nil || got.AgentImage != image || d != "" {
			t.Errorf("%s: the page names %q, %v, and whether it is installed (-want +got):\n%s", when, got.AgentImage, err, d)
		}
	}
	is("installed", &there)
	f.agents.unsynced = true
	is("while the plugins aren't known", nil)
	f.agents.unsynced = false
	f.agents.records[0].UID = "uid-two"
	is("with another install", &gone)
	f.agents.records = nil
	is("uninstalled", &gone)
	pages.agents = fiefAccess{}.installs()
	is("outside a cluster", nil)
}

// TestAnUpgradeThatWaitsIsNone has the owner approve a fief while an upgrade of its agent waits
// for its grant, take the upgrade back, and ask for it again: the fief's agent is said to run the
// version it runs, and there is an upgrade only once the grant lets the new one run, though that
// leaves the plugin's generation as it is.
func TestAnUpgradeThatWaitsIsNone(t *testing.T) {
	t.Parallel()
	const one, two = "made-up/agent:1", "made-up/agent:2"
	f := newActivationFixture(t)
	f.asks(two, one)
	f.approves(t, "fief-1")
	f.upgraded(t, "approved while an upgrade waits", 0, one)
	f.later()
	f.asks(one, one)
	f.upgraded(t, "the upgrade taken back", 0, one)
	f.asks(two, one)
	f.upgraded(t, "asked for again", 0, one)
	f.asks(one, "")
	f.upgraded(t, "while it is started again", 0, one)
	f.asks(one, one)
	f.upgraded(t, "started again as it was", 0, one)
	f.asks(two, "")
	f.upgraded(t, "while nothing runs", 0, one)
	f.asks(two, two)
	f.upgraded(t, "granted", 1, two)
	f.asks(one, one)
	f.upgraded(t, "and set back to the one before", 2, one)
	if d := cmp.Diff([]views.FiefAgentUpgrade{{From: two, To: one}, {From: one, To: two}}, f.upgradesOf(t)); d != "" {
		t.Errorf("the history's upgrades (-want +got):\n%s", d)
	}
}

// TestNoFiefIsLeasedToAnAgentThatRunsNothing checks that a fief isn't approved while no version
// of its agent runs, whatever is asked for, and that a leased one still counts as its agent's then.
func TestNoFiefIsLeasedToAnAgentThatRunsNothing(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	f.propose(t, "fief-1", "1000")
	f.asks("made-up/agent:1", "")
	if err := f.fiefs.Approve(t.Context(), "fief-1", terms(fiefs.ModeAutotrade)); !errors.Is(err, fiefsapp.ErrAgentNotRunning) {
		t.Errorf("approving while nothing runs: %v, want ErrAgentNotRunning", err)
	}
	f.asks("made-up/agent:1", "made-up/agent:1")
	noErr(t, "approving once it runs", f.fiefs.Approve(t.Context(), "fief-1", terms(fiefs.ModeAutotrade)))
	f.asks("made-up/agent:1", "")
	r := f.get(t, "fief-1")
	noErr(t, "whether it is the same agent", f.fiefs.SameAgent(t.Context(), &r))
}

// TestUpgradesOfFiefsNotFollowedBefore checks that a proposed fief has none, that the first image
// of a fief approved before images were kept is no upgrade, and that the next is one.
func TestUpgradesOfFiefsNotFollowedBefore(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	f.approves(t, "fief-1")
	f.exec(t, "ALTER TABLE fiefs.agent_image DISABLE TRIGGER agent_image_append_only", "DELETE FROM fiefs.agent_image")
	f.runs("")
	f.propose(t, "proposed", "1000")
	f.upgraded(t, "with no image", 0, "")
	f.runs("made-up/agent:1")
	f.upgraded(t, "with its first", 0, "made-up/agent:1")
	f.runs("made-up/agent:2")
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
	f.runs("made-up/agent:1")
	f.approves(t, "fief-1")
	f.upgraded(t, "as it was approved", 0, "made-up/agent:1")
	f.runs("made-up/agent:2")
	f.outbox.fails = fiefsapp.KindFiefAgentUpgraded
	f.upgraded(t, "while no entry can be made", 0, "made-up/agent:1")
	f.outbox.fails = ""
	const cores = 8
	upgraded, errs := make([]int, cores), make([]error, cores)
	atOnce(cores, func(i int) {
		var ids []fiefs.ID
		ids, errs[i] = f.fiefs.FollowUpgrades(context.WithoutCancel(t.Context()), f.store, f.a.live)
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

// movedOn is the API server as a core reads it that is then held up, while another core enters
// what comes next.
type movedOn struct {
	fiefsapp.AgentInstalls

	meanwhile func()
}

func (m movedOn) AgentInstall(ctx context.Context, agent fiefsapp.AgentID) (fiefsapp.AgentInstall, error) {
	now, err := m.AgentInstalls.AgentInstall(ctx, agent)
	m.meanwhile()
	return now, err //nolint:wrapcheck // the one it stands for says what failed
}

// TestACoreHeldUpEntersNoOldImage has a core read that image 2 runs, and another enter images 2
// and 3 before it goes on: it enters nothing. While the API server can't be asked, nothing is.
func TestACoreHeldUpEntersNoOldImage(t *testing.T) {
	t.Parallel()
	const one, two, three = "made-up/agent:1", "made-up/agent:2", "made-up/agent:3"
	f := newActivationFixture(t)
	f.runs(one)
	f.approves(t, "fief-1")
	f.later()
	f.runs(two)
	f.live = &fakePlugins{unsynced: true}
	f.upgraded(t, "with no answer from the API server", 0, one)
	f.live = f.agents
	held := movedOn{f.a.live, func() {
		f.upgraded(t, "by the other core", 1, two)
		f.later()
		f.runs(three)
		f.upgraded(t, "by the other core again", 2, three)
	}}
	if ids, err := f.fiefs.FollowUpgrades(t.Context(), f.store, held); err != nil || len(ids) != 0 {
		t.Errorf("the core held up entered %v, %v; want nothing", ids, err)
	}
	f.upgraded(t, "after that", 2, three)
}
