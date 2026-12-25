package app_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/attention/app"
	"github.com/arkadiuss/openfief/internal/ingest"
)

// missed is the status of prices-main with kinds missing, by count.
func missed(kinds ...ingest.StandingMissingPrices) ingest.SyncStatus {
	return ingest.SyncStatus{Instance: "prices-main", MissingPrices: kinds}
}

// TestMissingPrices checks that each reason of each instance is a condition of
// its own in the core's words, with how many instruments and indices it is
// about, and that a condition is valid.
func TestMissingPrices(t *testing.T) {
	t.Parallel()
	cond := func(kind string, n int, detail string) attention.Condition {
		return attention.Condition{Kind: attention.KindPricesMissing, Subject: "prices-main/" + kind, Detail: detail, Count: n}
	}
	for _, tt := range []struct {
		name     string
		statuses []ingest.SyncStatus
		err      error
		want     []attention.Condition
	}{
		{name: "nothing is missing", statuses: []ingest.SyncStatus{missed()}},
		{
			name: "a used-up quota and an instrument nobody lists",
			statuses: []ingest.SyncStatus{missed(
				ingest.StandingMissingPrices{Kind: ingest.MissingQuotaUsedUp, Count: 5}, ingest.StandingMissingPrices{Kind: ingest.MissingNotListed, Count: 1})},
			want: []attention.Condition{
				cond("quota-used-up", 5, "5 instruments and indices got no new prices in a sync. OpenFief asks for them first in the next sync, what you hold before the rest."),
				cond("not-listed", 1, "1 instrument or index got no new price in a sync."),
			},
		},
		{
			name:     "one in too many requests",
			statuses: []ingest.SyncStatus{missed(ingest.StandingMissingPrices{Kind: ingest.MissingTooManyRequests, Count: 1})},
			want:     []attention.Condition{cond("too-many-requests", 1, "1 instrument or index got no new price in a sync. OpenFief asks for it first in the next sync, what you hold before the rest.")},
		},
		{
			name: "nothing the owner holds or targets",
			statuses: []ingest.SyncStatus{missed(
				ingest.StandingMissingPrices{Kind: ingest.MissingQuotaUsedUp, Count: 3, SecondaryOnly: true}, ingest.StandingMissingPrices{Kind: ingest.MissingCurrency, Count: 1, SecondaryOnly: true})},
			want: []attention.Condition{
				cond("quota-used-up/secondary", 3, "3 instruments and indices got no new prices in a sync. You neither hold nor target them: a fief may trade them, or only the connector's configuration lists them. OpenFief asks for what you hold first."),
				cond("currency/secondary", 1, "1 instrument or index got no new price in a sync. You neither hold nor target it: a fief may trade it, or only the connector's configuration lists it."),
			},
		},
		{name: "the store fails", err: errSyncs},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := app.MissingPrices(fakeSyncs{statuses: tt.statuses, err: tt.err}).Find(t.Context())
			if diff := cmp.Diff(tt.err, err, cmpopts.EquateErrors()); diff != "" {
				t.Fatalf("error (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("conditions (-want +got):\n%s", diff)
			}
			for i := range got {
				if err := got[i].Validate(); err != nil {
					t.Errorf("Validate: %v", err)
				}
			}
		})
	}
}

// TestMissingPricesItem sweeps the check through a week of syncs: every sync
// that repeats a reason keeps its one item, an acknowledged one opens again
// only when more prices are missing than it was acknowledged with, and once
// it cleared the reason is news again.
func TestMissingPricesItem(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, time.November, 3, 6, 0, 0, 0, time.UTC)
	item := attention.Item{ID: 1, Kind: attention.KindPricesMissing, Subject: "prices-main/quota-used-up"}
	for i, step := range []struct {
		name        string
		missing     int
		acknowledge bool
		state       attention.State
		detail      string
		changes     int
	}{
		{name: "raised", missing: 5, state: attention.StateOpen, detail: "5", changes: 1},
		{name: "the same again", missing: 5, state: attention.StateOpen, detail: "5", changes: 1},
		{name: "open, and fewer", missing: 4, acknowledge: true, state: attention.StateAcknowledged, detail: "4", changes: 3},
		{name: "acknowledged, and the same", missing: 4, state: attention.StateAcknowledged, detail: "4", changes: 3},
		{name: "acknowledged, and fewer", missing: 2, state: attention.StateAcknowledged, detail: "4", changes: 3},
		{name: "back to as many", missing: 4, state: attention.StateAcknowledged, detail: "4", changes: 3},
		{name: "more", missing: 11, acknowledge: true, state: attention.StateAcknowledged, detail: "11", changes: 5},
		{name: "a day without it", state: attention.StateResolved, detail: "11", changes: 6},
		{name: "and it comes back, smaller", missing: 2, state: attention.StateOpen, detail: "2", changes: 7},
	} {
		at := start.Add(time.Duration(i) * time.Hour)
		st := missed()
		if step.missing > 0 {
			st = missed(ingest.StandingMissingPrices{Kind: ingest.MissingQuotaUsedUp, Count: step.missing})
		}
		conds, err := app.MissingPrices(fakeSyncs{statuses: []ingest.SyncStatus{st}}).Find(t.Context())
		if err != nil {
			t.Fatalf("%s: Find: %v", step.name, err)
		}
		reconcileInto(t, &item, conds, at)
		if step.acknowledge {
			ch, _, ackErr := attention.Acknowledge(&item, at)
			if ackErr != nil {
				t.Fatalf("%s: Acknowledge: %v", step.name, ackErr)
			}
			item.Changes = append(item.Changes, ch)
		}
		got, _, _ := strings.Cut(item.Current().Detail, " ")
		if item.State() != step.state || got != step.detail || len(item.Changes) != step.changes {
			t.Errorf("%s: %v about %s after %d changes, want %v about %s after %d", step.name, item.State(), got, len(item.Changes), step.state, step.detail, step.changes)
		}
	}
}
