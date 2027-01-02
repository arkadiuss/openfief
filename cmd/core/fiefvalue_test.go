package main

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
	valuationapp "github.com/arkadiuss/openfief/internal/valuation/app"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// valuedFixture is the budget ledger's fixture with its fiefs valued by stored closes. It
// is Monday 2 March 2026, and the drawdown limit of its fiefs is 20%.
type valuedFixture struct {
	*ledgerFixture

	venue  *simulatedVenue
	closes *valuationpg.Store
	worth  *fiefsapp.Worth
	checks *executionapp.Drawdowns
}

func newValuedFixture(t *testing.T) *valuedFixture {
	t.Helper()
	f := &valuedFixture{ledgerFixture: newLedgerFixture(t)}
	f.venue = &simulatedVenue{trades: []ledger.Instrument{f.in}, loc: time.UTC}
	f.restart(t)
	return f
}

// restart makes every use case anew over the same database, as a core that starts does.
func (f *valuedFixture) restart(t *testing.T) {
	t.Helper()
	store, err := joinedStore(f.pool)
	noErr(t, "the prices' store", err)
	closes, err := newStoredCloses(f.pool, f.venue)
	noErr(t, "the closes", err)
	f.closes = store
	f.valuedBy(fiefsapp.NewWorth(f.store, closes, time.UTC))
}

// valuedBy makes the use cases that value a fief by worth.
func (f *valuedFixture) valuedBy(worth *fiefsapp.Worth) {
	f.worth = worth
	intents := executionpg.New(joined(f.pool))
	f.fiefs = fiefsapp.New(f.store, fixtureSleeveCash(f.sources), f.sources, f.worth, intents, f.sources, f.outbox).
		WithAgentSwitch(agentsOn{}).WithAgentInstalls(everyAgent{}).WithAgentEvals(f.sources)
	f.ledger = executionapp.New(f.store, intents, f.sources, f.fiefs, f.sources, f.outbox)
	f.checks = executionapp.NewDrawdowns(f.ledger, f.worth)
}

// closeOf stores the close of the fixture's instrument on day.
func (f *valuedFixture) closeOf(t *testing.T, day, price string) {
	t.Helper()
	noErr(t, "storing a close", f.closes.SavePrices(t.Context(), []valuation.Price{
		{Instrument: f.in.String(), Date: demoDate(t, day), Close: zloty(t, price), Source: "market-1"},
	}, nil))
}

// on sets the clock to ten in the morning of day, UTC.
func (f *valuedFixture) on(t *testing.T, day string) {
	t.Helper()
	at, err := time.Parse(time.DateTime, day+" 10:00:00")
	noErr(t, "the time", err)
	f.at = at
}

// check checks the fief fief-1 against its limit, and fails the test on an error.
func (f *valuedFixture) check(t *testing.T) executionapp.Drawdown {
	t.Helper()
	got, err := f.checks.Check(t.Context(), "fief-1")
	noErr(t, "checking the drawdown limit", err)
	return got
}

// newest is the day as a missed one, whose close is the newest stored.
func (f *valuedFixture) newest(t *testing.T, day string) []fiefsapp.MissedDay {
	t.Helper()
	return []fiefsapp.MissedDay{{Day: demoDate(t, day), Why: &fiefs.ValueUnknownError{Why: fiefs.UnknownCloseProvisional, Instrument: f.in}}}
}

// peak returns the fief's peak and value now.
func (f *valuedFixture) peak(t *testing.T) fiefsapp.Valued {
	t.Helper()
	r := f.get(t, "fief-1")
	v, err := f.worth.Valuation(t.Context(), &r)
	noErr(t, "valuing the fief", err)
	return v
}

// wantPeak fails the test unless the fief's peak and value are these.
func (f *valuedFixture) wantPeak(t *testing.T, peak, value string) {
	t.Helper()
	if v := f.peak(t); v.Peak.Amount().String() != peak || v.Value.Amount().String() != value {
		t.Errorf("the fief's peak and value are %s and %s, want %s and %s", v.Peak, v.Value, peak, value)
	}
}

