package main

import (
	"errors"
	"maps"
	"slices"

	"github.com/arkadiuss/openfief/internal/valuation/eodhd"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
)

// missing counts the instruments and indices a sync has no new prices of, by
// reason.
type missing map[connectorv1.MissingPricesKind]uint32

// add counts n more of kind.
func (m missing) add(kind connectorv1.MissingPricesKind, n int) {
	if n > 0 {
		m[kind] += uint32(n) //nolint:gosec // G115: how many instruments the owner holds or watches
	}
}

// entries are the counts as the delivery carries them, in the kinds' order;
// none for none.
func (m missing) entries() []*connectorv1.MissingPrices {
	out := make([]*connectorv1.MissingPrices, 0, len(m))
	for _, kind := range slices.Sorted(maps.Keys(m)) {
		out = append(out, &connectorv1.MissingPrices{Kind: kind, Count: m[kind]})
	}
	return out
}

// missingKindOf returns the kind of the reason err: a refusal of EODHD's, or
// what kept an instrument from being priced.
func missingKindOf(err error) connectorv1.MissingPricesKind {
	for _, k := range []struct {
		reason error
		kind   connectorv1.MissingPricesKind
	}{
		{eodhd.ErrQuotaUsedUp, connectorv1.MissingPricesKind_MISSING_PRICES_KIND_QUOTA_USED_UP},
		{eodhd.ErrTooManyRequests, connectorv1.MissingPricesKind_MISSING_PRICES_KIND_TOO_MANY_REQUESTS},
		{eodhd.ErrNotListed, connectorv1.MissingPricesKind_MISSING_PRICES_KIND_NOT_LISTED},
		{eodhd.ErrAmbiguous, connectorv1.MissingPricesKind_MISSING_PRICES_KIND_SEVERAL_LISTINGS},
		{eodhd.ErrQuoteCurrency, connectorv1.MissingPricesKind_MISSING_PRICES_KIND_CURRENCY},
	} {
		if errors.Is(err, k.reason) {
			return k.kind
		}
	}
	return connectorv1.MissingPricesKind_MISSING_PRICES_KIND_OTHER
}
