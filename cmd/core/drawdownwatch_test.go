package main

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	attentionpg "github.com/arkadiuss/openfief/internal/attention/postgres"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// TestTheWatchTellsOfAnOutageOnce has the prices of a fief's holding stop for a week while a
// watch checks its limit: the owner is told that the limit isn't checked and of the days that
// weren't judged, once for all of them and not again each day. Once the prices are back the
// watch suspends the fief for the fall they show, and both items close.
func TestTheWatchTellsOfAnOutageOnce(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	now := func() time.Time { return f.at }
	watch := &drawdownWatch{fiefs: f.store, limits: f.checks, now: now, log: quiet()}
	noErr(t, "migrating", attentionpg.Migrate(t.Context(), f.pool))
	db := joined(f.pool)
	checks := slices.DeleteFunc(attentionapp.TradingChecks(&fiefAttention{fiefs: f.store, orders: executionpg.New(db), wakes: noTroubles{}, limits: watch, now: now}),
		func(c attentionapp.Check) bool { return c.Kind == attentiondomain.KindComparisonLate })
	owner := notices{items: attentionapp.New(attentionpg.New(db), anOwner{}, now, checks...)}
	f.holding(t)
	f.closeOf(t, "2026-03-03", "100")
	if err := owner.items.Sweep(t.Context()); !errors.Is(err, errNotWatched) {
		t.Errorf("a sweep before the first round: %v, want errNotWatched", err)
	}
	f.on(t, "2026-03-04")
	watch.round(t.Context())
	owner.wantOpen(t)
	const unchecked, unjudged = "fief-limit-unchecked account-1/fief-1", "fief-days-unjudged account-1/fief-1/2026-03-03"
	for _, day := range []string{"2026-03-11", "2026-03-12"} {
		f.on(t, day)
		watch.round(t.Context())
		items := owner.wantOpen(t, unjudged, unchecked)
		says(t, items, unchecked, "the latest price of "+f.in.Symbol+" is too old")
		if n := len(items[unjudged].Changes) + len(items[unchecked].Changes); n != 2 {
			t.Errorf("on %s the two items have %d changes, want each raised and nothing more", day, n)
		}
	}
	for _, day := range []string{"2026-03-04", "2026-03-05", "2026-03-06", "2026-03-09", "2026-03-10", "2026-03-11"} {
		f.closeOf(t, day, "50")
	}
	watch.round(t.Context())
	owner.wantOpen(t, "fief-suspended account-1/fief-1")
}

// scriptedLimits are fiefs whose checks a test scripts.
type scriptedLimits struct {
	found map[fiefs.ID]executionapp.Drawdown
	down  map[fiefs.ID]bool
}

func (s *scriptedLimits) Followable(context.Context) ([]fiefs.ID, error) {
	out := make([]fiefs.ID, 0, len(s.found))
	for id := range s.found {
		out = append(out, id)
	}
	return out, nil
}

func (*scriptedLimits) Account(context.Context, fiefs.ID) (ledger.AccountID, fiefs.Mode, error) {
	return "account-1", fiefs.ModeAutotrade, nil
}

func (s *scriptedLimits) Check(_ context.Context, id fiefs.ID) (executionapp.Drawdown, error) {
	if s.down[id] {
		return executionapp.Drawdown{}, errSourceDown
	}
	return s.found[id], nil
}

// unknownFor is an active fief whose value isn't known for why.
func unknownFor(why fiefs.UnknownWhy) executionapp.Drawdown {
	return executionapp.Drawdown{Outcome: executionapp.Outcome{Fief: fiefs.StateActive}, Unknown: &fiefs.ValueUnknownError{Why: why}}
}

// TestAFiefThatCannotBeCheckedIsToldOf has the check of one fief fail from the start and
// another's stop working: neither keeps the others from being checked, what was found before
// stands, and both are told of after a quarter of an hour and not before.
func TestAFiefThatCannotBeCheckedIsToldOf(t *testing.T) {
	t.Parallel()
	swept := unknownFor(fiefs.UnknownFlowWaits)
	swept.Unvalued = &fiefsapp.UnvaluedSweep{}
	s := &scriptedLimits{
		found: map[fiefs.ID]executionapp.Drawdown{
			"stops": unknownFor(fiefs.UnknownNoPrice), "swept": swept, "well": {Outcome: executionapp.Outcome{Fief: fiefs.StateActive}}, "never": {},
		},
		down: map[fiefs.ID]bool{"never": true},
	}
	at := time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
	w := &drawdownWatch{fiefs: s, limits: s, now: func() time.Time { return at }, log: quiet()}
	w.round(t.Context())
	if _, err := w.unwatched(); !errors.Is(err, errNotWatched) {
		t.Errorf("with a fief that was never checked: %v, want errNotWatched", err)
	}
	s.down["stops"] = true
	at = at.Add(uncheckedAfter - time.Second)
	w.round(t.Context())
	if _, err := w.unwatched(); !errors.Is(err, errNotWatched) {
		t.Errorf("just before the time is up: %v, want errNotWatched", err)
	}
	at = at.Add(time.Second)
	w.round(t.Context())
	w.want(t, "never:", "stops:no_price")
	at = at.Add(uncheckedAfter)
	w.want(t, "never:", "stops:")
	s.down = nil
	s.found["never"] = executionapp.Drawdown{}
	w.round(t.Context())
	w.want(t, "stops:no_price")
	delete(s.found, "stops")
	w.round(t.Context())
	w.want(t)
}

// want checks which fiefs are unwatched, and why.
func (w *drawdownWatch) want(t *testing.T, want ...string) {
	t.Helper()
	found, err := w.unwatched()
	noErr(t, "the unwatched fiefs", err)
	got := make([]string, 0, len(found))
	for _, f := range found {
		got = append(got, f.Fief+":"+f.Why)
	}
	if diff := cmp.Diff(want, got, cmpopts.EquateEmpty(), cmpopts.SortSlices(strings.Compare)); diff != "" {
		t.Errorf("the unwatched fiefs (-want +got):\n%s", diff)
	}
}