// wantOldest fails the test unless the oldest close behind the fief's value is of day.
func (f *valuedFixture) wantOldest(t *testing.T, day string) {
	t.Helper()
	if got := f.peak(t).Oldest; got.String() != day {
		t.Errorf("the fief is valued by a close of %s, want %s", got, day)
	}
}

// holding opens fief-1 with 5,000 PLN and has it buy 40 units at 100 PLN, for a fee of
// 1 PLN, on Monday, whose close is 100 too. It has 999 PLN in cash then.
func (f *valuedFixture) holding(t *testing.T) {
	t.Helper()
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.closeOf(t, "2026-02-27", "100")
	f.buy(t, "fief-1", "buy-1", 40)
	f.closeOf(t, "2026-03-02", "100")
}

// TestAFiefIsSuspendedAtItsDrawdownLimit checks the limit at one PLN on either side of it:
// 20% below 5,000 PLN. What is suspended releases the agent's intents, says so once in one
// event and sells nothing (D-246).
func TestAFiefIsSuspendedAtItsDrawdownLimit(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.holding(t)
	f.on(t, "2026-03-04")
	f.closeOf(t, "2026-03-03", "75.05")
	if got, want := f.check(t), (executionapp.Drawdown{Outcome: executionapp.Outcome{Fief: fiefs.StateActive}, Missed: f.newest(t, "2026-03-03")}); !reflect.DeepEqual(got, want) {
		t.Fatalf("worth 4,001 PLN the check found %+v, want %+v", got, want)
	}
	f.submit(t, "fief-1", "buy-2", execution.SideBuy, 1)
	f.on(t, "2026-03-05")
	f.closeOf(t, "2026-03-04", "75")
	got := f.check(t)
	want := executionapp.Drawdown{Outcome: executionapp.Outcome{Fief: fiefs.StateSuspended, Released: []execution.IntentID{"buy-2"}}, Reached: true, Missed: f.newest(t, "2026-03-04")}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("worth 3,999 PLN the check found %+v, want %+v", got, want)
	}
	r := f.get(t, "fief-1")
	if r.Fief.Suspension != fiefs.SuspensionDrawdownLimit || !r.Fief.Budget.Units(f.in).Equal(quantity(40)) {
		t.Errorf("the fief is suspended for %q with %v units, want the drawdown limit and all 40", r.Fief.Suspension, r.Fief.Budget.Units(f.in))
	}
	// Whoever checked it may have died before it raised the item.
	f.restart(t)
	if again := f.check(t); !again.Reached || len(again.Released) != 0 {
		t.Errorf("a second check found %+v, want the fief at its limit still", again)
	}
	told := slices.DeleteFunc(f.events(t, "fief-1"), func(kind string) bool { return kind != "fief.suspend" })
	if len(told) != 1 {
		t.Errorf("%d events say that the fief was suspended, want 1", len(told))
	}
}

// TestThePeakIsKeptOverARestart checks that a close the fief has fallen from since still
// counts once the core starts again, that no lower one lowers it, and that days nobody
// looked at are looked at in their order, each with what the fief held then. The newest
// close, which its source may still correct, raises no peak, so a wrong one leaves none.
func TestThePeakIsKeptOverARestart(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.holding(t)
	f.on(t, "2026-03-06")
	f.closeOf(t, "2026-03-03", "150")
	f.closeOf(t, "2026-03-04", "130")
	f.closeOf(t, "2026-03-05", "1200")
	if got := f.check(t); got.Reached || !reflect.DeepEqual(got.Missed, f.newest(t, "2026-03-05")) {
		t.Fatalf("with a close ten times too high the check found %+v, want an active fief and that day missed", got)
	}
	f.restart(t)
	f.wantPeak(t, "6999", "48999")
	f.closeOf(t, "2026-03-05", "120")
	if got := f.check(t); got.Reached {
		t.Fatalf("once it is corrected the check found %+v, want an active fief", got)
	}
	f.wantPeak(t, "6999", "5799")
	// A price delivered again changes no day that has its value.
	f.closeOf(t, "2026-03-03", "100")
	f.wantPeak(t, "6999", "5799")
	f.on(t, "2026-03-07")
	f.closeOf(t, "2026-03-06", "115")
	if got := f.check(t); !got.Reached {
		t.Errorf("20%% below its peak the check found %+v, want the fief suspended", got)
	}
}

