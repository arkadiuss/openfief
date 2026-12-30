package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/riverqueue/river"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/app/simbroker"
	simbrokerpg "github.com/arkadiuss/openfief/internal/execution/simbroker/postgres"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// TestTheYearsFillsReachTheLedger plays a year of buys and sales at the simulated broker and
// imports it twice: the ledger has then what the broker says the account has, to the grosz,
// and the second import changes nothing.
func TestTheYearsFillsReachTheLedger(t *testing.T) {
	t.Parallel()
	f := newCashFixture(t)
	f.opens(t, gatewayAccount, "40000", 0)
	markDemo(t, f.pool, "1", "2026-03-02")
	noErr(t, "migrating", simbrokerpg.Migrate(t.Context(), f.pool))
	all, err := demo.Instruments()
	noErr(t, "the demo's instruments", err)
	energy, source := &all[4], demoCloses{seed: demoSeed}
	clock := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	end := clock.AddDate(1, 0, 0)
	b := simbroker.NewPlayed(simbrokerpg.New(f.pool, 1), source, func() time.Time { return clock })
	noErr(t, "opening", b.Open(t.Context(), gatewayAccount, zloty(t, "40000"), zloty(t, "5")))
	for ; clock.Before(end); clock = clock.AddDate(0, 0, 7) {
		placeOn(t, b, gatewayAccount, source, energy.Instrument, clock)
	}
	imports := newSimulatedImport(b, gatewayAccount, f.books, time.UTC, func() time.Time { return clock })
	first, err := imports.run(t.Context())
	noErr(t, "importing", err)
	if first.Imported.New < 20 || len(first.Problems) != 0 {
		t.Fatalf("the import has %d new trades and %d problems, want many and none", first.Imported.New, len(first.Problems))
	}
	again, err := imports.run(t.Context())
	noErr(t, "importing again", err)
	if again.Imported.New != 0 || again.Imported.NewVersions != 0 || again.Imported.Unchanged != first.Imported.New {
		t.Errorf("the second import has %+v, want everything unchanged", again.Imported)
	}
	txs, err := f.books.CurrentTransactions(t.Context(), gatewayAccount)
	noErr(t, "the ledger", err)
	var has execution.Amounts
	for i := range txs {
		has.Add(execution.PostedTo(&txs[i]))
	}
	cash, err := b.Cash(t.Context(), gatewayAccount)
	noErr(t, "the broker's cash", err)
	held, err := b.Holdings(t.Context(), gatewayAccount)
	noErr(t, "the broker's holdings", err)
	pln := zloty(t, "1").Currency()
	if !has.Cash[pln].Equal(cash[pln].Amount()) || !has.Units[energy.Instrument].Equal(held[energy.Instrument]) {
		t.Errorf("the ledger has %s PLN and %s units, the broker %s and %s", has.Cash[pln], has.Units[energy.Instrument], cash[pln].Amount(), held[energy.Instrument])
	}
}

// askedEvents counts how often the broker is asked for its events.
type askedEvents struct {
	simulatedEvents

	asked int
}

// Events counts the question and passes it on.
func (e *askedEvents) Events(ctx context.Context, account ledger.AccountID, after string) ([]executionapp.BrokerEvent, string, error) {
	e.asked++
	return e.simulatedEvents.Events(ctx, account, after) //nolint:wrapcheck // it only counts
}

// TestNoFillsWithoutTheDemo runs the job on a database without the demo's marker and while the
// demo's past is played: it asks the broker nothing until the past is complete. A core that
// doesn't trade has no such job.
func TestNoFillsWithoutTheDemo(t *testing.T) {
	t.Parallel()
	b := buildTradingOn(t)
	broker := &askedEvents{simulatedEvents: b.broker}
	w := &simulatedImportWorker{
		imports: newSimulatedImport(broker, demo.AgentsAccount, b.books, time.UTC, time.Now), log: quiet(),
		complete: func(ctx context.Context) (bool, error) { return historyComplete(ctx, b.pool) },
	}
	works := func(want int, when string) {
		t.Helper()
		noErr(t, when, w.Work(t.Context(), &river.Job[importSimulatedFills]{}))
		if broker.asked != want {
			t.Errorf("%s: the broker was asked %d times, want %d", when, broker.asked, want)
		}
	}
	works(0, "without the marker")
	b.loads(t)
	works(1, "with it")
	for _, sql := range []string{"ALTER TABLE demo.marker ADD COLUMN history_complete boolean", "UPDATE demo.marker SET history_complete = false"} {
		_, err := b.pool.Exec(t.Context(), sql)
		noErr(t, sql, err)
	}
	works(1, "while the past is played")
	_, err := b.pool.Exec(t.Context(), "UPDATE demo.marker SET history_complete = true")
	noErr(t, "completing it", err)
	works(2, "once it is complete")
	for mode, want := range map[tradingMode]int{tradingOff: 0, tradingSimulated: 1} {
		vstore, err := joinedStore(b.pool)
		noErr(t, "the valuation store", err)
		cfg := &serveConfig{Trading: tradingConfig{Mode: mode, Pools: &tradingPools{}}}
		cfg.EndOfDay.Location = time.UTC
		if jobs, err := simulatedImportJobs(b.pool, vstore, cfg, time.Now, quiet()); err != nil || len(jobs) != want {
			t.Errorf("a core with trading %s has %d such jobs, %v; want %d", mode, len(jobs), err, want)
		}
	}
}

