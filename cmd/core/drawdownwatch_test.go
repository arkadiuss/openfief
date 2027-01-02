package main

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	attentionpg "github.com/arkadiuss/openfief/internal/attention/postgres"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	executionjobs "github.com/arkadiuss/openfief/internal/execution/jobs"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// uncheckedAfter is how long a look at a fief may fail before the owner is told of it.
const uncheckedAfter = executionapp.UncheckedAfter

// errNotWatched is what the checks of the limits can't say before the watch has.
var errNotWatched = attentionapp.ErrLimitsNotSeen

// watchOf returns the watch of the drawdown limits, as the attention checks read it.
func watchOf(of executionjobs.WatchedFiefs, limits executionjobs.LimitCheck, now func() time.Time, log *slog.Logger) *drawdownWatch {
	return &drawdownWatch{executionjobs.NewDrawdownWatch(of, limits, now, log)}
}

func (w *drawdownWatch) round(ctx context.Context) { w.Round(ctx) }

func (w *drawdownWatch) unwatched() ([]attentionapp.UnwatchedFief, error) { return w.UnwatchedFiefs() }

func (w *drawdownWatch) unjudged() ([]attentionapp.UnjudgedDays, error) { return w.UnjudgedDays() }

// watchedBy returns a watch over the fixture's fiefs and the owner's items that come of it.
func (f *valuedFixture) watchedBy(t *testing.T) (*drawdownWatch, notices) {
	t.Helper()
	now := func() time.Time { return f.at }
	watch := watchOf(f.store, f.checks, now, quiet())
	noErr(t, "migrating", attentionpg.Migrate(t.Context(), f.pool))
	db := joined(f.pool)
	checks := slices.DeleteFunc(attentionapp.TradingChecks(fiefAttention{fiefs: f.store, orders: executionpg.New(db), wakes: noTroubles{}, limits: watch, now: now}.records()),
		func(c attentionapp.Check) bool { return c.Kind == attentiondomain.KindComparisonLate })
	return watch, notices{items: attentionapp.New(attentionpg.New(db), anOwner{}, now, checks...)}
}

// twoHoldings opens fief-1 with 5,000 PLN and has it buy 20 units each of two instruments at
// 100 PLN, which leaves 998 PLN. The second closes at 100 on each of days, and the first on as
// many of them as were delivered. It returns the two.
func (f *valuedFixture) twoHoldings(t *testing.T, days []string, delivered int) []ledger.Instrument {
	t.Helper()
	ins, err := brokertest.Instruments(2)
	noErr(t, "the instruments", err)
	f.venue.trades = ins
	f.sources.params[execution.RuleAllowList][execution.ParamInstruments] = ins[0].String() + "," + ins[1].String()
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	for i, closes := range [][]string{days[:delivered], days} {
		f.in = ins[i]
		f.closeOf(t, "2026-02-27", "100")
		f.buy(t, "fief-1", "buy-"+f.in.Symbol, 20)
		for _, day := range closes {
			f.closeOf(t, day, "100")
		}
	}
	return ins
}

// wantWatched makes a round and fails the test unless fief-1's limit is checked then and the
// fief is active, or suspended at its limit.
func (f *valuedFixture) wantWatched(t *testing.T, w *drawdownWatch, when string, suspended bool) {
	t.Helper()
	w.round(t.Context())
	w.want(t)
	if r := f.get(t, "fief-1"); r.Fief.SuspendedAtLimit() != suspended || (r.Fief.State == fiefs.StateActive) == suspended {
		t.Fatalf("%s the fief is %s, want it suspended at its limit: %t", when, r.Fief.State, suspended)
	}
}