// TestManyCoresCheckAFiefAtOnce has many checks of the same fief run at once:
// every day is valued once, the fief is suspended once, and each of them says so.
func TestManyCoresCheckAFiefAtOnce(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.holding(t)
	f.on(t, "2026-03-06")
	f.closeOf(t, "2026-03-03", "150")
	f.closeOf(t, "2026-03-04", "140")
	f.closeOf(t, "2026-03-05", "110")
	// More than the pool has connections.
	const cores = 2 * ledgerConns
	reached := make([]bool, cores)
	errs := make([]error, cores)
	var wg sync.WaitGroup
	for i := range cores {
		wg.Go(func() {
			got, err := f.checks.Check(t.Context(), "fief-1")
			reached[i], errs[i] = got.Reached, err
		})
	}
	wg.Wait()
	noErr(t, "checking", errors.Join(errs...))
	n := 0
	for _, r := range reached {
		if r {
			n++
		}
	}
	told := slices.DeleteFunc(f.events(t, "fief-1"), func(kind string) bool { return kind != "fief.suspend" })
	if len(told) != 1 {
		t.Errorf("%d events say that the fief was suspended, want 1", len(told))
	}
	if days := one[int](t, f.ledgerFixture, "SELECT count(*) FROM fiefs.day_value"); n != cores || days != 3 {
		t.Errorf("%d checks found the fief at its limit and %d days have a value, want %d and 3", n, days, cores)
	}
	f.wantPeak(t, "6999", "5399")
}

// TestAnUnknownValueSuspendsNothing checks each way a fief's value isn't known: the check
// says why, and neither suspends the fief nor moves its peak.
func TestAnUnknownValueSuspendsNothing(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		// prepare leaves the fief on 2026-03-05 with a value nobody can tell.
		prepare func(t *testing.T, f *valuedFixture)
		want    fiefs.UnknownWhy
	}{
		"a disputed close": {func(t *testing.T, f *valuedFixture) {
			t.Helper()
			f.closeOf(t, "2026-03-03", "100")
			f.closeOf(t, "2026-03-04", "10")
			f.crossCheck(t, "2026-03-04", "100")
		}, fiefs.UnknownPriceDisputed},
		"a close in another currency": {func(t *testing.T, f *valuedFixture) {
			t.Helper()
			euro, err := kernel.ParseCurrency("EUR")
			noErr(t, "the currency", err)
			noErr(t, "storing a close", f.closes.SavePrices(t.Context(), []valuation.Price{
				{Instrument: f.in.String(), Date: demoDate(t, "2026-03-04"), Close: kernel.NewMoney(kernel.NewDecimal(10, 0), euro), Source: "market-1"},
			}, nil))
		}, fiefs.UnknownOtherCurrency},
		"no calendar, too old and bought since": {func(t *testing.T, f *valuedFixture) {
			t.Helper()
			f.on(t, "2026-03-11")
			f.noCalendar(t)
			f.buy(t, "fief-1", "buy-2", 5)
		}, fiefs.UnknownPriceBeforeBuy},
		"a close too old, and bought since": {func(t *testing.T, f *valuedFixture) {
			t.Helper()
			f.on(t, "2026-03-11")
			f.buy(t, "fief-1", "buy-2", 5)
		}, fiefs.UnknownPriceBeforeBuy},
		"no history": {func(t *testing.T, f *valuedFixture) {
			t.Helper()
			f.forgetBooks(t)
		}, fiefs.UnknownNoHistory},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newValuedFixture(t)
			f.holding(t)
			f.on(t, "2026-03-05")
			tt.prepare(t, f)
			got := f.check(t)
			if got.Reached || got.Fief != fiefs.StateActive || got.Unknown == nil || got.Unknown.Why != tt.want || !got.Unwatched() || got.Unvalued != nil {
				t.Errorf("the check found %+v (%v), want an active fief whose value isn't known for %s", got, got.Unknown, tt.want)
			}
			r := f.get(t, "fief-1")
			if v, err := f.fiefs.Valuation(t.Context(), &r); !errors.Is(err, fiefsapp.ErrFlowUnvalued) || !errors.Is(err, fiefs.ErrValueUnknown) {
				t.Errorf("the value is %v, %v; want it refused", v, err)
			}
		})
	}
}

