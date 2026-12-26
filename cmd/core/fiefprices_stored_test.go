package main

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// TestStoredLatestPrice asks for the latest price of an instrument with nothing stored, with
// closes up to tomorrow, and once the last of them is long ago.
func TestStoredLatestPrice(t *testing.T) {
	t.Parallel()
	pool, err := newPool(t.Context(), emptyDatabase(t))
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	noErr(t, "migrating", migrate(t.Context(), pool))
	store, err := valuationpg.NewStore(pool)
	noErr(t, "the store", err)
	_, in := demoVenue(t)
	today := demoDate(t, "2026-10-28")
	latest := &storedLatest{prices: store, today: func() kernel.Date { return today }}
	ask := func(when, session, closing string) {
		got, askErr := latest.LatestPrice(t.Context(), in)
		noErr(t, when, askErr)
		if session == "" {
			if got != nil {
				t.Errorf("%s: %+v, want none", when, got)
			}
			return
		}
		want := &execution.LatestPrice{Instrument: in, Price: zloty(t, closing), Session: demoDate(t, session), Source: "test"}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("%s (-want +got):\n%s", when, diff)
		}
	}
	ask("nothing stored", "", "")
	at := func(day, closing string) valuation.Price {
		return valuation.Price{Instrument: in.String(), Date: demoDate(t, day), Close: zloty(t, closing), Source: "test"}
	}
	noErr(t, "storing prices", store.SavePrices(t.Context(), []valuation.Price{at("2026-10-26", "9"), at("2026-10-27", "10"), at("2026-10-29", "11")}, nil))
	ask("a close of yesterday and of tomorrow", "2026-10-27", "10")
	today = demoDate(t, "2026-11-27")
	ask("the last close long ago", "", "")
}

// TestStoredLatestSymbols asks for the symbols of a listed ISIN and of one that isn't.
func TestStoredLatestSymbols(t *testing.T) {
	t.Parallel()
	_, in := demoVenue(t)
	other, err := ledger.ParseISIN("PLTEST000028")
	noErr(t, "the other ISIN", err)
	latest := &storedLatest{lists: []ledger.Instrument{in}}
	for isin, want := range map[ledger.ISIN][]string{in.ISIN: {in.Symbol}, other: nil} {
		if got, err := latest.Symbols(t.Context(), isin); err != nil || !slices.Equal(got, want) {
			t.Errorf("the symbols of %s are %q, %v; want %q", isin, got, err, want)
		}
	}
}
