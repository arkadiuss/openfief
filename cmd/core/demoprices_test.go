package main

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation"
)

// errDemoStoreDown stands for a database that fails.
var errDemoStoreDown = errors.New("the database is down")

// recordedPrices is a demoPriceRecorder that counts the prices of each day.
type recordedPrices struct {
	days map[string]int
	err  error
}

func (r *recordedPrices) RecordPricesChanged(_ context.Context, prices []valuation.Price) (int, error) {
	if r.err != nil {
		return 0, r.err
	}
	r.days = map[string]int{}
	for i := range prices {
		r.days[prices[i].Date.String()]++
	}
	return len(prices), nil
}

// demoDate parses a date.
func demoDate(t *testing.T, s string) kernel.Date {
	t.Helper()
	d, err := kernel.ParseDate(s)
	if err != nil {
		t.Fatalf("ParseDate(%q): %v", s, err)
	}
	return d
}

func TestDemoPricesWorker(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, today       string
		unmarked          bool
		markerErr, recErr error
		want              map[string]int
		wantErr           error
	}{
		{name: "the day of the load adds nothing", today: "2026-10-28"},
		{name: "the next trading day adds its prices", today: "2026-10-29", want: map[string]int{"2026-10-29": 6}},
		{name: "a weekend adds none, and the days missed before it", today: "2026-11-01", want: map[string]int{"2026-10-29": 6, "2026-10-30": 6}},
		{name: "a clock behind the load adds nothing", today: "2026-10-20"},
		{name: "a database without the marker gets none", today: "2026-10-29", unmarked: true},
		{name: "an unreadable marker fails the run", today: "2026-10-29", markerErr: errDemoStoreDown, wantErr: errDemoStoreDown},
		{name: "a failed store fails the run", today: "2026-10-29", recErr: errDemoStoreDown, wantErr: errDemoStoreDown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := &recordedPrices{err: tt.recErr}
			w := &demoPricesWorker{
				loaded: func(context.Context) (demoLoad, bool, error) {
					return demoLoad{seed: demoSeed, day: demoDate(t, "2026-10-28")}, !tt.unmarked, tt.markerErr
				},
				recorder: rec, today: func() kernel.Date { return demoDate(t, tt.today) }, log: quiet(),
			}
			if err := w.Work(t.Context(), &river.Job[addDemoPrices]{}); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Work: err = %v, want %v", err, tt.wantErr)
			}
			if diff := cmp.Diff(tt.want, rec.days); diff != "" {
				t.Errorf("prices recorded by day (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDemoPricesJobsAreADemosAlone(t *testing.T) {
	t.Parallel()
	cfg := defaultServe(t)
	if jobs := demoPricesJobs(nil, nil, &cfg, coreNow, quiet()); len(jobs) != 0 {
		t.Errorf("a core without --demo-sessions has %d jobs of demo prices, want none", len(jobs))
	}
}

// markDemo writes what cmd/demo-seed does of a demo of demoSeed loaded for day.
func markDemo(t *testing.T, pool *pgxpool.Pool, seed, day string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `CREATE SCHEMA IF NOT EXISTS demo;
		CREATE TABLE IF NOT EXISTS demo.marker (demo boolean PRIMARY KEY CHECK (demo), seed text NOT NULL, loaded_on date NOT NULL)`); err != nil {
		t.Fatalf("creating the demo marker: %v", err)
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO demo.marker VALUES (true, $1, $2)
		ON CONFLICT (demo) DO UPDATE SET seed = EXCLUDED.seed, loaded_on = EXCLUDED.loaded_on`, seed, day); err != nil {
		t.Fatalf("writing the demo marker: %v", err)
	}
}

func TestLoadedDemo(t *testing.T) {
	t.Parallel()
	pool, err := pgxpool.New(t.Context(), emptyDatabase(t))
	if err != nil {
		t.Fatalf("connecting: %v", err)
	}
	t.Cleanup(pool.Close)
	checkLoadedDemo(t, pool, "without the marker's table", nil, false)
	markDemo(t, pool, "7", "2026-10-28")
	checkLoadedDemo(t, pool, "marked", &demoLoad{seed: 7, day: demoDate(t, "2026-10-28")}, false)
	markDemo(t, pool, "seven", "2026-10-28")
	checkLoadedDemo(t, pool, "whose marker's seed is no number", nil, true)
	if _, err := pool.Exec(t.Context(), "DELETE FROM demo.marker"); err != nil {
		t.Fatalf("emptying the marker: %v", err)
	}
	checkLoadedDemo(t, pool, "whose marker's table is empty", nil, false)
}

// checkLoadedDemo checks what loadedDemo says of the database: want, nil for no
// demo, or an error.
func checkLoadedDemo(t *testing.T, pool *pgxpool.Pool, name string, want *demoLoad, wantErr bool) {
	t.Helper()
	got, ok, err := loadedDemo(pool)(t.Context())
	if (err != nil) != wantErr || ok != (want != nil) || (ok && got != *want) {
		t.Errorf("a database %s: %+v, marked %v, err %v; want %+v, an error %v", name, got, ok, err, want, wantErr)
	}
}

// TestCoreAddsTheDemosDailyPrices starts a demo's core on a database whose demo
// was loaded two trading days ago, and waits for the prices of the days since,
// which are those a dataset made today has.
func TestCoreAddsTheDemosDailyPrices(t *testing.T) {
	t.Parallel()
	dsn := emptyDatabase(t)
	before, err := pgxpool.New(t.Context(), dsn)
	if err != nil {
		t.Fatalf("connecting: %v", err)
	}
	t.Cleanup(before.Close)
	markDemo(t, before, strconv.Itoa(demoSeed), "2026-10-26")
	_, _, pool := startCoreWith(t, dsn, func(cfg *serveConfig) { cfg.Auth.DemoSessions = true })

	want := map[string]string{}
	ds, err := demo.Generate(demoSeed, demoDate(t, "2026-10-28"))
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	for i := range ds.Prices {
		if p := &ds.Prices[i]; p.Date.After(demoDate(t, "2026-10-26")) {
			want[p.Instrument+" "+p.Date.String()] = p.Close.String()
		}
	}
	if len(want) != 12 {
		t.Fatalf("the dataset has %d prices of the last two days, want 12", len(want))
	}
	got := map[string]string{}
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for deadline := time.Now().Add(time.Minute); len(got) < len(want) && time.Now().Before(deadline); <-tick.C {
		got = storedPrices(t, pool)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("prices the core stored (-want +got):\n%s", diff)
	}
}

// storedPrices returns the closes the database holds, by instrument and day.
func storedPrices(t *testing.T, pool *pgxpool.Pool) map[string]string {
	t.Helper()
	rows, err := pool.Query(t.Context(), "SELECT instrument || ' ' || date, trim_scale(close) || ' ' || currency FROM valuation.prices")
	if err != nil {
		t.Fatalf("reading the prices: %v", err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			t.Fatalf("reading a price: %v", err)
		}
		out[k] = v
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("reading the prices: %v", err)
	}
	return out
}
