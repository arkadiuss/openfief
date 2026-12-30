package postgres_test

import (
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/ingest/postgres"
)

// catchingUpSteps drives the sync state of one instance, failing the test
// when CatchingUp doesn't answer as wanted.
type catchingUpSteps struct {
	t *testing.T
	s *postgres.Store
}

func (c catchingUpSteps) want(when string, minutes int, want bool) {
	c.t.Helper()
	got, err := c.s.CatchingUp(c.t.Context(), "xtb-main", t0().Add(time.Duration(minutes)*time.Minute))
	if err != nil || got != want {
		c.t.Errorf("%s: CatchingUp = %v, %v; want %v", when, got, err, want)
	}
}

// sync claims the instance and completes batch id a minute later, due again
// at next, leaving it catching up or not.
func (c catchingUpSteps) sync(id ingest.BatchID, minutes, next int, catching bool) {
	c.t.Helper()
	at := t0().Add(time.Duration(minutes) * time.Minute)
	claim(c.t, c.s, "xtb-main", at)
	if err := c.s.StartBatch(c.t.Context(), "xtb-main", app.OpenBatch{ID: id, Mode: ingest.ModeTransactions}, at); err != nil {
		c.t.Fatalf("StartBatch: %v", err)
	}
	b := &ingest.Batch{ID: id, Institution: "xtb", Source: app.SourceSync, Mode: ingest.ModeTransactions}
	a := succeeded("xtb-main", b, t0().Add(time.Duration(next)*time.Minute), at.Add(time.Minute))
	a.CatchingUp = catching
	if err := c.s.CompleteSync(c.t.Context(), b, "w-"+string(id), a, time.Time{}); err != nil {
		c.t.Fatalf("CompleteSync: %v", err)
	}
}

// fail records failure n of batch id, retried at next.
func (c catchingUpSteps) fail(id ingest.BatchID, n, minutes, next int) {
	c.t.Helper()
	at := t0().Add(time.Duration(minutes) * time.Minute)
	if err := c.s.FailSync(c.t.Context(), failed(id, n, t0().Add(time.Duration(next)*time.Minute), at)); err != nil {
		c.t.Fatalf("FailSync: %v", err)
	}
}

// TestCatchingUp checks when an instance counts as catching up: while its
// first sync runs, and after a sync that left more to deliver, a failed one
// after it included; not once a sync left nothing, after three failures in a
// row, when it has been due for over an hour, as an uninstalled one is, or when
// its syncs have left more for a day. The day starts anew after a long stop
// and for another plugin.
func TestCatchingUp(t *testing.T) {
	t.Parallel()
	s := postgres.New(newPool(t))
	c := catchingUpSteps{t: t, s: s}
	c.want("an instance never synced", 0, false)
	claim(t, s, "xtb-main", t0())
	c.want("its first sync runs", 1, true)
	c.want("its first sync crashed", 11, false)

	c.sync("b-1", 20, 21, true)
	c.want("a sync left more", 22, true)
	c.want("due for over an hour", 82, false)

	claim(t, s, "xtb-main", t0().Add(23*time.Minute))
	if err := s.StartBatch(t.Context(), "xtb-main", app.OpenBatch{ID: "b-2", Mode: ingest.ModeTransactions}, t0().Add(23*time.Minute)); err != nil {
		t.Fatalf("StartBatch: %v", err)
	}
	c.fail("b-2", 1, 24, 29)
	c.want("one failure on the way", 25, true)
	c.fail("b-2", 3, 30, 60)
	c.want("three failures in a row", 31, false)

	c.sync("b-3", 61, 420, false)
	c.want("a sync left nothing", 63, false)
	claim(t, s, "xtb-main", t0().Add(420*time.Minute))
	c.want("a later sync runs", 421, false)

	const day = 24 * 60
	c.sync("b-4", 500, day, true)
	c.sync("b-5", day, day+400, true)
	c.want("still more after most of a day", day+30, true)
	c.want("still more after a day", 501+day, false)
	c.sync("b-6", 520+day, 600+day, false)
	c.sync("b-7", 600+day, 601+day, true)
	c.want("more again later", 602+day, true)

	c.sync("b-8", 3*day, 3*day+30, true)
	c.want("more after the core was stopped for a day", 3*day+2, true)
	c.sync("b-9", 3*day+30, 4*day+30, true)
	c.want("still more after a day again", 4*day+10, false)
	if err := s.KeepWatermark(t.Context(), "xtb-main", ingest.WatermarkOrigin{Repository: "example.org/other"}, false); err != nil {
		t.Fatalf("KeepWatermark: %v", err)
	}
	c.sync("b-10", 4*day+20, 4*day+21, true)
	c.want("another plugin starts from the beginning", 4*day+22, true)
}
