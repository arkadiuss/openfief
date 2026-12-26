package main

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/orchestration/jobs"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// theirAgents is an authorizer that lets every agent act on its fief.
type theirAgents struct{ fiefKnower }

func (theirAgents) AgentMayAct(context.Context, identity.AgentID, identity.FiefRecord) (bool, error) {
	return true, nil
}

// wakesOf returns the fief's wakes, oldest first: each its cause, state and failure.
func (b *builtTrading) wakesOf(t *testing.T, fief fiefs.ID) []string {
	t.Helper()
	const all = 100
	found, err := b.wakes.History(t.Context(), fief, all)
	noErr(t, "the wakes", err)
	out := make([]string, 0, len(found))
	for i := range found {
		out = append(out, strings.TrimSpace(strings.Join([]string{string(found[i].Cause), string(found[i].State), string(found[i].Failure)}, " ")))
	}
	slices.Reverse(out)
	return out
}

// startsAFief makes the trading with fief-1 active on a thesis there is.
func startsAFief(t *testing.T) *builtTrading {
	t.Helper()
	b := buildTradingOn(t)
	b.loads(t)
	noErr(t, "saving the thesis", thesispg.New(joined(b.pool)).Save(t.Context(), fiefThesis, 0, time.Now(), draftSaying(t, "Demand lasts."), nil))
	b.opens(t, "fief-1", demoBank(t))
	return b
}

// TestTheCoreWakesAgents has a fief become active over the parts serve makes, with the trading's
// jobs on River as serve runs them. Its agent's wake is recorded and ends as not started, since
// nothing can start an agent yet, and the audit log says each step of it.
func TestTheCoreWakesAgents(t *testing.T) {
	t.Parallel()
	b := startsAFief(t)
	workers, queues := river.NewWorkers(), map[string]river.QueueConfig{}
	var periodic []*river.PeriodicJob
	for _, j := range b.jobs() {
		noErr(t, "registering", j.Register(workers))
		queues[j.Queue] = river.QueueConfig{MaxWorkers: j.MaxWorkers}
		periodic = append(periodic, j.Periodic...)
	}
	client, err := river.NewClient(riverpgxv5.New(b.pool), &river.Config{
		Schema: valuationpg.RiverSchema, Workers: workers, Queues: queues, PeriodicJobs: periodic, Logger: quiet(),
	})
	noErr(t, "river", err)
	noErr(t, "starting", client.Start(t.Context()))
	defer func() { noErr(t, "stopping", client.Stop(context.WithoutCancel(t.Context()))) }()
	(&ledgerFixture{pool: b.pool}).until(t, "SELECT EXISTS (SELECT FROM orchestration.wake WHERE ended_at IS NOT NULL)")
	if got := b.wakesOf(t, "fief-1"); !slices.Equal(got, []string{"activation failed not_started"}) {
		t.Errorf("the wakes are %q, want one that didn't start", got)
	}
	entries := strings.Join(wakeEntries(t, b.pool), "\n")
	for _, step := range []string{"change=recorded cause=activation", "change=running", "change=failed cause=not_started"} {
		if !strings.Contains(entries, "system/core wake_changed ok fief=fief-1 agent=agent-1") || !strings.Contains(entries, step) {
			t.Errorf("no entry says %q:\n%s", step, entries)
		}
	}
}

// wakeEntries returns the entries of wakes that wait for the audit log, oldest first.
func wakeEntries(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	f := &outboxFixture{pool: pool}
	var out []string
	for _, j := range f.jobs(t) {
		if j.Action != string(identity.ActionWakeChanged) {
			continue
		}
		words := []string{j.ActorKind + "/" + j.ActorID, j.Action, j.Outcome}
		for _, r := range j.Refs {
			words = append(words, r.Kind+"="+r.ID)
		}
		out = append(out, strings.Join(words, " "))
	}
	return out
}

// TestAWakeNeedsOneConnection has every connection of the core's pool but one taken: looking at
// the fiefs, recording a wake and running it still go through. A step that needed a second one
// while it holds the first would wait for ever once as many run as the pool has connections.
func TestAWakeNeedsOneConnection(t *testing.T) {
	t.Parallel()
	b := startsAFief(t)
	for range b.pool.Config().MaxConns - 1 {
		taken, err := b.pool.Acquire(t.Context())
		noErr(t, "taking a connection", err)
		t.Cleanup(taken.Release)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	f := &wakesFixture{ledgerFixture: &ledgerFixture{pool: b.pool}, wakes: b.wakes.Wakes}
	noErr(t, "looking", b.wakes.Tick(ctx))
	for {
		j := f.job(t)
		if j == nil {
			break
		}
		switch j.kind {
		case jobs.Consider{}.Kind():
			var a jobs.Consider
			noErr(t, "reading a job", json.Unmarshal(j.args, &a))
			noErr(t, "looking at the fief", b.wakes.Consider(ctx, a.Fief))
		case jobs.Run{}.Kind():
			var a jobs.Run
			noErr(t, "reading a job", json.Unmarshal(j.args, &a))
			if _, err := b.wakes.Run(ctx, a.Wake); !errors.Is(err, errNoAgentStarted) {
				t.Errorf("running the wake: %v, want errNoAgentStarted", err)
			}
		}
	}
	if got := b.wakesOf(t, "fief-1"); !slices.Equal(got, []string{"activation failed not_started"}) {
		t.Errorf("the wakes are %q", got)
	}
	_, err := b.wakes.Unwoken(ctx)
	noErr(t, "whom nobody woke", err)
}

// TestAWakeEndsWithTheCore has the core begin to stop while an agent is awake: its wake ends as
// cut short at once, long before its time is up.
func TestAWakeEndsWithTheCore(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	stopping := make(chan struct{})
	f.runner.OnRun(func(ctx context.Context, _ *orchestrationapp.Wake) error {
		close(stopping)
		<-ctx.Done()
		return ctx.Err()
	})
	f.tick(t, "2026-03-02 11:00")
	f.receive(t, orchestration.EventFill, "fill-1")
	noErr(t, "looking", f.wakes.Consider(t.Context(), "fief-1"))
	open, err := f.wakes.Store.OpenWake(t.Context(), "fief-1")
	noErr(t, "the wake", err)
	w := &agentWakes{Wakes: f.wakes, stopping: stopping, log: quiet()}
	if _, err := w.Run(t.Context(), open.ID); !errors.Is(err, context.Canceled) {
		t.Errorf("running it: %v, want its end", err)
	}
	f.want(t, "event failed core_stopped fill-1")
}
