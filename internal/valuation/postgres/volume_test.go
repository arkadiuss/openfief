package postgres_test

import (
	"context"
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation"
	"github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// volumePrice returns a price of the vendor's with volume, "" for none.
func volumePrice(t *testing.T, instrument, day, volume string) valuation.Price {
	t.Helper()
	p := valuation.Price{Instrument: instrument, Date: date(t, day), Close: money(t, "101.37", "USD"), Source: "vendor"}
	if volume != "" {
		units := kernel.NewQuantity(dec(t, volume))
		p.Volume = &units
	}
	return p
}

// TestVolumeIsStoredBesideTheClose checks that a day's volume is stored and read with its
// close, that no volume and a volume of zero stay two things, that a price sent again
// replaces its volume too, and that every read of prices has it (D-273).
func TestVolumeIsStoredBesideTheClose(t *testing.T) {
	t.Parallel()
	store, _ := newStore(t)
	etf := instrument(t, etfISIN, "SYNTH").String()
	first := volumePrice(t, etf, "2026-03-02", "12345.5")
	none, zero := volumePrice(t, etf, "2026-03-03", ""), volumePrice(t, etf, "2026-03-04", "0")
	all := []valuation.Price{first, none, zero}
	saved(t, store, all, 3)
	saved(t, store, all, 0)
	got, err := store.Prices(t.Context(), etf, date(t, "2026-03-04"))
	check(t, "prices", all, got, err)
	got, err = store.PriceHistory(t.Context(), etfISIN, date(t, "2026-03-02"), date(t, "2026-03-04"))
	check(t, "the price history", all, got, err)
	got, err = store.LatestPrices(t.Context(), etfISIN)
	check(t, "the latest prices", all[2:], got, err)

	corrected, dropped := volumePrice(t, etf, "2026-03-03", "7"), volumePrice(t, etf, "2026-03-02", "")
	saved(t, store, []valuation.Price{corrected, dropped}, 2)
	got, err = store.Prices(t.Context(), etf, date(t, "2026-03-04"))
	check(t, "prices sent again", []valuation.Price{dropped, corrected, zero}, got, err)
}

// saved stores prices and checks how many of them were new or differed.
func saved(t *testing.T, store *postgres.Store, prices []valuation.Price, want int) {
	t.Helper()
	if n, err := store.SavePricesChanged(t.Context(), prices, nil); err != nil || n != want {
		t.Errorf("SavePricesChanged = %d, %v; want %d", n, err, want)
	}
}

// TestPricesBetween checks that the prices of a range of days are the instrument's own,
// from its one source, both ends included.
func TestPricesBetween(t *testing.T) {
	t.Parallel()
	store, _ := newStore(t)
	etf := instrument(t, etfISIN, "SYNTH").String()
	own := []valuation.Price{
		volumePrice(t, etf, "2026-03-01", "10"), volumePrice(t, etf, "2026-03-02", "10"),
		volumePrice(t, etf, "2026-03-03", "10"), volumePrice(t, etf, "2026-03-04", "10"),
	}
	other := volumePrice(t, etf, "2026-03-02", "99")
	other.Source = "zz-other"
	saved(t, store, append(slices.Clone(own), other, volumePrice(t, instrument(t, etfISIN, "SYNX").String(), "2026-03-02", "5")), 6)
	got, err := store.PricesBetween(t.Context(), etf, date(t, "2026-03-02"), date(t, "2026-03-03"))
	check(t, "prices between", own[1:3], got, err)
	got, err = store.PricesValuing(t.Context(), etf, date(t, "2026-03-03"), date(t, "2026-03-03"))
	check(t, "prices with the one before", own[1:3], got, err)
	got, err = store.PricesValuing(t.Context(), etf, date(t, "2026-05-03"), date(t, "2026-05-04"))
	check(t, "the latest price, two months old", own[3:], got, err)
	got, err = store.PricesValuing(t.Context(), etf, date(t, "2026-02-01"), date(t, "2026-03-01"))
	check(t, "prices with none before", own[:1], got, err)
	for name, read := range map[string]func(context.Context, string, kernel.Date, kernel.Date) ([]valuation.Price, error){"PricesBetween": store.PricesBetween, "PricesValuing": store.PricesValuing} {
		got, err = read(t.Context(), "XX0000000001/NONE", date(t, "2026-03-02"), date(t, "2026-03-03"))
		if err != nil || len(got) != 0 {
			t.Errorf("%s of an unpriced instrument = %v, %v; want none", name, got, err)
		}
	}
}
