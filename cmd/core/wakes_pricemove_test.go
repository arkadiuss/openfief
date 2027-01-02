package main

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/orchestration/jobs"
	"github.com/arkadiuss/openfief/internal/valuation"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// movesUp is one of the made-up instruments of the tests of price moves, and the two below
// are the others.
func movesUp() orchestrationapp.Instrument {
	return orchestrationapp.Instrument{ISIN: "XX0000000001", Symbol: "UP"}
}

func movesDown() orchestrationapp.Instrument {
	return orchestrationapp.Instrument{ISIN: "XX0000000002", Symbol: "DOWN"}
}

func staysPut() orchestrationapp.Instrument {
	return orchestrationapp.Instrument{ISIN: "XX0000000003", Symbol: "STAYS"}
}

// close stores in the fixture's sources that the instrument closed at price PLN on the day.
func (f *wakesFixture) close(t *testing.T, in orchestrationapp.Instrument, day, price string) {
	t.Helper()
	if f.sources.closes == nil {
		f.sources.closes = map[orchestrationapp.Instrument][]orchestration.DayClose{}
	}
	f.sources.closes[in] = append(f.sources.closes[in], orchestration.DayClose{Day: demoDate(t, day), Price: zloty(t, price)})
}

func (f *wakesFixture) setMove(t *testing.T, percent string) {
	t.Helper()
	var value *kernel.Decimal
	if percent != "" {
		d, err := kernel.ParseDecimal(percent)
		noErr(t, "the percentage", err)
		value = &d
	}
	noErr(t, "setting the price move", f.wakes.SetPriceMove(t.Context(), ownerSessionID, "fief-1", value))
}

// newMovesFixture is the wakes fixture on Tuesday 3 March 2026, with three instruments on
// the fief's list that closed on Monday, and a weekly schedule that is not due before Friday.
func newMovesFixture(t *testing.T) *wakesFixture {
	t.Helper()
	f := newWakesFixture(t)
	f.setTime(t, "2026-03-03 09:00")
	f.sources.list = []orchestrationapp.Instrument{movesUp(), movesDown(), staysPut()}
	for _, in := range f.sources.list {
		f.close(t, in, "2026-03-02", "100")
	}
	noErr(t, "the schedule", f.wakes.SetSchedule(t.Context(), ownerSessionID, "fief-1", orchestration.Schedule{Cadence: orchestration.CadenceWeekly, Weekday: time.Friday}))
	f.tick(t, "2026-03-03 09:00")
	return f
}

// movedOn stores the day's closes: UP and DOWN move by ten percent from 100, STAYS by one.
func (f *wakesFixture) movedOn(t *testing.T, day string) {
	t.Helper()
	f.close(t, movesUp(), day, "110")
	f.close(t, movesDown(), day, "90")
	f.close(t, staysPut(), day, "101")
}

// TestPriceMovesWakeTheAgent has two instruments of a fief's list move on one day: one wake
// tells of both, once, and no percentage or a suspended fief wakes nobody.
func TestPriceMovesWakeTheAgent(t *testing.T) {
	t.Parallel()
	f := newMovesFixture(t)
	f.movedOn(t, "2026-03-03")
	f.tick(t, "2026-03-04 09:00")
	f.want(t)
	f.setMove(t, "5")
	f.tick(t, "2026-03-04 09:01")
	f.want(t) // the closes were there when it was set
	f.close(t, movesUp(), "2026-03-04", "130")
	f.close(t, movesDown(), "2026-03-04", "70")
	f.close(t, staysPut(), "2026-03-04", "102")
	f.tick(t, "2026-03-04 16:00")
	f.want(t) // the day isn't over: this calendar closes at 17:00
	const both = "event done move/XX0000000001/2026-03-04 move/XX0000000002/2026-03-04"
	f.tick(t, "2026-03-05 09:00")
	f.want(t, both)
	f.sources.closes[movesUp()][2].Price = zloty(t, "150") // corrected later that day
	f.tick(t, "2026-03-05 09:01")
	f.want(t, both)

	f.sources.suspended = true
	f.close(t, movesUp(), "2026-03-05", "200")
	f.setTime(t, "2026-03-06 09:00")
	noErr(t, "looking at a suspended fief", f.wakes.PriceMoves(t.Context(), "fief-1"))
	f.sources.suspended = false
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM orchestration.event"); n != 2 {
		t.Errorf("%d events after a move of a suspended fief, want 2", n)
	}
	f.setMove(t, "")
	f.tick(t, "2026-03-06 09:01")
	f.want(t, both)
}

