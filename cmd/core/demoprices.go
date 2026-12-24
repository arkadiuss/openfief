package main

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

const (
	// demoPricesQueue is the River queue of the demo's daily prices.
	demoPricesQueue = "demo-prices"
	// demoPricesMinute is how long after midnight a day's prices are added, in
	// minutes: past the day's change, so the core's today is the new day.
	demoPricesMinute = 5
	// demoPricesTimeout bounds one run.
	demoPricesTimeout = time.Minute
)

// addDemoPrices is the River job that adds the demo's synthetic price of each
// trading day since the demo was loaded, so the demo keeps a market without
// being loaded anew. A day's price depends on the demo's seed and the day alone
// (demo.Prices), so a run changes no price the demo has.
type addDemoPrices struct{}

// Kind names the job kind.
func (addDemoPrices) Kind() string { return "demo.add_prices" }

// InsertOpts puts the job on its queue. A run that fails is retried with River's
// backoff, as when it meets the loader replacing the demo's tables.
func (addDemoPrices) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: demoPricesQueue}
}

// demoPriceRecorder is what stores the prices and has the accounts valued again:
// *valuationapp.InputRecorder.
type demoPriceRecorder interface {
	RecordPricesChanged(ctx context.Context, prices []valuation.Price) (int, error)
}

// demoLoad is what the demo marker says: the seed of the demo the database
// holds and the day it was loaded for.
type demoLoad struct {
	seed uint64
	day  kernel.Date
}

// demoPricesWorker works addDemoPrices jobs.
type demoPricesWorker struct {
	river.WorkerDefaults[addDemoPrices]

	// loaded reads the demo marker (D-68), and says no when the database has
	// none.
	loaded   func(ctx context.Context) (demoLoad, bool, error)
	recorder demoPriceRecorder
	today    func() kernel.Date
	log      *slog.Logger
}

// Timeout bounds a run.
func (*demoPricesWorker) Timeout(*river.Job[addDemoPrices]) time.Duration { return demoPricesTimeout }

// Work adds the prices of every trading day after the demo's own last one, up to
// today: those a stopped core missed too. On a database without the demo marker
// it does nothing.
func (w *demoPricesWorker) Work(ctx context.Context, _ *river.Job[addDemoPrices]) error {
	load, ok, err := w.loaded(ctx)
	if err != nil {
		return err
	}
	if !ok {
		w.log.LogAttrs(ctx, slog.LevelInfo, "no demo prices added: the database doesn't carry the demo marker")
		return nil
	}
	prices, err := demo.Prices(load.seed, load.day.AddDays(1), w.today())
	if err != nil {
		return fmt.Errorf("the demo's prices: %w", err)
	}
	if len(prices) == 0 {
		return nil
	}
	added, err := w.recorder.RecordPricesChanged(ctx, prices)
	if err != nil {
		return fmt.Errorf("the demo's prices: %w", err)
	}
	w.log.LogAttrs(ctx, slog.LevelInfo, "added the demo's daily prices", slog.Int("prices", added))
	return nil
}

// loadedDemo returns how to read the demo marker that cmd/demo-seed writes.
func loadedDemo(pool *pgxpool.Pool) func(ctx context.Context) (demoLoad, bool, error) {
	return func(ctx context.Context) (demoLoad, bool, error) {
		var exists bool
		if err := pool.QueryRow(ctx, "SELECT to_regclass('demo.marker') IS NOT NULL").Scan(&exists); err != nil {
			return demoLoad{}, false, fmt.Errorf("looking for the demo marker: %w", err)
		}
		if !exists {
			return demoLoad{}, false, nil
		}
		var seed, day string
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*), coalesce(max(seed), ''), coalesce(max(loaded_on)::text, '')
			FROM demo.marker WHERE demo`).Scan(&n, &seed, &day); err != nil {
			return demoLoad{}, false, fmt.Errorf("reading the demo marker: %w", err)
		}
		if n == 0 {
			return demoLoad{}, false, nil
		}
		return parseDemoLoad(seed, day)
	}
}

// parseDemoLoad reads the seed and the day a demo marker names.
func parseDemoLoad(seed, day string) (demoLoad, bool, error) {
	s, err := strconv.ParseUint(seed, 10, 64)
	if err != nil {
		return demoLoad{}, false, fmt.Errorf("the demo marker's seed: %w", err)
	}
	d, err := kernel.ParseDate(day)
	if err != nil {
		return demoLoad{}, false, fmt.Errorf("the demo marker's day: %w", err)
	}
	return demoLoad{seed: s, day: d}, true, nil
}

// demoPricesJobs are the jobs a demo's core runs on its River client besides an
// owner's: the one that adds the demo's prices, at the start and just after each
// midnight in the core's time zone. A core started without --demo-sessions has
// none (D-68).
func demoPricesJobs(pool *pgxpool.Pool, vstore *valuationpg.Store, cfg *serveConfig, now func() time.Time, log *slog.Logger) []valuationpg.Job {
	if !cfg.Auth.DemoSessions {
		return nil
	}
	_, recorder := ingestDeps(pool, vstore)
	loc := cfg.EndOfDay.Location
	return []valuationpg.Job{{
		Queue: demoPricesQueue, MaxWorkers: 1,
		Register: func(w *river.Workers) error {
			return river.AddWorkerSafely(w, &demoPricesWorker{loaded: loadedDemo(pool), recorder: recorder, today: valuationpg.TodayIn(loc, now), log: log})
		},
		Periodic: []*river.PeriodicJob{river.NewPeriodicJob(valuationpg.DailyAt{Minute: demoPricesMinute, Location: loc}, func() (river.JobArgs, *river.InsertOpts) {
			return addDemoPrices{}, nil
		}, &river.PeriodicJobOpts{ID: addDemoPrices{}.Kind(), RunOnStart: true})},
	}}
}
