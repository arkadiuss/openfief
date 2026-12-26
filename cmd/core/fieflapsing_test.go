package main

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// approvedFor is how long a fief may stay approved.
const approvedFor = 7 * 24 * time.Hour

// approves proposes the fief id and has the owner approve it with a rule set.
func (f *ledgerFixture) approves(t *testing.T, id fiefs.ID) {
	t.Helper()
	f.propose(t, id, "1000")
	f.approvesAgain(t, id)
}

// approvesAgain approves the fief id, which is proposed.
func (f *ledgerFixture) approvesAgain(t *testing.T, id fiefs.ID) {
	t.Helper()
	noErr(t, "approving", f.fiefs.ApproveWithRules(t.Context(), id, terms(fiefs.ModeAutotrade), f.rules(t, func(*fiefs.RuleSpec) {})))
}

// wantDue closes what is due and fails the test unless these fiefs are closed by it.
func (f *ledgerFixture) wantDue(t *testing.T, want ...fiefs.ID) {
	t.Helper()
	got, err := f.fiefs.ExpireDue(t.Context())
	noErr(t, "closing what is due", err)
	if !slices.Equal(got, want) {
		t.Errorf("closed %v, want %v", got, want)
	}
	for _, id := range want {
		if state := f.get(t, id).Fief.State; state != fiefs.StateClosed {
			t.Errorf("fief %s is %s, want it closed", id, state)
		}
	}
}

// TestApprovedFiefLapses checks that a fief that isn't active seven days after its approval
// is closed and can't be activated from that moment, also before it is closed, and that none
// before that and no active or proposed one is (D-239).
func TestApprovedFiefLapses(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.approves(t, "first")
	f.approves(t, "opened")
	noErr(t, "activating", f.fiefs.Activate(t.Context(), "opened"))
	f.propose(t, "proposed", "1000")
	f.at = f.at.Add(time.Hour)
	f.approves(t, "second")
	f.at = f.at.Add(approvedFor - time.Hour - time.Microsecond)
	f.wantDue(t)
	f.at = f.at.Add(time.Microsecond)
	if err := f.fiefs.Activate(t.Context(), "first"); !errors.Is(err, fiefsapp.ErrApprovalLapsed) {
		t.Errorf("activating it seven days later: %v, want ErrApprovalLapsed", err)
	}
	f.wantDue(t, "first")
	f.wantDue(t)
	noErr(t, "activating one with an hour left", f.fiefs.Activate(t.Context(), "second"))
	f.at = f.at.Add(approvedFor)
	f.wantDue(t)
	if n := one[int](t, f, "SELECT count(*) FROM river.river_job WHERE args->'event'->>'Kind' = 'fief.expire'"); n != 1 {
		t.Errorf("%d fiefs are said to have expired, want one", n)
	}
}

// TestNewApprovalStartsAnew checks that the seven days are those of the approval in force:
// one that was voided and given again lasts from then.
func TestNewApprovalStartsAnew(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.approves(t, "fief-1")
	f.at = f.at.Add(approvedFor - time.Hour)
	_, err := f.fiefs.VoidApprovals(t.Context(), []fiefs.ID{"fief-1"})
	noErr(t, "voiding the approval", err)
	f.approvesAgain(t, "fief-1")
	f.at = f.at.Add(approvedFor - time.Microsecond)
	f.wantDue(t)
	f.at = f.at.Add(time.Microsecond)
	f.wantDue(t, "fief-1")
}

// TestLapsedFiefsAreClosedOnce has several replicas close what is due at the same moment, one
// of the fiefs being damaged: the others are closed once each.
func TestLapsedFiefsAreClosedOnce(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	for _, id := range []fiefs.ID{"a", "b", "c"} {
		f.approves(t, id)
	}
	f.at = f.at.Add(approvedFor)
	f.exec(t, "ALTER TABLE fiefs.fief DROP CONSTRAINT IF EXISTS fief_unopened_uses_nothing", "UPDATE fiefs.fief SET reserved = 1 WHERE fief_id = 'b'")
	var (
		all    sync.WaitGroup
		mu     sync.Mutex
		closed []fiefs.ID
	)
	for range 3 {
		all.Go(func() {
			got, err := f.fiefs.ExpireDue(t.Context())
			mu.Lock()
			defer mu.Unlock()
			closed = append(closed, got...)
			if !errors.Is(err, fiefsapp.ErrCorrupt) {
				t.Errorf("closing with a damaged fief there: %v, want ErrCorrupt", err)
			}
		})
	}
	all.Wait()
	slices.Sort(closed)
	if !slices.Equal(closed, []fiefs.ID{"a", "c"}) {
		t.Errorf("closed %v, want a and c, once each", closed)
	}
}
