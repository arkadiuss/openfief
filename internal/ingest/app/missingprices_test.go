package app_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/app"
)

// TestSyncKeepsMissingPrices checks that a batch keeps how many prices a
// sync brought and why some are missing, summed and capped, and that only a
// market-data connector is heard about missing prices (D-123): another
// one's delivery is booked without them.
func TestSyncKeepsMissingPrices(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		marketData bool
		want       []ingest.MissingPrices
	}{
		"a market-data connector": {marketData: true, want: []ingest.MissingPrices{{Kind: ingest.MissingQuotaUsedUp, Count: ingest.MaxMissingPricesCount}}},
		"another connector":       {},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := delivery(t)
			d.MissingPrices = []ingest.MissingPrices{{Kind: ingest.MissingQuotaUsedUp, Count: 3}, {Kind: ingest.MissingQuotaUsedUp, Count: ingest.MaxMissingPricesCount}}
			c := connectors(t, &fakeCaller{delivery: d}, &fakeLedger{}, &fakeStores{})
			c.Declarations = fakeDeclarations{deliveries: true, byInstance: map[string]ingest.Declarations{"prices-main": {MarketData: tt.marketData}}}
			got, err := c.Sync(t.Context(), "prices-main", &app.SyncCall{ID: "b-1", Mode: ingest.ModeTransactions})
			if err != nil {
				t.Fatalf("Sync: %v", err)
			}
			if diff := cmp.Diff(tt.want, got.Batch.MissingPrices); diff != "" {
				t.Errorf("missing prices (-want +got):\n%s", diff)
			}
			if got.Batch.Prices != len(d.Prices)+len(d.IndexLevels) || got.Batch.Transactions != 1 {
				t.Errorf("the batch has %d prices and %d transactions, want %d and 1", got.Batch.Prices, got.Batch.Transactions, len(d.Prices)+len(d.IndexLevels))
			}
		})
	}
}