// noCalendar leaves the fixture's market without a calendar.
func (f *valuedFixture) noCalendar(t *testing.T) {
	t.Helper()
	f.venue = &simulatedVenue{loc: time.UTC}
	f.restart(t)
}

// TestTheLimitIsCheckedByAnyStoredClose checks a fief by a close that values nothing else, as
// it is too old or its age isn't known. A sale since changes nothing about that. The peak and
// what a re-approval goes by stay unknown.
func TestTheLimitIsCheckedByAnyStoredClose(t *testing.T) {
	t.Parallel()
	for name, prepare := range map[string]func(t *testing.T, f *valuedFixture){
		"no calendar": func(t *testing.T, f *valuedFixture) { t.Helper(); f.noCalendar(t) },
		"too old":     func(t *testing.T, f *valuedFixture) { t.Helper(); f.on(t, "2026-03-12") },
		"too old, and sold some since": func(t *testing.T, f *valuedFixture) {
			t.Helper()
			f.on(t, "2026-03-12")
			_, err := f.fill(t, f.place(t, "fief-1", "sell-1", execution.SideSell, 1), f.fillOf(t, "exec-sell", 1))
			noErr(t, "selling", err)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newValuedFixture(t)
			f.holding(t)
			f.on(t, "2026-03-05")
			prepare(t, f)
			if got := f.check(t); got.Reached || got.Unwatched() {
				t.Fatalf("at the price it bought for the check found %+v, want an active fief whose limit is watched", got)
			}
			f.closeOf(t, "2026-03-03", "50")
			if got := f.check(t); !got.Reached || got.Unwatched() {
				t.Errorf("after the fall the check found %+v, want the fief suspended", got)
			}
			r := f.get(t, "fief-1")
			if v, err := f.fiefs.Valuation(t.Context(), &r); !errors.Is(err, fiefs.ErrValueUnknown) {
				t.Errorf("the value is %v, %v; want it refused", v, err)
			}
		})
	}
}

// crossCheck stores another source's price of the fixture's instrument.
func (f *valuedFixture) crossCheck(t *testing.T, day, price string) {
	t.Helper()
	noErr(t, "storing a cross-check price", f.closes.SaveCrossCheckPrices(t.Context(), []valuation.CrossCheckPrice{
		{Instrument: f.in.String(), Date: demoDate(t, day), Close: zloty(t, price), Source: "broker-1"},
	}))
}

// acknowledge has the owner acknowledge every flagged price check.
func (f *valuedFixture) acknowledge(t *testing.T) {
	t.Helper()
	checks, err := valuationapp.NewCrossChecks(f.closes, nil).PriceChecks(t.Context())
	noErr(t, "the price checks", err)
	for i := range checks {
		if checks[i].Status != valuation.PriceFlagged {
			continue
		}
		ack, err := valuation.Acknowledge(&checks[i])
		noErr(t, "acknowledging", err)
		noErr(t, "storing it", f.closes.AppendPriceCheckAcknowledgement(t.Context(), &ack))
	}
}

// forgetBooks takes away what the fiefs held, as for one opened before it was stored.
func (f *valuedFixture) forgetBooks(t *testing.T) {
	t.Helper()
	_, err := f.pool.Exec(t.Context(), "ALTER TABLE fiefs.book DISABLE TRIGGER book_append_only; DELETE FROM fiefs.book; ALTER TABLE fiefs.book ENABLE TRIGGER book_append_only")
	noErr(t, "forgetting the books", err)
}

