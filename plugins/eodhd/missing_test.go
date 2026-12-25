package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/arkadiuss/openfief/internal/valuation/eodhd"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
)

func TestMissingKindOf(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		err  error
		want connectorv1.MissingPricesKind
	}{
		{eodhd.ErrQuotaUsedUp, connectorv1.MissingPricesKind_MISSING_PRICES_KIND_QUOTA_USED_UP},
		{eodhd.ErrTooManyRequests, connectorv1.MissingPricesKind_MISSING_PRICES_KIND_TOO_MANY_REQUESTS},
		{eodhd.ErrNotListed, connectorv1.MissingPricesKind_MISSING_PRICES_KIND_NOT_LISTED},
		{eodhd.ErrAmbiguous, connectorv1.MissingPricesKind_MISSING_PRICES_KIND_SEVERAL_LISTINGS},
		{eodhd.ErrQuoteCurrency, connectorv1.MissingPricesKind_MISSING_PRICES_KIND_CURRENCY},
		{errors.ErrUnsupported, connectorv1.MissingPricesKind_MISSING_PRICES_KIND_OTHER},
	} {
		if got := missingKindOf(fmt.Errorf("an instrument: %w", tt.err)); got != tt.want {
			t.Errorf("missingKindOf(%v) = %v, want %v", tt.err, got, tt.want)
		}
	}
}