// TestALatePriceHidesNoFall has a fief hold two instruments, one of whose prices is late, too
// old by then or not. The other falls past the limit, and the next round suspends the fief. The
// late price then shows that the fief hadn't fallen that far, which changes nothing by itself:
// the owner approves it again (D-246, D-267).
func TestALatePriceHidesNoFall(t *testing.T) {
	t.Parallel()
	days := []string{"2026-03-02", "2026-03-03", "2026-03-04", "2026-03-05", "2026-03-06", "2026-03-09", "2026-03-10"}
	for name, delivered := range map[string]int{"one trading day": len(days), "more than five trading days": 1} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newValuedFixture(t)
			watch, _ := f.watchedBy(t)
			ins := f.twoHoldings(t, days, delivered)
			f.on(t, "2026-03-12")
			f.wantWatched(t, watch, "before the fall", false)
			// 998 PLN, 20 units at 100 and 20 at 40: 24% below the lease.
			f.in = ins[1]
			f.closeOf(t, "2026-03-11", "40")
			f.wantWatched(t, watch, "after the fall", true)
			f.in = ins[0]
			for _, day := range append(slices.Clone(days[delivered:]), "2026-03-11") {
				f.closeOf(t, day, "200")
			}
			f.wantWatched(t, watch, "with the late price in", true)
			_, err := f.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: newApproval(), Mode: fiefs.ModeAutotrade})
			noErr(t, "approving it again", err)
			f.wantWatched(t, watch, "approved again", false)
		})
	}
}

// TestACorrectedPriceEndsNoSuspension has a fief suspended for a price that is corrected later:
// by the right one it never fell, and it stays suspended until the owner approves it again
// (D-246, D-267).
func TestACorrectedPriceEndsNoSuspension(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	watch, _ := f.watchedBy(t)
	f.holding(t)
	f.closeOf(t, "2026-03-03", "100")
	f.on(t, "2026-03-04")
	f.wantWatched(t, watch, "before the fall", false)
	f.closeOf(t, "2026-03-04", "10")
	f.on(t, "2026-03-05")
	f.wantWatched(t, watch, "after the fall", true)
	f.closeOf(t, "2026-03-04", "100")
	f.wantPeak(t, "5000", "4999")
	f.wantWatched(t, watch, "with the price corrected", true)
	_, err := f.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: newApproval(), Mode: fiefs.ModeAutotrade})
	noErr(t, "approving it again", err)
	f.wantWatched(t, watch, "approved again", false)
}

// TestTheWatchTellsOfAnOutageOnce has the prices of a fief's holding stop for a week while a
// watch checks its limit: the owner is told of the days that weren't judged, once for all of
// them and not again each day. When the fief buys more meanwhile, the old price is no measure
// any more, and the owner is told that the limit isn't checked, and why. Once the prices are
// back the watch suspends the fief for the fall they show, and both items close.
func TestTheWatchTellsOfAnOutageOnce(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	watch, owner := f.watchedBy(t)
	f.holding(t)
	f.closeOf(t, "2026-03-03", "100")
	if _, err := watch.unjudged(); !errors.Is(err, errNotWatched) {
		t.Errorf("before the first round: %v, want errNotWatched", err)
	}
	owner.wantOpen(t)
	f.on(t, "2026-03-04")
	watch.round(t.Context())
	owner.wantOpen(t)
	const unchecked, unjudged = "fief-limit-unchecked account-1/fief-1", "fief-days-unjudged account-1/fief-1/2026-03-03"
	for _, day := range []string{"2026-03-11", "2026-03-12"} {
		f.on(t, day)
		watch.round(t.Context())
		if n := len(owner.wantOpen(t, unjudged)[unjudged].Changes); n != 1 {
			t.Errorf("on %s the item has %d changes, want it raised and nothing more", day, n)
		}
	}
	// A core without trading looks at no fief, and the days are unjudged all the same.
	noticesOf(t, f.ledgerFixture, nil, noTroubles{}, func() time.Time { return f.at }, attentiondomain.KindFiefUnjudged).wantOpen(t, unjudged)
	f.buy(t, "fief-1", "buy-2", 5)
	watch.round(t.Context())
	says(t, owner.wantOpen(t, unjudged, unchecked), unchecked, "the latest price of "+f.in.Symbol+" is from before the fief last bought it")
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
	w := watchOf(s, s, func() time.Time { return at }, quiet())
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