// TestAnAcknowledgedCloseCountsForItsOwnDay checks a disputed close that the owner
// acknowledges days later, when the price is back: a fall still suspends the fief, and a
// high still raises the peak that the days after it are measured from.
func TestAnAcknowledgedCloseCountsForItsOwnDay(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		disputed, peak string
	}{
		"a fall": {"70", "5000"},
		"a high": {"160", "7399"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newValuedFixture(t)
			f.holding(t)
			f.on(t, "2026-03-05")
			f.closeOf(t, "2026-03-03", tt.disputed)
			f.crossCheck(t, "2026-03-03", "100")
			f.closeOf(t, "2026-03-04", "100")
			got := f.check(t)
			if missed := got.Unjudged(); got.Reached || got.Unknown != nil || len(missed) != 1 || missed[0].Why.Why != fiefs.UnknownPriceDisputed {
				t.Fatalf("with a disputed close the check found %+v, want Tuesday missed", got)
			}
			f.acknowledge(t)
			if got = f.check(t); !got.Reached || len(got.Unjudged()) != 0 {
				t.Errorf("once it is acknowledged the check found %+v, want the fief suspended", got)
			}
			f.wantPeak(t, tt.peak, "4999")
		})
	}
}

// TestAnAcknowledgedFallFromBeforeAReactivationIsPast checks that a day from before the
// owner made the fief active again no longer suspends it.
func TestAnAcknowledgedFallFromBeforeAReactivationIsPast(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.holding(t)
	f.on(t, "2026-03-05")
	f.closeOf(t, "2026-03-03", "70")
	f.crossCheck(t, "2026-03-03", "100")
	f.closeOf(t, "2026-03-04", "100")
	f.check(t)
	_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
	noErr(t, "suspending", err)
	_, err = f.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: newApproval(), Mode: fiefs.ModeAutotrade})
	noErr(t, "reapproving", err)
	f.acknowledge(t)
	if got := f.check(t); got.Reached || len(got.Unjudged()) != 0 || got.Fief != fiefs.StateActive {
		t.Errorf("the check found %+v, want an active fief", got)
	}
}

// TestADayWaitsForItsOwnClose checks that a day whose close isn't in yet isn't valued by
// the one before, and that a session with no close at all is, once a later one is in.
func TestADayWaitsForItsOwnClose(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.holding(t)
	f.on(t, "2026-03-04")
	got := f.check(t)
	if got.Unknown != nil || len(got.Missed) != 2 || got.Missed[1].Why.Why != fiefs.UnknownCloseAwaited || len(got.Unjudged()) != 0 {
		t.Fatalf("before Tuesday's close is in the check found %+v, want Tuesday missed and a value now", got)
	}
	f.wantOldest(t, "2026-03-02")
	f.closeOf(t, "2026-03-03", "150")
	f.check(t)
	f.wantPeak(t, "5000", "6999")
	f.wantOldest(t, "2026-03-03")
	f.on(t, "2026-03-06")
	f.closeOf(t, "2026-03-05", "140")
	if got = f.check(t); !reflect.DeepEqual(got.Missed, f.newest(t, "2026-03-05")) {
		t.Errorf("with a session that has no close the check missed %v, want only the last day", got.Missed)
	}
	f.wantPeak(t, "6999", "6599")
}

