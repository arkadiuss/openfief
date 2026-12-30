package app_test

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation"
	"github.com/arkadiuss/openfief/internal/valuation/app"
)

// loadingWorld is the ports of app.LoadingGaps, and what Check enqueued. The
// source of CPI is bonds.
type loadingWorld struct {
	fakeAttention

	statuses []app.ValuationStatus
	did      []string
}

func (w *loadingWorld) SourceOf(_ context.Context, series valuation.Series) (valuation.SeriesSource, bool, error) {
	return valuation.SeriesSource{Series: series, Source: "bonds"}, series == valuation.IndexSeries(valuation.CPI), nil
}

func (w *loadingWorld) Statuses(context.Context) ([]app.ValuationStatus, error) {
	return w.statuses, nil
}

func (w *loadingWorld) Enqueue(_ context.Context, revals []valuation.Revaluation) error {
	for _, r := range revals {
		w.did = append(w.did, "revalue "+string(r.Account)+" from "+r.From.String())
	}
	return nil
}

// TestLoadingGaps checks which items have their account revalued: those that
// say data is still loading while its source isn't catching up, unless a
// revaluation of the account is pending or running.
func TestLoadingGaps(t *testing.T) {
	t.Parallel()
	loading := app.StandingItem{Subject: "acc-1/index_readings/cpi", Loading: true}
	const revalued = "revalue acc-1 from 2026-03-12"
	tests := []struct {
		name     string
		item     app.StandingItem
		catching bool
		statuses []app.ValuationStatus
		want     []string
	}{
		{name: "its source still catches up", item: loading, catching: true, statuses: []app.ValuationStatus{{Account: acc1}}},
		{name: "its source no longer does", item: loading, statuses: []app.ValuationStatus{{Account: acc1}}, want: []string{revalued}},
		{name: "a revaluation is pending", item: loading, statuses: []app.ValuationStatus{{Account: acc1, Pending: true}}},
		{name: "a revaluation runs", item: loading, statuses: []app.ValuationStatus{{Account: acc1, Running: true}}},
		{name: "another account's is pending", item: loading, statuses: []app.ValuationStatus{{Account: "acc-2", Pending: true}}, want: []string{revalued}},
		{name: "a series without a source", item: app.StandingItem{Subject: "acc-1/fx_rates/USD", Loading: true}, want: []string{revalued}},
		{name: "an item that already says the data stopped", item: app.StandingItem{Subject: loading.Subject}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := &loadingWorld{fakeAttention: fakeAttention{standing: []app.StandingItem{tt.item}}, statuses: tt.statuses}
			g := app.NewLoadingGaps(w, w, catchingUp{"bonds": tt.catching}, func() kernel.Date { return date(t, "2026-03-12") })
			if err := g.Check(t.Context()); err != nil {
				t.Fatalf("Check: %v", err)
			}
			if diff := cmp.Diff(tt.want, w.did); diff != "" {
				t.Errorf("enqueued (-want +got):\n%s", diff)
			}
		})
	}
}
