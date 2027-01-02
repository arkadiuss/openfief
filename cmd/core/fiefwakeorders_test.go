package main

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// sentInWake has the agent of the fief send a buy of n units in the wake, at the limit price.
func (f *ledgerFixture) sentInWake(t *testing.T, id string, wake, n int64, limit string) execution.Intent {
	t.Helper()
	s := f.submission(t, "fief-1", id, execution.SideBuy, n)
	s.Wake, s.Request.Limit, s.MaxFee = wake, zloty(t, limit), zloty(t, "5") // a fee for each fill
	i, err := f.ledger.Submit(t.Context(), s)
	noErr(t, "submitting "+id, err)
	return i
}

// TestTheIntentsOfAWakeAreRead has a fief whose agent sent intents in two wakes, one denied by a rule, one
// partly filled and then cancelled, one the owner denies and one that waits: the store names those of a
// wake, counts those of several at once, and names what became of each in a span of time.
func TestTheIntentsOfAWakeAreRead(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	ctx := t.Context()
	f.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	store := executionpg.New(joined(f.pool))

	start := f.at.Add(-time.Second)
	f.sentInWake(t, "denied", 7, 1, "150") // far past the quote
	f.later()
	part := f.sentInWake(t, "part", 7, 5, "100")
	noErr(t, "approving", second(f.ledger.Approve(ctx, "part", newApproval())))
	noErr(t, "accepting", second(f.ledger.Accept(ctx, "part", orderOf(&part))))
	noErr(t, "filling", second(f.fill(t, "part", f.fillOf(t, "exec-1", 2))))
	bought := f.at
	f.later()
	f.sentInWake(t, "given-up", 8, 1, "100")
	noErr(t, "denying", second(f.ledger.Deny(ctx, "given-up", ownerSessionID)))
	f.later()
	f.sentInWake(t, "waits", 8, 1, "100")

	names := func(wake int64, limit int) []execution.IntentID {
		got, err := store.OfWake(ctx, "fief-1", wake, limit)
		noErr(t, "a wake's intents", err)
		out := make([]execution.IntentID, 0, len(got))
		for _, l := range got {
			out = append(out, l.ID)
		}
		return out
	}
	if diff := cmp.Diff([]execution.IntentID{"denied", "part"}, names(7, 10)); diff != "" {
		t.Errorf("the first wake's (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]execution.IntentID{"denied"}, names(7, 1)); diff != "" {
		t.Errorf("one of them (-want +got):\n%s", diff)
	}
	other, err := store.OfWake(ctx, "fief-2", 7, 10)
	if err != nil || len(other) != 0 {
		t.Errorf("of another fief: %v, %v", other, err)
	}

	counts, err := store.CountsOfWakes(ctx, "fief-1", []int64{7, 8, 9})
	noErr(t, "counting", err)
	if diff := cmp.Diff([]executionapp.WakeCounts{{Wake: 8, Allowed: 2}, {Wake: 7, Allowed: 1, Denied: 1}}, counts); diff != "" {
		t.Errorf("the counts (-want +got):\n%s", diff)
	}

	happened := func(from, to time.Time) executionapp.Happened {
		got, failed := store.Happened(ctx, "fief-1", from, to, 10)
		noErr(t, "what happened", failed)
		return got
	}
	wantSpans(t, f, happened, start, bought)
	wantDeniedAtRouting(t, f, store, happened)

	symbols, err := store.LastSymbols(ctx, "fief-1", []string{f.in.ISIN.String(), "PL0000000000"})
	noErr(t, "naming what it traded", err)
	if diff := cmp.Diff(map[string]string{f.in.ISIN.String(): f.in.Symbol}, symbols); diff != "" {
		t.Errorf("the symbols (-want +got):\n%s", diff)
	}
}

// wantSpans fails the test unless each span of time names what happened in it: since the start, until
// the fill, and since the order that was filled in part was cancelled.
func wantSpans(t *testing.T, f *ledgerFixture, happened func(from, to time.Time) executionapp.Happened, start, bought time.Time) {
	t.Helper()
	filled := []executionapp.SpanFill{{Intent: "part", Fill: "exec-1"}}
	want := executionapp.Happened{Denied: []execution.IntentID{"denied"}, Ended: []execution.IntentID{"given-up"}, Filled: filled}
	if diff := cmp.Diff(want, happened(start, time.Time{}), cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("since the start (-want +got):\n%s", diff)
	}
	want = executionapp.Happened{Denied: []execution.IntentID{"denied"}, Filled: filled}
	if diff := cmp.Diff(want, happened(start, bought), cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("until the fill (-want +got):\n%s", diff)
	}
	f.later()
	before := f.at.Add(-time.Second)
	f.confirm(t, "part", 2)
	want = executionapp.Happened{Ended: []execution.IntentID{"part"}}
	if diff := cmp.Diff(want, happened(before, time.Time{}), cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("since the cancel (-want +got):\n%s", diff)
	}
}

// wantDeniedAtRouting has a rule deny the intent that waits when it is about to be routed, and fails the
// test unless it then counts as denied.
func wantDeniedAtRouting(t *testing.T, f *ledgerFixture, store *executionpg.Store, happened func(from, to time.Time) executionapp.Happened) {
	t.Helper()
	f.later()
	f.quoteAt(t, "200")
	noErr(t, "approving the one that waits", second(f.ledger.Approve(t.Context(), "waits", newApproval())))
	counts, err := store.CountsOfWakes(t.Context(), "fief-1", []int64{8})
	noErr(t, "counting", err)
	if diff := cmp.Diff([]executionapp.WakeCounts{{Wake: 8, Allowed: 1, Denied: 1}}, counts); diff != "" {
		t.Errorf("the counts after the deny (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]execution.IntentID{"waits"}, happened(f.at.Add(-time.Second), time.Time{}).Denied); diff != "" {
		t.Errorf("denied since (-want +got):\n%s", diff)
	}
}
