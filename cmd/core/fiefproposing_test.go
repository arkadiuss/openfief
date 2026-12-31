package main

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// TestProposingAsksOrProposesNothing proposes a fief on terms that a rule refuses, and in nobody's
// session, which leaves nothing, and then on terms that fit: the fief and its request are there, once
// however often it is sent.
func TestProposingAsksOrProposesNothing(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	lease, err := fiefs.NewLease(zloty(t, "5000"))
	noErr(t, "the lease", err)
	send := func(by fiefsapp.OwnerSessionID, version int) (fiefsapp.RequestID, error) {
		on := fiefTerms(version)
		on.Rules = *w.rules(t, func(*fiefs.RuleSpec) {})
		return w.served.asking.ProposeNew(t.Context(), by, &fiefsapp.Proposal{ID: "fief-1", Agent: "agent-1", Sleeve: "sleeve-1", Thesis: testThesis, Lease: lease}, on)
	}
	for name, tt := range map[string]struct {
		by      fiefsapp.OwnerSessionID
		version int
		want    error
	}{
		"no such version of the thesis": {ownerSessionID, 3, fiefsapp.ErrNoThesisVersion},
		"nobody's session":              {"", 1, fiefs.ErrOwnerNeeded},
	} {
		if _, err = send(tt.by, tt.version); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", name, err, tt.want)
		}
		if _, err = w.fiefs.Get(t.Context(), "fief-1"); !errors.Is(err, fiefsapp.ErrUnknownFief) {
			t.Errorf("%s: the fief is there (%v)", name, err)
		}
	}
	w.wantRequests(t, 0)

	id, err := send(ownerSessionID, 1)
	noErr(t, "proposing", err)
	if _, err := send(ownerSessionID, 1); !errors.Is(err, fiefsapp.ErrFiefExists) {
		t.Errorf("proposing it again: %v, want %v", err, fiefsapp.ErrFiefExists)
	}
	w.wantRequests(t, 1)
	w.wantOwners(t, "fief.propose")
	w.wantTaken(t, id)
}

// TestTakingOneApprovalBack takes the approval of a fief back that isn't active yet, which leaves
// another's, and then that of an active one, which stands (D-239).
func TestTakingOneApprovalBack(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.proposeFor(t)
	w.approvesNew(t)
	w.propose(t, "fief-2", "1000")
	noErr(t, "approving another", w.fiefs.ApproveWithRules(t.Context(), "fief-2", terms(fiefs.ModeApproveEach), w.rules(t, func(*fiefs.RuleSpec) {})))
	if err := w.fiefs.TakeBack(t.Context(), "fief-1", ""); !errors.Is(err, fiefs.ErrOwnerNeeded) {
		t.Errorf("in nobody's session: %v, want %v", err, fiefs.ErrOwnerNeeded)
	}
	noErr(t, "taking the approval back", w.fiefs.TakeBack(t.Context(), "fief-1", ownerSessionID))
	w.wantVoided(t, "fief-1", fiefs.VoidingTakenBack)
	w.wantOwners(t, "fief.void_approval")
	if state := w.get(t, "fief-2").Fief.State; state != fiefs.StateApproved {
		t.Errorf("the other fief is %s, want approved", state)
	}
	w.approvesNew(t)
	noErr(t, "activating", w.fiefs.Activate(t.Context(), "fief-1"))
	if err := w.fiefs.TakeBack(t.Context(), "fief-1", ownerSessionID); !errors.Is(err, fiefs.ErrTransition) {
		t.Errorf("of an active fief: %v, want %v", err, fiefs.ErrTransition)
	}
}

// wantOwners checks that the last event of the kind of fief-1 names the owner's session.
func (w *fiefApprovalWorld) wantOwners(t *testing.T, kind string) {
	t.Helper()
	const by = `SELECT args->'event'->>'Session' FROM river.river_job
		WHERE kind = 'fiefs.event' AND args->'event'->>'Fief' = 'fief-1' AND args->'event'->>'Kind' = $1 ORDER BY id DESC LIMIT 1`
	if got := one[string](t, w.ledgerFixture, by, kind); got != string(ownerSessionID) {
		t.Errorf("%s names the session %q, want the owner's", kind, got)
	}
}
