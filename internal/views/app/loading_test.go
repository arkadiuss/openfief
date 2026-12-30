package app_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/valuation"
	valuationapp "github.com/arkadiuss/openfief/internal/valuation/app"
	"github.com/arkadiuss/openfief/internal/views/app"
)

// catchingUp is app.CatchUps over a fixed set of sources.
type catchingUp map[string]bool

func (c catchingUp) CatchingUp(_ context.Context, source string) (bool, error) {
	return c[source], nil
}

// TestValuationStatusLoading checks that a missing reading counts as loading
// only while its own source is catching up, for one account and for all, and
// never for an input whose source isn't known.
func TestValuationStatusLoading(t *testing.T) {
	t.Parallel()
	cpi := valuationapp.MissingInput{
		Reason:  valuation.MissingIndexReading,
		Reading: valuation.ReadingMonth{Kind: valuation.CPI, Year: 2023, Month: time.July}, Source: "bonds-main",
	}
	price := valuationapp.MissingInput{Reason: valuation.MissingPrice}
	loading := cpi
	loading.Loading = true
	tests := []struct {
		name string
		opts []app.Option
		want []valuationapp.MissingInput
	}{
		{name: "nothing tells which sources catch up", want: []valuationapp.MissingInput{cpi, price}},
		{name: "its source catches up", opts: []app.Option{app.WithCatchUps(catchingUp{"bonds-main": true, "": true})}, want: []valuationapp.MissingInput{loading, price}},
		{name: "another source catches up", opts: []app.Option{app.WithCatchUps(catchingUp{"eodhd": true})}, want: []valuationapp.MissingInput{cpi, price}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			f.statuses["acc-1"] = valuationapp.ValuationStatus{ValuedThrough: f.on, Missing: []valuationapp.MissingInput{cpi, price}}
			v := f.views(t, tt.opts...)
			one, err := v.ValuationStatus(reader(t), "acc-1")
			if err != nil {
				t.Fatalf("ValuationStatus: %v", err)
			}
			all, err := v.ValuationStatuses(reader(t))
			if err != nil {
				t.Fatalf("ValuationStatuses: %v", err)
			}
			if diff := cmp.Diff([][]valuationapp.MissingInput{tt.want, tt.want}, [][]valuationapp.MissingInput{one.Missing, all[0].Missing}); diff != "" {
				t.Errorf("missing inputs of the account and of all (-want +got):\n%s", diff)
			}
		})
	}
}
