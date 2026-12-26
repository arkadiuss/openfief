package main

import (
	"context"
	"fmt"

	ingestapp "github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// pricedCloses tells ingest which closes have arrived from the source that values an
// instrument (D-94, ingestapp.StoredCloses).
type pricedCloses struct{ prices pricesBetween }

var _ ingestapp.StoredCloses = pricedCloses{}

// HasCloseBetween reports whether instrument has a close dated from the first of the two days to the
// second, both included.
func (s pricedCloses) HasCloseBetween(ctx context.Context, instrument ledger.Instrument, from, to kernel.Date) (bool, error) {
	prices, err := s.prices.PricesBetween(ctx, instrument.String(), from, to)
	if err != nil {
		return false, fmt.Errorf("stored closes: %w", err)
	}
	return len(prices) > 0, nil
}
