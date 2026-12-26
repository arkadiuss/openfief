package postgres_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/ingest/postgres"
)

// syncedStatus completes b as a sync of eodhd that ended at at, and returns
// the instance's status then.
func syncedStatus(t *testing.T, s *postgres.Store, at time.Time, b *ingest.Batch) ingest.SyncStatus {
	t.Helper()
	start := at.Add(-time.Minute)
	claim(t, s, "eodhd", start)
	if err := s.StartBatch(t.Context(), "eodhd", app.OpenBatch{ID: b.ID, Mode: b.Mode}, start); err != nil {
		t.Fatalf("%s: StartBatch: %v", b.ID, err)
	}
	if err := s.CompleteSync(t.Context(), b, "w", succeeded("eodhd", b, at.Add(time.Hour), at), time.Time{}); err != nil {
		t.Fatalf("%s: CompleteSync: %v", b.ID, err)
	}
	got, err := s.SyncStatuses(t.Context())
	if err != nil || len(got) != 1 {
		t.Fatalf("%s: SyncStatuses = %+v, %v; want one", b.ID, got, err)
	}
	return got[0]
}

// TestMissingPricesStand syncs a market-data connector five times in two days:
// its status keeps each reason for a day after the last sync that had it, with
// the highest count of that day, and the last sync that brought prices; and
// what was recorded is append-only.
func TestMissingPricesStand(t *testing.T) {
	t.Parallel()
	pool := newPool(t)
	s := postgres.New(pool)
	at := func(h int) time.Time { return t0().Add(time.Duration(h) * time.Hour) }
	quota := func(n int) ingest.MissingPrices {
		return ingest.MissingPrices{Kind: ingest.MissingQuotaUsedUp, Count: n}
	}
	unlisted := ingest.MissingPrices{Kind: ingest.MissingNotListed, Count: 1}
	standing := func(m ingest.MissingPrices, h int) ingest.StandingMissingPrices {
		return ingest.StandingMissingPrices{Kind: m.Kind, Count: m.Count, Last: at(h)}
	}
	for i, step := range []struct {
		name    string
		hour    int
		prices  int
		missing []ingest.MissingPrices
		// lastPrices is the hour of the last sync with prices, 0 for none.
		lastPrices int
		noPrices   bool
		want       []ingest.StandingMissingPrices
	}{
		{name: "the quota is used up already", hour: 1, missing: []ingest.MissingPrices{quota(5)}, noPrices: true, want: []ingest.StandingMissingPrices{standing(quota(5), 1)}},
		{
			name: "a sync that got all but one", hour: 7, prices: 4, missing: []ingest.MissingPrices{unlisted}, lastPrices: 7,
			want: []ingest.StandingMissingPrices{standing(quota(5), 1), standing(unlisted, 7)},
		},
		{
			name: "fewer are missing than the day's most", hour: 13, prices: 3, missing: []ingest.MissingPrices{quota(2), unlisted}, lastPrices: 13,
			want: []ingest.StandingMissingPrices{standing(quota(5), 13), standing(unlisted, 13)},
		},
		{
			name: "the first one is a day old", hour: 25, missing: []ingest.MissingPrices{quota(4)}, lastPrices: 13, noPrices: true,
			want: []ingest.StandingMissingPrices{standing(quota(4), 25), standing(unlisted, 13)},
		},
		{name: "a day without either", hour: 49, prices: 5, lastPrices: 49},
	} {
		got := syncedStatus(t, s, at(step.hour), &ingest.Batch{
			ID: ingest.BatchID("m-" + strconv.Itoa(i)), Institution: "eodhd", Source: app.SourceSync, Mode: ingest.ModeTransactions,
			Prices: step.prices, MissingPrices: step.missing,
		})
		if diff := cmp.Diff(step.want, got.MissingPrices); diff != "" {
			t.Errorf("%s: missing prices (-want +got):\n%s", step.name, diff)
		}
		var last time.Time
		if step.lastPrices > 0 {
			last = at(step.lastPrices)
		}
		if !got.LastPrices.Equal(last) || got.BroughtNoPrices() != step.noPrices {
			t.Errorf("%s: last prices at %v, brought none %v; want %v, %v", step.name, got.LastPrices, got.BroughtNoPrices(), last, step.noPrices)
		}
	}
	for _, sql := range []string{"DELETE FROM ingest.missing_prices", "UPDATE ingest.missing_prices SET count = 1", "TRUNCATE ingest.missing_prices"} {
		if _, err := pool.Exec(t.Context(), sql); err == nil {
			t.Errorf("%s succeeded, want the append-only trigger to refuse it", sql)
		}
	}
}