// importsFill has an import bring the fill as a trade under the ID, with the fee.
func (f *cashFixture) importsFill(t *testing.T, id string, fill *execution.Fill, fee string) {
	t.Helper()
	bought, err := ledger.NewBuy(f.header(t, gatewayAccount, id, 0), f.in, fill.Quantity, fill.Cost(), zloty(t, fee))
	f.adds(t, bought, err)
}

// refuses checks that neither the account's cash nor its comparison with the broker is told.
func (f *cashFixture) refuses(t *testing.T, want error) {
	t.Helper()
	if _, err := f.cash.AccountCash(t.Context(), gatewayAccount, zloty(t, "1").Currency()); !errors.Is(err, want) {
		t.Errorf("the account's cash: %v, want %v", err, want)
	}
	if c, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount); err == nil || c.Failed != executionapp.FailedLedger {
		t.Errorf("comparing it: failed %q with %v, want the ledger's side to fail", c.Failed, err)
	}
}

// agrees checks that the account's cash is so much and that its comparison finds nothing.
func (f *cashFixture) agrees(t *testing.T, cash string) {
	t.Helper()
	if got, err := f.cash.AccountCash(t.Context(), gatewayAccount, zloty(t, "1").Currency()); err != nil || !got.Equal(zloty(t, cash)) {
		t.Errorf("the account's cash is %v, %v, want %s", got, err, cash)
	}
	if c, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount); err != nil || len(c.Findings) != 0 {
		t.Errorf("the comparison finds %v, %v; want nothing", c.Findings, err)
	}
}

// TestAnImportedFillCountsOnce books a fill of 10 units at 100 PLN with a fee of 1 PLN through
// the gateway and has an import bring it too, in each way it may.
func TestAnImportedFillCountsOnce(t *testing.T) {
	t.Parallel()
	// filled has the broker fill the order, which the gateway hasn't heard of yet.
	filled := func(t *testing.T) (*cashFixture, *execution.Fill) {
		t.Helper()
		f := newCashFixture(t)
		f.opens(t, gatewayAccount, "100000", 0)
		f.trading(t, "fief-1")
		f.routed(t, "fief-1", "buy", execution.SideBuy, 10)
		f.run(t)
		fill, err := f.conn.Fill(f.onlyOrder(t, ref("fief-1", "buy")), quantity(10))
		noErr(t, "filling at the broker", err)
		return f, &fill
	}
	t.Run("after it is booked", func(t *testing.T) {
		t.Parallel()
		f, fill := filled(t)
		f.run(t)
		f.agrees(t, "98999")
		f.importsFill(t, string(fill.ID), fill, "1")
		f.agrees(t, "98999")
	})
	t.Run("before it is booked", func(t *testing.T) {
		t.Parallel()
		f, fill := filled(t)
		f.importsFill(t, string(fill.ID), fill, "1")
		f.refuses(t, execution.ErrTradeNotBooked)
		f.run(t)
		f.want(t, "buy", "routed committed 10")
		f.agrees(t, "98999")
	})
	t.Run("with its fee apart", func(t *testing.T) {
		t.Parallel()
		f, fill := filled(t)
		f.run(t)
		f.importsFill(t, string(fill.ID), fill, "0")
		fee, err := ledger.NewFee(f.header(t, gatewayAccount, "fee", 0), zloty(t, "1"))
		f.adds(t, fee, err)
		f.agrees(t, "98999")
	})
	t.Run("under another ID", func(t *testing.T) {
		t.Parallel()
		f, fill := filled(t)
		f.run(t)
		f.importsFill(t, "trade-7", fill, "1")
		f.refuses(t, execution.ErrTradeNotBooked)
	})
	t.Run("as a part of a larger trade", func(t *testing.T) {
		t.Parallel()
		f, fill := filled(t)
		f.run(t)
		larger := *fill
		larger.Quantity = quantity(12)
		f.importsFill(t, string(fill.ID), &larger, "1")
		f.refuses(t, execution.ErrTradeDiffers)
	})
	t.Run("a direct trade", func(t *testing.T) {
		t.Parallel()
		f, _ := filled(t)
		f.run(t)
		order, err := f.conn.Direct(f.in, execution.SideBuy, quantity(3), zloty(t, "100"))
		noErr(t, "an order at the broker itself", err)
		fill, err := f.conn.Fill(order, quantity(3))
		noErr(t, "filling it", err)
		f.run(t)
		f.agrees(t, "98698")
		f.importsFill(t, string(fill.ID), &fill, "1")
		f.agrees(t, "98698")
	})
}