// TestChangedPriceMovePassesOverStoredCloses changes the percentage after a close that
// moved further than the new one.
func TestChangedPriceMovePassesOverStoredCloses(t *testing.T) {
	t.Parallel()
	f := newMovesFixture(t)
	f.setMove(t, "50")
	f.movedOn(t, "2026-03-03")
	f.setTime(t, "2026-03-04 09:00")
	f.setMove(t, "5")
	f.tick(t, "2026-03-04 09:00")
	f.want(t)
}

// TestOwnerSetsThePriceMove has the owner alone set it, with an audit entry for a change.
func TestOwnerSetsThePriceMove(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	five, hundred := kernel.NewDecimal(5, 0), kernel.NewDecimal(100, 0)
	if err := f.wakes.SetPriceMove(t.Context(), "agent-1", "fief-1", &five); !errors.Is(err, fiefs.ErrOwnerNeeded) {
		t.Errorf("as nobody: %v, want ErrOwnerNeeded", err)
	}
	if err := f.wakes.SetPriceMove(t.Context(), ownerSessionID, "fief-9", &five); !errors.Is(err, fiefsapp.ErrUnknownFief) {
		t.Errorf("of an unknown fief: %v, want ErrUnknownFief", err)
	}
	if err := f.wakes.SetPriceMove(t.Context(), ownerSessionID, "fief-1", &hundred); !errors.Is(err, orchestration.ErrInvalidPriceMove) {
		t.Errorf("of 100: %v, want ErrInvalidPriceMove", err)
	}
	f.sources.auditDown = true
	if err := f.wakes.SetPriceMove(t.Context(), ownerSessionID, "fief-1", &five); !errors.Is(err, errSourceDown) {
		t.Errorf("with the audit log down: %v, want it refused", err)
	}
	f.sources.auditDown = false
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM orchestration.fief WHERE price_move IS NOT NULL"); n != 0 {
		t.Error("a refused price move is stored")
	}
	f.setMove(t, "2.5")
	f.setMove(t, "2.50")
	f.setMove(t, "")
	f.setMove(t, "")
	kinds := make([]orchestrationapp.ChangeKind, 0, len(f.sources.changes))
	for i := range f.sources.changes {
		kinds = append(kinds, f.sources.changes[i].Kind)
	}
	if diff := cmp.Diff([]orchestrationapp.ChangeKind{orchestrationapp.ChangePriceMove, orchestrationapp.ChangePriceMove}, kinds); diff != "" {
		t.Errorf("the audit entries (-want +got):\n%s", diff)
	}
}

// TestPriceMoveHasItsAuditEntry writes the entry of a change with the core's own auditor.
func TestPriceMoveHasItsAuditEntry(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	noErr(t, "recording it", f.store.InTx(t.Context(), func(ctx context.Context) error {
		return f.outbox.audit.RecordChange(ctx, &orchestrationapp.Change{Kind: orchestrationapp.ChangePriceMove, Fief: "fief-1", Session: string(ownerSessionID), At: f.at})
	}))
}

