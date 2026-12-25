package postgres_test

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation"
	"github.com/arkadiuss/openfief/internal/valuation/app"
)

// TestOnlyANewOrChangedPriceIsRevalued records prices as a market-data connector's
// syncs send them, the last day's again each time: only a price that is new, or
// whose close or currency differs from the stored one, queues a revaluation of
// the account that holds the instrument, from its own day. A volume values
// nothing, so a changed one is stored and queues none.
func TestOnlyANewOrChangedPriceIsRevalued(t *testing.T) {
	t.Parallel()
	store, pool := newStore(t)
	l := etfBuy(t)
	recorder := app.NewInputRecorder(app.NewPlanner(l, l), store, pl.NewPack())
	traded := func(p valuation.Price, units string) valuation.Price {
		q := kernel.NewQuantity(dec(t, units))
		p.Volume = &q
		return p
	}
	inZloty := etfPrice(t, "2026-03-04", "101")
	inZloty.Close = money(t, "101", "PLN")
	for _, step := range []struct {
		name    string
		prices  []valuation.Price
		changed int
		from    string
	}{
		{name: "the first day", prices: []valuation.Price{etfPrice(t, "2026-03-03", "100")}, changed: 1, from: "2026-03-03"},
		{name: "the same day again", prices: []valuation.Price{etfPrice(t, "2026-03-03", "100.00")}},
		{name: "the same day with its volume", prices: []valuation.Price{traded(etfPrice(t, "2026-03-03", "100"), "500")}, changed: 1},
		{
			name: "that day again and the next one", changed: 1, from: "2026-03-04",
			prices: []valuation.Price{traded(etfPrice(t, "2026-03-03", "100"), "500"), etfPrice(t, "2026-03-04", "101")},
		},
		{name: "a corrected close", prices: []valuation.Price{etfPrice(t, "2026-03-03", "99"), etfPrice(t, "2026-03-04", "101")}, changed: 1, from: "2026-03-03"},
		{name: "another currency", prices: []valuation.Price{inZloty}, changed: 1, from: "2026-03-04"},
		{name: "the same day twice, the second one other", prices: []valuation.Price{inZloty, etfPrice(t, "2026-03-04", "102")}, changed: 1, from: "2026-03-04"},
	} {
		changed, err := recorder.RecordPricesChanged(t.Context(), step.prices)
		if err != nil || changed != step.changed {
			t.Errorf("%s: RecordPricesChanged = %d, %v; want %d", step.name, changed, err, step.changed)
		}
		var dirty, jobs []string
		if step.from != "" {
			dirty, jobs = []string{"acc-1 " + step.from + " -"}, []string{"acc-1 available"}
		}
		t.Log(step.name)
		checkPending(t, pool, dirty, jobs)
		if _, err := pool.Exec(t.Context(), `WITH d AS (DELETE FROM valuation.dirty) DELETE FROM river.river_job`); err != nil {
			t.Fatalf("%s: emptying the queue: %v", step.name, err)
		}
	}
}
