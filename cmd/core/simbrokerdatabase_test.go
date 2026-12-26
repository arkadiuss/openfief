package main

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/app/simbroker"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	simbrokerpg "github.com/arkadiuss/openfief/internal/execution/simbroker/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// What the simulated broker leaves to its database: the time, one for all replicas, the
// demo's marker, and the locks.

// The SQLSTATE codes the tests look for.
const (
	lockNotAvailable = "55P03"
	checkViolation   = "23514"
)

// failsWith says whether err is PostgreSQL's error of the code.
func failsWith(err error, code string) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == code
}

// TestSimulatedBrokerTakesTheDatabasesTime opens an account and trades on it: every time
// it keeps is the database's.
func TestSimulatedBrokerTakesTheDatabasesTime(t *testing.T) {
	t.Parallel()
	pool, ctx := demoPool(t), t.Context()
	now := func() time.Time {
		var at time.Time
		noErr(t, "the database's time", pool.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&at))
		return at
	}
	ins, err := brokertest.Instruments(1)
	noErr(t, "instruments", err)
	before := now()
	b := simbroker.New(simbrokerpg.New(pool, 1), everyDay{}, time.UTC)
	noErr(t, "opening", b.Open(ctx, "practice", zloty(t, "10000"), zloty(t, "1")))
	_, err = b.Place(ctx, &executionapp.PlaceOrder{
		Ref: "ref", Account: "practice", Instrument: ins[0], Side: execution.SideBuy, Quantity: quantity(1), Limit: zloty(t, "100"),
	})
	noErr(t, "placing", err)
	var opened, clock, placed time.Time
	noErr(t, "reading the times", pool.QueryRow(ctx, `SELECT opened_at, clock_at, placed_at FROM simbroker.account JOIN simbroker.broker_order USING (account_id)`).
		Scan(&opened, &clock, &placed))
	after := now()
	if opened.Before(before) || !placed.After(opened) || !clock.Equal(placed) || placed.After(after) {
		t.Errorf("opened at %s, placed at %s, clock at %s; want them between %s and %s", opened, placed, clock, before, after)
	}
}

// everyDay is a market of 99 PLN on every day.
type everyDay struct{}

func (everyDay) Closes(_ context.Context, _ ledger.Instrument, first, last kernel.Date) ([]simbroker.Close, error) {
	pln, err := kernel.ParseCurrency("PLN")
	if err != nil {
		return nil, err //nolint:wrapcheck // PLN is a currency
	}
	var out []simbroker.Close
	for d := first; !d.After(last); d = d.AddDays(1) {
		out = append(out, simbroker.Close{Day: d, Price: kernel.NewMoney(kernel.NewDecimal(99, 0), pln)})
	}
	return out, nil
}

// TestSimulatedBrokerNeedsItsPricesSeed loads the demo with another seed under a broker
// that runs: it does nothing until the demo has its own again.
func TestSimulatedBrokerNeedsItsPricesSeed(t *testing.T) {
	t.Parallel()
	pool, ctx := demoPool(t), t.Context()
	b := simbroker.New(simbrokerpg.New(pool, 1), everyDay{}, time.UTC)
	noErr(t, "opening", b.Open(ctx, "practice", zloty(t, "10000"), zloty(t, "1")))
	markDemo(t, pool, "2", "2026-03-02")
	for name, err := range everyCall(ctx, b, &executionapp.PlaceOrder{Ref: "ref", Account: "practice"}) {
		if !errors.Is(err, simbrokerpg.ErrOtherSeed) || errors.Is(err, executionapp.ErrBrokerRejected) {
			t.Errorf("%s: err = %v, want ErrOtherSeed and no rejection", name, err)
		}
	}
	markDemo(t, pool, "1", "2026-03-02")
	_, err := b.Cash(ctx, "practice")
	noErr(t, "with its own seed again", err)
}

// TestTheMarkerStaysWhileTheSimulatedBrokerWrites tries to remove the demo's marker
// while an account changes.
func TestTheMarkerStaysWhileTheSimulatedBrokerWrites(t *testing.T) {
	t.Parallel()
	pool, ctx := demoPool(t), t.Context()
	store := simbrokerpg.New(pool, 1)
	noErr(t, "opening", simbroker.New(store, everyDay{}, time.UTC).Open(ctx, "practice", zloty(t, "10000"), zloty(t, "1")))
	noErr(t, "changing", store.Change(ctx, "practice", func(*simbroker.State) error {
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, "SET LOCAL lock_timeout = '50ms'"); err != nil {
				return err //nolint:wrapcheck // the test looks at the error itself
			}
			_, err := tx.Exec(ctx, "DELETE FROM demo.marker")
			return err //nolint:wrapcheck // the test looks at the error itself
		})
		if !failsWith(err, lockNotAvailable) {
			t.Errorf("removing the marker meanwhile: %v, want it to wait", err)
		}
		return nil
	}))
}

// TestSimulatedBrokerNeverKeepsADebt has the store asked to keep an account with less
// than no cash.
func TestSimulatedBrokerNeverKeepsADebt(t *testing.T) {
	t.Parallel()
	pool, ctx := demoPool(t), t.Context()
	store := simbrokerpg.New(pool, 1)
	noErr(t, "opening", simbroker.New(store, everyDay{}, time.UTC).Open(ctx, "practice", zloty(t, "10000"), zloty(t, "1")))
	if err := store.Change(ctx, "practice", func(s *simbroker.State) error {
		s.Cash = zloty(t, "-0.01")
		return nil
	}); !failsWith(err, checkViolation) {
		t.Errorf("keeping a debt: %v, want the database to refuse it", err)
	}
}

// TestReplicasMigrateTheSimulatedBrokerOnce has replicas start at once: each waits for
// the one that migrates, and none fails.
func TestReplicasMigrateTheSimulatedBrokerOnce(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, emptyDatabase(t))
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	markDemo(t, pool, "1", "2026-03-02")
	first, err := pool.Begin(ctx)
	noErr(t, "the first replica", err)
	t.Cleanup(func() {
		if endErr := first.Rollback(context.WithoutCancel(ctx)); endErr != nil && !errors.Is(endErr, pgx.ErrTxClosed) {
			t.Errorf("the first replica's end: %v", endErr)
		}
	})
	_, err = first.Exec(ctx, "SELECT pg_advisory_xact_lock(x'73696d62726f6b65'::bigint)")
	noErr(t, "the first replica's lock", err)
	const replicas = 2
	var all sync.WaitGroup
	errs := make([]error, replicas)
	for i := range replicas {
		all.Go(func() { errs[i] = simbrokerpg.Migrate(ctx, pool) })
	}
	(&ledgerFixture{pool: pool}).until(t, `SELECT count(*) = 2 FROM pg_locks JOIN pg_database d ON d.oid = database
		WHERE locktype = 'advisory' AND NOT granted AND datname = current_database()`)
	noErr(t, "the first replica's end", first.Rollback(ctx))
	all.Wait()
	noErr(t, "migrating at once", errors.Join(errs...))
}