// TestPriceMoveWakesOnRiver runs the move's wake over a River client that works the jobs.
func TestPriceMoveWakesOnRiver(t *testing.T) {
	t.Parallel()
	f := newMovesFixture(t)
	f.setMove(t, "5")
	f.movedOn(t, "2026-03-03")
	f.setTime(t, "2026-03-04 09:00")
	ran := make(chan orchestrationapp.Wake, 1)
	f.runner.OnRun(func(_ context.Context, w *orchestrationapp.Wake) error { ran <- *w; return nil })
	workers := river.NewWorkers()
	noErr(t, "registering", jobs.Register(workers, f.wakes, wakeLimits(), slog.New(slog.DiscardHandler)))
	client, err := river.NewClient(riverpgxv5.New(f.pool), &river.Config{
		Schema: valuationpg.RiverSchema, Workers: workers, PeriodicJobs: jobs.Periodic(), Logger: slog.New(slog.DiscardHandler),
		Queues: map[string]river.QueueConfig{jobs.Queue: {MaxWorkers: 2}, jobs.WakeQueue: {MaxWorkers: 1}, jobs.StopQueue: {MaxWorkers: 1}},
	})
	noErr(t, "river", err)
	noErr(t, "starting", client.Start(t.Context()))
	defer func() { noErr(t, "stopping", client.Stop(context.WithoutCancel(t.Context()))) }()
	select {
	case w := <-ran:
		if w.Cause != orchestration.CauseEvent || len(w.Events) != 2 || w.Events[0].Kind != orchestration.EventPriceTrigger {
			t.Errorf("the wake's cause is %s with %d events", w.Cause, len(w.Events))
		}
	case <-time.After(30 * time.Second):
		t.Error("no wake ran")
	}
}

// staticChecks are price checks that the test sets.
type staticChecks []valuation.PriceCheck

func (s staticChecks) PriceChecksSince(context.Context, []string, kernel.Date) ([]valuation.PriceCheck, error) {
	return s, nil
}

// TestFactsOfAPriceMove reads the fief's list from its rules, which isn't what it holds, and
// an instrument's stored closes with which of them are disputed.
func TestFactsOfAPriceMove(t *testing.T) {
	t.Parallel()
	f := newMarketFixture(t)
	f.mayTrade(t, f.ins[1]) // it holds the first, and its list has the second
	list, err := (&fiefLists{fiefs: f.store}).List(t.Context(), "fief-1")
	noErr(t, "the list", err)
	in := orchestrationapp.Instrument{ISIN: f.ins[1].ISIN.String(), Symbol: f.ins[1].Symbol}
	if diff := cmp.Diff([]orchestrationapp.Instrument{in}, list); diff != "" {
		t.Errorf("the list (-want +got):\n%s", diff)
	}
	price := func(day, at string) valuation.Price {
		return valuation.Price{Instrument: f.ins[1].String(), Date: demoDate(t, day), Close: zloty(t, at), Source: "test"}
	}
	noErr(t, "storing prices", f.prices.SavePrices(t.Context(), []valuation.Price{price("2026-01-05", "90"), price("2026-03-03", "100"), price("2026-03-04", "110")}, nil))
	closes := &movedCloses{closes: &storedCloses{prices: f.prices, checks: staticChecks{
		{Price: price("2026-03-03", "100"), Status: valuation.PriceFlagged},
		{Price: price("2026-03-04", "110"), Status: valuation.PriceFlagged, Acknowledged: true},
	}}}
	got, err := closes.Closes(t.Context(), in, demoDate(t, "2026-03-04"))
	noErr(t, "the closes", err)
	want := []orchestration.DayClose{
		{Day: demoDate(t, "2026-01-05"), Price: zloty(t, "90")},
		{Day: demoDate(t, "2026-03-03"), Price: zloty(t, "100"), Disputed: true},
		{Day: demoDate(t, "2026-03-04"), Price: zloty(t, "110")},
	}
	if diff := cmp.Diff(want, got, cmp.Comparer(func(a, b kernel.Money) bool { return a.Currency() == b.Currency() && a.Amount().Equal(b.Amount()) }),
		cmp.Comparer(func(a, b kernel.Date) bool { return a == b })); diff != "" {
		t.Errorf("the closes (-want +got):\n%s", diff)
	}
}