// TestALookAfterAFillRaisesNoPeak buys 10 units at 100 PLN whose last close is 150: worth
// more at once, the fief has no new peak until a session's close is final. A buy above the last
// close is a loss at once, which suspends the fief when it is large enough.
func TestALookAfterAFillRaisesNoPeak(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.closeOf(t, "2026-02-27", "150")
	f.buy(t, "fief-1", "buy-1", 10)
	f.check(t)
	f.wantPeak(t, "5000", "5499")
	f.closeOf(t, "2026-03-02", "150")
	f.on(t, "2026-03-04")
	f.check(t)
	f.wantPeak(t, "5000", "5499")
	f.closeOf(t, "2026-03-03", "150")
	f.check(t)
	f.wantPeak(t, "5499", "5499")

	f = newValuedFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.closeOf(t, "2026-02-27", "50")
	f.buy(t, "fief-1", "buy-1", 40)
	if got := f.check(t); !got.Reached {
		t.Errorf("worth 2,999 PLN after a buy the check found %+v, want the fief suspended", got)
	}
}

// sellHalf has fief-1 buy 40 units at 100 PLN on Monday and sell 20 of them at 150 on
// Wednesday, which sweeps 998 PLN, and returns whether the sweep has no value.
func (f *valuedFixture) sellHalf(t *testing.T) bool {
	t.Helper()
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.buy(t, "fief-1", "buy-1", 40)
	f.on(t, "2026-03-04")
	id := f.place(t, "fief-1", "sell-1", execution.SideSell, 20)
	sold := f.fillOf(t, "exec-sell", 20)
	sold.Price = zloty(t, "150")
	booked, err := f.fill(t, id, sold)
	noErr(t, "selling", err)
	if booked.Booking.Swept.Amount().String() != "998" {
		t.Fatalf("the sale swept %v, want 998 PLN", booked.Booking.Swept)
	}
	return booked.Unvalued
}

// wantSweepWaits fails the test unless a check says that Wednesday's sweep has no value,
// since there is no price, and that the fief's limit is unwatched.
func (f *valuedFixture) wantSweepWaits(t *testing.T, when string) {
	t.Helper()
	noPrice := &fiefs.ValueUnknownError{Why: fiefs.UnknownNoPrice, Instrument: f.in}
	got := f.check(t)
	if got.Reached || !got.Unwatched() || !reflect.DeepEqual(got.Unknown, noPrice) || got.Unvalued == nil {
		t.Fatalf("%s the check found %+v, want an unwatched fief with no price as the reason", when, got)
	}
	if u := got.Unvalued; !u.Since.Equal(demoDate(t, "2026-03-04")) || u.Flow == 0 || !reflect.DeepEqual(u.Why, noPrice) {
		t.Errorf("%s the sweep without a value is %+v, want Wednesday's, for no price", when, u)
	}
}

// TestASweepIsValuedByItsOwnDay sells at a gain while no close is known, and values the
// sweep days later, after the price fell: as if it had been valued at once, so the fall
// since counts in full (D-272). Until then each check says that it has no value, also once
// there are closes, but only from after it.
func TestASweepIsValuedByItsOwnDay(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.closeOf(t, "2026-03-02", "150")
	f.closeOf(t, "2026-03-03", "150")
	if f.sellHalf(t) {
		t.Fatal("a sweep with closes from before it has no value")
	}
	// 6,998 PLN before the sweep and 6,000 after it, so the peak of 6,999 is scaled by that.
	f.wantPeak(t, "6000.857387825093", "6000")

	late := newValuedFixture(t)
	if !late.sellHalf(t) {
		t.Fatal("a sweep with no close is valued")
	}
	late.wantSweepWaits(t, "before any close")
	late.on(t, "2026-03-06")
	late.closeOf(t, "2026-03-04", "85")
	late.wantSweepWaits(t, "with only a close from after the sale")
	late.closeOf(t, "2026-03-02", "150")
	late.closeOf(t, "2026-03-03", "150")
	late.closeOf(t, "2026-03-05", "85")
	if got := late.check(t); !got.Reached || got.Unvalued != nil {
		t.Errorf("worth 4,700 PLN the check found %+v, want the fief suspended", got)
	}
	late.wantPeak(t, "6000.857387825093", "4700")
}

