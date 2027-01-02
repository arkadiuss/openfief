package main

import (
	"context"
	"log/slog"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
)

// recordsIn reads the records kept with the fief's newest review.
func recordsIn(t *testing.T, s *orchestrationpg.Store) *orchestrationapp.ReviewRecords {
	t.Helper()
	got, err := s.ListedWakes(t.Context(), "fief-1", "", 1)
	noErr(t, "listing the wakes", err)
	records, err := s.RecordsOf(t.Context(), got[0].ID)
	noErr(t, "reading the records", err)
	return records
}

// brokenFigures fail in the database, as a statement of theirs would.
type brokenFigures struct{ db joinedPool }

func (f brokenFigures) Figures(ctx context.Context, _ fiefs.ID) (orchestrationapp.ReviewRecords, error) {
	_, err := f.db.Exec(ctx, "SELECT 1/0")
	return orchestrationapp.ReviewRecords{}, err
}

// TestAReviewIsKeptWhenItsFiguresCantBeRead has the read of the figures fail in the database: the review is
// stored all the same, and every figure is not known, with why (D-320).
func TestAReviewIsKeptWhenItsFiguresCantBeRead(t *testing.T) {
	t.Parallel()
	a := wakesAnAgent(t)
	a.wakes.Figures = brokenFigures{db: joined(a.pool)}
	noErr(t, "writing the review", a.writes(t, aReview("Margins.")))
	s := orchestrationpg.New(joined(a.pool))
	failed := orchestrationapp.Unknown{Why: orchestrationapp.RecordFailed}
	want := &orchestrationapp.ReviewRecords{ValueUnknown: failed, FallUnknown: failed, LimitUnknown: failed, HoldingsUnknown: failed}
	if diff := cmp.Diff(want, recordsIn(t, s)); diff != "" {
		t.Errorf("the records (-want +got):\n%s", diff)
	}
}

// TestAReviewHasTheRecordsOfItsFief has a fief's agent write a review with the core's own reading of the
// figures behind it.
func TestAReviewHasTheRecordsOfItsFief(t *testing.T) {
	t.Parallel()
	a := wakesAnAgent(t)
	noErr(t, "writing the review", a.writes(t, aReview("Margins.")))
	got := recordsIn(t, orchestrationpg.New(joined(a.pool)))
	if got == nil || got.HoldingsUnknown != (orchestrationapp.Unknown{}) || len(got.Holdings) != 0 || got.DrawdownLimit.IsZero() {
		t.Fatalf("the records are %+v, want those of a fief that holds nothing", got)
	}
	if got.Value == nil || got.Value.Value.Amount().IsZero() || got.Fall == nil || got.ValueUnknown.Why != "" {
		t.Errorf("the value is %+v, fall %v, unknown %+v", got.Value, got.Fall, got.ValueUnknown)
	}
}

// TestTheFiguresOfAReviewAreThePages values a fief that holds something as its page does, and reads the
// records back as they were stored, whatever the prices are later.
func TestTheFiguresOfAReviewAreThePages(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	noErr(t, "migrating", orchestrationpg.Migrate(t.Context(), f.pool))
	f.holding(t)
	f.on(t, "2026-03-04")
	f.closeOf(t, "2026-03-03", "90")
	pages := &fiefPages{fiefs: fiefspg.New(joined(f.pool)), values: f.worth, log: slog.New(slog.DiscardHandler)}
	got, err := reviewFigures{pages: pages}.Figures(t.Context(), "fief-1")
	noErr(t, "reading the figures", err)
	if got.Value == nil || got.Fall == nil || got.Value.ByOldPrices || got.Value.PricedOn.String() != "2026-03-03" {
		t.Fatalf("the value is %+v", got.Value)
	}
	// 999 PLN of cash and 40 units at 90, below the 5,000 it opened with.
	want := []string{"4599 PLN", "5000 PLN", "8.02", "20", "40 4000 PLN"}
	have := make([]string, 0, len(want))
	have = append(have, got.Value.Value.String(), got.Value.Peak.String(), got.Fall.String(), got.DrawdownLimit.String())
	for _, h := range got.Holdings {
		have = append(have, h.Units.String()+" "+h.Cost.String())
	}
	if diff := cmp.Diff(want, have); diff != "" {
		t.Errorf("the figures (-want +got):\n%s", diff)
	}

	s := orchestrationpg.New(joined(f.pool))
	wakes := &wakesFixture{ledgerFixture: f.ledgerFixture}
	id := storedWake(t, wakes, s)
	written := writtenReview(t, wakes, id, "install-records", "Margins.")
	got.ValueUnknown, got.FallUnknown = orchestrationapp.Unknown{}, orchestrationapp.Unknown{}
	unknown := orchestrationapp.Unknown{Why: "no_price", Instrument: recordedInstrument(f.in), Day: demoDate(t, "2026-03-04")}
	got.LimitUnknown, got.DrawdownLimit = unknown, kernel.Decimal{}
	written.Records = &got
	noErr(t, "storing the review", s.AddReview(t.Context(), written))
	kept, err := s.RecordsOf(t.Context(), id)
	noErr(t, "reading them back", err)
	if diff := cmp.Diff(&got, kept); diff != "" {
		t.Errorf("kept (-want +got):\n%s", diff)
	}
	wantRecordsKept(t, joined(f.pool))
}

// wantRecordsKept fails the test unless the database refuses to change or delete records.
func wantRecordsKept(t *testing.T, db joinedPool) {
	t.Helper()
	for _, table := range []string{"review_record", "review_unknown", "review_holding"} {
		for _, sql := range []string{"UPDATE orchestration." + table + " SET wake_id = wake_id", "DELETE FROM orchestration." + table} {
			if _, err := db.Exec(t.Context(), sql); err == nil {
				t.Errorf("%s was not refused", sql)
			}
		}
	}
}
