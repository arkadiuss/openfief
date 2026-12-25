package main

import (
	"context"
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
)

var errPricesDown = errors.New("store down")

// pricesOf answers for one instrument, or fails with err.
type pricesOf struct {
	instrument string
	prices     []valuation.Price
	err        error
}

func (p pricesOf) PricesBetween(_ context.Context, instrument string, from, to kernel.Date) ([]valuation.Price, error) {
	var out []valuation.Price
	for i := range p.prices {
		if d := p.prices[i].Date; instrument == p.instrument && !d.Before(from) && !d.After(to) {
			out = append(out, p.prices[i])
		}
	}
	return out, p.err
}

// TestPricedCloses checks that a close counts for its own instrument and days alone.
func TestPricedCloses(t *testing.T) {
	t.Parallel()
	isin, err := ledger.ParseISIN("XX00000SYNT3")
	if err != nil {
		t.Fatal(err)
	}
	in := ledger.Instrument{ISIN: isin, Symbol: "SYNT"}
	day := func(d int) kernel.Date { return demoDate(t, "2026-03-01").AddDays(d - 1) }
	stored := pricesOf{instrument: in.String(), prices: []valuation.Price{{Date: day(5)}}}
	for _, tt := range []struct {
		name     string
		of       ledger.Instrument
		from, to int
		want     bool
	}{
		{name: "in the days", of: in, from: 5, to: 9, want: true},
		{name: "before them", of: in, from: 6, to: 9},
		{name: "another symbol", of: ledger.Instrument{ISIN: isin, Symbol: "OTHER"}, from: 1, to: 9},
	} {
		if got, err := (pricedCloses{prices: stored}).HasCloseBetween(t.Context(), tt.of, day(tt.from), day(tt.to)); err != nil || got != tt.want {
			t.Errorf("%s: %v, %v; want %v", tt.name, got, err, tt.want)
		}
	}
	if _, err := (pricedCloses{prices: pricesOf{err: errPricesDown}}).HasCloseBetween(t.Context(), in, day(1), day(2)); !errors.Is(err, errPricesDown) {
		t.Errorf("error %v, want the store's", err)
	}
}