// TestASweepAboveTheLastCloseIsNoLooserLimit sells 20 of 40 units at 150 PLN when their
// last close is 100. The fief is worth 5,998 PLN until the gain is swept, and 5,000 after.
// The gain counts for the peak though no close has shown it: it left the fief and can't
// count at a later one, and a peak of 5,000 scaled by the sweep alone would be about 4,168.
func TestASweepAboveTheLastCloseIsNoLooserLimit(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.holding(t)
	f.on(t, "2026-03-03")
	id := f.place(t, "fief-1", "sell-1", execution.SideSell, 20)
	sold := f.fillOf(t, "exec-sell", 20)
	sold.Price = zloty(t, "150")
	_, err := f.fill(t, id, sold)
	noErr(t, "selling", err)
	f.wantPeak(t, "5000", "5000")
}

// TestAFiefWithNoHoldingNeedsNoClose checks that a fief with cash alone is always valued.
func TestAFiefWithNoHoldingNeedsNoClose(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.on(t, "2026-03-09")
	if got := f.check(t); got.Reached || got.Unknown != nil || len(got.Missed) != 0 {
		t.Errorf("the check found %+v, want an active fief", got)
	}
	f.wantPeak(t, "5000", "5000")
	if day := f.peak(t).Oldest; !day.IsZero() {
		t.Errorf("a fief with cash alone is valued by a close of %s, want none", day)
	}
}

// TestStoredClosesSayTheirDay checks the day of the close that an instrument is valued by,
// before and after its last session's own is in.
func TestStoredClosesSayTheirDay(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	closes, err := newStoredCloses(f.pool, f.venue)
	noErr(t, "the closes", err)
	f.on(t, "2026-03-04")
	for _, day := range []string{"2026-03-02", "2026-03-03"} {
		f.closeOf(t, day, "100")
		got, err := closes.ClosesAt(t.Context(), []ledger.Instrument{f.in}, []time.Time{f.at})
		noErr(t, "reading the closes", err)
		if c := got[0][f.in]; !c.Day.Equal(demoDate(t, day)) || c.Awaited != (day == "2026-03-02") || !c.Provisional {
			t.Errorf("with a close of %s stored the closes are %+v", day, got)
		}
	}
}

// soldAfterAHigh has fief-1 hold 40 units that close at 150 on Tuesday, worth 6,999 PLN with
// its cash, and sell all of them at 100 on day, which leaves it 4,998 PLN: more than 20% less.
func (f *valuedFixture) soldAfterAHigh(t *testing.T, day string) {
	t.Helper()
	f.holding(t)
	f.closeOf(t, "2026-03-03", "150")
	f.on(t, day)
	if got := f.check(t); got.Reached || len(got.Unjudged()) != 0 {
		t.Fatalf("before the sale the check found %+v, want an active fief", got)
	}
	_, err := f.fill(t, f.place(t, "fief-1", "sell-1", execution.SideSell, 40), f.fillOf(t, "exec-sell", 40))
	noErr(t, "selling", err)
}

// TestAHighBeforeAWholeSaleCounts sells a whole holding the day after its highest close. The
// source isn't asked for the instrument from then on, so nothing makes that close final. It
// counts once it has had no later one for more than five trading days. Stored on time, the
// next session's close makes it count at once.
func TestAHighBeforeAWholeSaleCounts(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.soldAfterAHigh(t, "2026-03-04")
	f.on(t, "2026-03-10")
	if got := f.check(t); got.Reached || !reflect.DeepEqual(got.Missed, f.newest(t, "2026-03-03")) {
		t.Errorf("five trading days on the check found %+v, want an active fief and Tuesday missed", got)
	}
	f.wantPeak(t, "5000", "4998")
	f.on(t, "2026-03-11")
	if got := f.check(t); !got.Reached || len(got.Missed) != 0 {
		t.Errorf("six trading days on the check found %+v, want the fief suspended", got)
	}
	f.wantPeak(t, "6999", "4998")

	control := newValuedFixture(t)
	control.soldAfterAHigh(t, "2026-03-04")
	control.on(t, "2026-03-05")
	control.closeOf(t, "2026-03-04", "100")
	if got := control.check(t); !got.Reached || len(got.Missed) != 0 {
		t.Errorf("with the next close stored the check found %+v, want the fief suspended", got)
	}
}

