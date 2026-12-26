package postgres_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/ingest/postgres"
)

// TestKeepWatermark checks that a claim returns the origin stored for the instance's
// watermark, none before the first, and that once it was emptied nothing of it is left,
// wherever in it a fief's instrument was named.
func TestKeepWatermark(t *testing.T) {
	t.Parallel()
	pool := newPool(t)
	s := postgres.New(pool)
	const marks = `{"waiting":["XX0000000001"],"prices":{"XX0000000001":"2026-03-01"},"later":{"at":"2026-03-01T18:10:00Z","answered":["XX0000000001"]}}`
	for instance, watermark := range map[string]string{"prices": marks, "other": "its own"} {
		if _, err := pool.Exec(t.Context(), "INSERT INTO ingest.connector_instances (instance, watermark) VALUES ($1, $2)", instance, watermark); err != nil {
			t.Fatalf("inserting %s: %v", instance, err)
		}
	}
	if diff := cmp.Diff(app.SyncClaim{Watermark: marks}, claim(t, s, "prices", t0())); diff != "" {
		t.Errorf("a watermark from before origins were kept (-want +got):\n%s", diff)
	}
	told := ingest.WatermarkOrigin{Repository: "registry.invalid/prices", Signer: "OpenFiefCI/ci", MarketData: true, FiefInstruments: true}
	less := ingest.WatermarkOrigin{Repository: "registry.invalid/prices", MarketData: true}
	for i, step := range []struct {
		origin ingest.WatermarkOrigin
		keep   bool
		want   app.SyncClaim
	}{
		{origin: told, keep: true, want: app.SyncClaim{Watermark: marks, Origin: told}},
		{origin: less, want: app.SyncClaim{Origin: less}},
	} {
		if err := s.KeepWatermark(t.Context(), "prices", step.origin, step.keep); err != nil {
			t.Fatalf("KeepWatermark: %v", err)
		}
		if diff := cmp.Diff(step.want, claim(t, s, "prices", t0().Add(time.Duration(i+1)*time.Hour))); diff != "" {
			t.Errorf("claim %d (-want +got):\n%s", i+1, diff)
		}
	}
	var left int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM ingest.connector_instances i WHERE i::text LIKE '%XX0000000001%'").Scan(&left); err != nil || left != 0 {
		t.Errorf("%d rows still name a fief's instrument, %v", left, err)
	}
	if got := claim(t, s, "other", t0()); got.Watermark != "its own" {
		t.Errorf("another instance's watermark is %q", got.Watermark)
	}
}
