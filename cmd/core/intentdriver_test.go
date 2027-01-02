package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionjobs "github.com/arkadiuss/openfief/internal/execution/jobs"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// errNotDriven is what the check of the stuck intents can't say before the driver has.
var errNotDriven = attentionapp.ErrIntentsNotSeen

// driverOf returns the driver of the waiting intents, as the attention checks read it.
func driverOf(rounds executionjobs.WaitingRounds, asking executionjobs.AskingRounds, waiting executionjobs.WaitingIntents, of executionjobs.FiefAccounts, now func() time.Time, quiet *quietFailures) *intentDriver {
	return newIntentDriver(&executionjobs.Driving{Rounds: rounds, Asking: asking, Waiting: waiting, Fiefs: of, Now: now}, quiet)
}

func (d *intentDriver) round(ctx context.Context) { d.Round(ctx) }

func (d *intentDriver) stuckLong() ([]attentionapp.StuckIntents, error) { return d.StuckIntents() }

// TestTheDriverMovesOnWhatWaits leaves an intent reserved, as a core that died before it
// routed it does: a driver's round routes it. One whose fief's scope expired while it awaited
// the owner is ended by the next.
func TestTheDriverMovesOnWhatWaits(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	ends := f.awaiting(t)
	d := driverOf(executionapp.NewRouter(f.ledger, func(context.Context, fiefs.ID, error) {}), &scriptedWaiting{},
		f.ledger, f.store, func() time.Time { return f.at }, newQuietFailures(quiet(), time.Now))
	d.round(t.Context())
	if got := f.state(t, "agents"); got != "awaiting_approval" {
		t.Errorf("before its scope ends the intent is %s", got)
	}
	f.at = ends
	d.round(t.Context())
	if got := f.state(t, "agents"); got != "released" {
		t.Errorf("once its scope ended the intent is %s, want it released", got)
	}
	if stuck, err := d.stuckLong(); err != nil || len(stuck) != 0 {
		t.Errorf("stuck are %v, %v; want none", stuck, err)
	}
}

// scriptedWaiting are the waiting intents a test names, and rounds that do nothing.
type scriptedWaiting struct {
	waiting []executionapp.Waiting
	err     error
}

func (s *scriptedWaiting) Waiting(context.Context) ([]executionapp.Waiting, error) {
	return s.waiting, s.err
}

func (s *scriptedWaiting) RouteWaiting(context.Context) error { return s.err }

func (s *scriptedWaiting) AskWaiting(context.Context) error { return s.err }

// TestIntentsNothingCanEndAreToldOf has intents wait whose fief's rules can't be read, which
// have no end of their scope: the owner is told after a quarter of an hour, not of the owner's
// own sale, which never has one, and not once the rules are read again.
func TestIntentsNothingCanEndAreToldOf(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
	s := &scriptedWaiting{waiting: []executionapp.Waiting{
		{Intent: "a", Fief: "fief-1", Origin: execution.OriginAgent},
		{Intent: "b", Fief: "fief-1", Origin: execution.OriginAgent},
		{Intent: "c", Fief: "fief-2", Origin: execution.OriginSellAll},
		{Intent: "d", Fief: "fief-3", Origin: execution.OriginAgent, ScopeEndsAt: at.Add(time.Hour)},
	}}
	now := func() time.Time { return at }
	d := driverOf(s, s, s, &scriptedLimits{}, now, newQuietFailures(quiet(), now))
	notYet := func(when string) {
		t.Helper()
		if _, err := d.stuckLong(); !errors.Is(err, errNotDriven) {
			t.Errorf("%s: %v, want errNotDriven", when, err)
		}
	}
	notYet("before a round")
	d.round(t.Context())
	at = at.Add(uncheckedAfter - time.Second)
	d.round(t.Context())
	notYet("just before the time is up")
	at = at.Add(time.Second)
	s.err = errSourceDown
	d.round(t.Context())
	got, err := d.stuckLong()
	noErr(t, "the stuck intents", err)
	if diff := cmp.Diff([]attentionapp.StuckIntents{{Account: "account-1", Fief: "fief-1", Intents: 2}}, got); diff != "" {
		t.Errorf("stuck intents (-want +got):\n%s", diff)
	}
	s.err, s.waiting = nil, s.waiting[2:]
	d.round(t.Context())
	if got, err := d.stuckLong(); err != nil || len(got) != 0 {
		t.Errorf("with the rules back stuck are %v, %v; want none", got, err)
	}
}