// TestADayWhoseCloseNeverComesIsTold sells the holding a day later, so that the fief held it
// at the end of a session whose close never comes: the owner has to be told of that day.
func TestADayWhoseCloseNeverComesIsTold(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.soldAfterAHigh(t, "2026-03-05")
	f.on(t, "2026-03-19")
	want := []fiefsapp.MissedDay{{Day: demoDate(t, "2026-03-04"), Why: &fiefs.ValueUnknownError{Why: fiefs.UnknownCloseMissing, Instrument: f.in}}}
	if got := f.check(t); !got.Reached || !reflect.DeepEqual(got.Unjudged(), want) {
		t.Errorf("the check found %+v, want the fief suspended and Wednesday as a day to tell of", got)
	}
}

// TestAnOutageMakesNoCloseFinal has the source of a held instrument down for six sessions
// after a close that was too low. It is corrected once the source is back, so it must not have
// been taken as final: the peak would be too low and the limit too wide. Until then the owner
// is told of the day.
func TestAnOutageMakesNoCloseFinal(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.holding(t)
	f.closeOf(t, "2026-03-03", "100")
	f.on(t, "2026-03-11")
	got := f.check(t)
	told := got.Unjudged()
	want := fiefsapp.MissedDay{Day: demoDate(t, "2026-03-03"), Why: &fiefs.ValueUnknownError{Why: fiefs.UnknownCloseUnconfirmed, Instrument: f.in}}
	if got.Reached || len(told) == 0 || !reflect.DeepEqual(told[0], want) {
		t.Errorf("during the outage the check found %+v, want an active fief and Tuesday as a day to tell of", got)
	}
	f.closeOf(t, "2026-03-03", "150")
	for _, day := range []string{"2026-03-04", "2026-03-05", "2026-03-06", "2026-03-09", "2026-03-10"} {
		f.closeOf(t, day, "110")
	}
	if got = f.check(t); !got.Reached || len(got.Unjudged()) != 0 {
		t.Errorf("with the source back the check found %+v, want the fief suspended", got)
	}
	f.wantPeak(t, "6999", "5399")
}

// interruptedMoney runs then once, right after the fief's sweeps got their values.
type interruptedMoney struct {
	executionapp.Money

	then func()
}

func (m *interruptedMoney) ValueFlows(ctx context.Context, fief fiefs.ID) error {
	err := m.Money.ValueFlows(ctx, fief)
	if then := m.then; then != nil {
		m.then = nil
		then()
	}
	return err //nolint:wrapcheck // the port's own error
}

// unvaluedMoney gives no sweep a value, as a core that dies once a fill is booked.
type unvaluedMoney struct{ executionapp.Money }

func (unvaluedMoney) ValueFlows(context.Context, fiefs.ID) error { return fiefs.ErrValueUnknown }

// TestASweepDuringACheckIsNoneWithoutAValue has a fill sweep a gain between the check's two
// steps. The sweep has all it needs, so the check gives it its value and reports none.
func TestASweepDuringACheckIsNoneWithoutAValue(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.closeOf(t, "2026-03-02", "150")
	f.closeOf(t, "2026-03-03", "150")
	intents := executionpg.New(joined(f.pool))
	money := &interruptedMoney{Money: f.fiefs}
	f.checks = executionapp.NewDrawdowns(executionapp.New(f.store, intents, f.sources, money, f.sources, f.outbox), f.worth)
	f.ledger = executionapp.New(f.store, intents, f.sources, unvaluedMoney{f.fiefs}, f.sources, f.outbox)
	swept := false
	money.then = func() { swept = f.sellHalf(t) }
	got := f.check(t)
	if !swept {
		t.Fatal("no gain was swept without a value during the check")
	}
	if got.Unvalued != nil || got.Unwatched() {
		t.Errorf("the check found %+v, want the sweep valued", got)
	}
	f.wantPeak(t, "6000.857387825093", "6000")
}
