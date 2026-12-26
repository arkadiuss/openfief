package main

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/riverqueue/river"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
)

// TestServeTellsSpiceDBWhoseAFiefIs takes a fief through the parts that serve makes: the agent
// installed when the owner approves it holds it in SpiceDB once the change's job has run, and
// it becomes active only while agents are switched on.
func TestServeTellsSpiceDBWhoseAFiefIs(t *testing.T) {
	t.Parallel()
	b, ctx := buildTradingOn(t), t.Context()
	b.loads(t)
	b.agents.unsynced = true
	b.proposes(t, "fief-1")
	if err := b.approves(t, "fief-1", demoBank(t)); !errors.Is(err, fiefsapp.ErrAgentUnknown) {
		t.Fatalf("approving while the plugins are unknown: %v, want ErrAgentUnknown", err)
	}
	b.agents.unsynced = false
	noErr(t, "approving", b.approves(t, "fief-1", demoBank(t)))
	b.switches(t, false)
	if err := b.fiefs.Activate(ctx, "fief-1"); !errors.Is(err, fiefsapp.ErrAgentsOff) {
		t.Errorf("activating while agents are off: %v, want ErrAgentsOff", err)
	}
	b.switches(t, true)
	b.activation.round(ctx)
	r, err := fiefspg.New(joined(b.pool)).Read(ctx, "fief-1")
	noErr(t, "reading the fief", err)
	if r.Fief.State != fiefs.StateActive {
		t.Errorf("after a round of the activation the fief is %s, want it active", r.Fief.State)
	}
	b.places(t)
	const holds = "fief:fief-1#agent@agent:agent-1"
	if !slices.Contains(b.model.held, holds) {
		t.Errorf("SpiceDB holds %q, want the agent to have the fief", b.model.held)
	}
}

// TestWithThePolicyNobodyIsToldOfFiefs checks that a core over the grants table has no job, no
// loop and nothing between the fiefs and the audit log.
func TestWithThePolicyNobodyIsToldOfFiefs(t *testing.T) {
	t.Parallel()
	a := &access{fiefs: fiefAccess{log: quiet()}}
	f := newLedgerFixture(t)
	noErr(t, "publishing", a.telling(nowhere{}, f.outbox.insert).Enqueue(t.Context(), []fiefsapp.Event{{Kind: "fief.approve", Fief: "f1"}}))
	if got := jobsOf(t, f.pool); len(got) != 0 {
		t.Errorf("fiefs %q are to be written, want none", got)
	}
	if got := a.fiefJobs(); len(got) != 0 {
		t.Errorf("%d jobs, want none", len(got))
	}
	noErr(t, "following", a.followFiefs(t.Context(), nil))
}

// TestTheCoreRepairsWhatSpiceDBLacks approves a fief whose job never runs: the core that
// follows the fiefs writes it all the same.
func TestTheCoreRepairsWhatSpiceDBLacks(t *testing.T) {
	t.Parallel()
	b := buildTradingOn(t)
	b.loads(t)
	b.opens(t, "fief-1", demoBank(t))
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	noErr(t, "repairing", b.access.fiefs.repair(ctx, b.access.authorization))
	if !slices.Contains(b.model.held, "fief:fief-1#agent@agent:agent-1") {
		t.Errorf("SpiceDB holds %q, want the agent to have the fief", b.model.held)
	}
}

// places runs the jobs that write the changed fiefs to SpiceDB.
func (b *builtTrading) places(t *testing.T) {
	t.Helper()
	jobs := b.access.fiefJobs()
	if len(jobs) != 1 {
		t.Fatalf("%d jobs, want the one that places fiefs", len(jobs))
	}
	noErr(t, "registering", jobs[0].Register(river.NewWorkers()))
	w := &fiefPlacer{access: b.access.fiefs, az: b.access.authorization}
	for _, id := range jobsOf(t, b.pool) {
		noErr(t, "placing", w.Work(t.Context(), &river.Job[placeFiefArgs]{Args: placeFiefArgs{Fief: id}}))
	}
}
