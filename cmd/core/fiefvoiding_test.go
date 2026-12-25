package main

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
)

// approvesNew has the owner approve fief-1 with the passkey they hold now.
func (w *fiefApprovalWorld) approvesNew(t *testing.T) {
	t.Helper()
	id, err := askNew(fiefTerms(1))(t, w)
	noErr(t, "asking", err)
	done, err := w.approve(t, id)
	noErr(t, "approving", err)
	if done.Approval.State != identity.ApprovalUsed {
		t.Fatalf("the approval is %s, want it used", done.Approval.State)
	}
}

// changesPasskey has the owner enroll another passkey and returns what removes the one
// they had.
func (w *fiefApprovalWorld) changesPasskey(t *testing.T) func() {
	t.Helper()
	old := (&identity.Passkey{CredentialID: w.dev.CredentialID()}).ID()
	origins, err := identity.NewOrigins([]string{localUI})
	noErr(t, "the origins", err)
	w.enroll(t, origins)
	return func() {
		t.Helper()
		_, err := w.auth.RemovePasskey(t.Context(), localUI, w.session, old)
		noErr(t, "removing the passkey", err)
	}
}

// TestRemovedPasskeyVoidsTheFiefItApproved checks what the removal of the passkey that signed
// a new fief does to it (D-276): one not yet active is proposed again and can be approved
// anew, and one that is active, or that another passkey has approved since, stands.
func TestRemovedPasskeyVoidsTheFiefItApproved(t *testing.T) {
	t.Parallel()
	nothing := func(*testing.T, *fiefApprovalWorld) {}
	for name, tt := range map[string]struct {
		before, after func(t *testing.T, w *fiefApprovalWorld)
		want          fiefs.State
	}{
		"not yet active": {want: fiefs.StateProposed, before: nothing, after: nothing},
		"active": {want: fiefs.StateActive, after: nothing, before: func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			noErr(t, "activating", w.fiefs.Activate(t.Context(), "fief-1"))
		}},
		"approved again since": {want: fiefs.StateApproved, before: nothing, after: func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			_, err := w.fiefs.VoidApprovals(t.Context(), []fiefs.ID{"fief-1"})
			noErr(t, "voiding", err)
			w.approvesNew(t)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			w.proposeFor(t)
			w.approvesNew(t)
			tt.before(t, w)
			remove := w.changesPasskey(t)
			tt.after(t, w)
			was := w.events(t, "fief-1")
			remove()
			w.wantAfterRemoval(t, tt.want, was)
		})
	}
}

// wantAfterRemoval checks that fief-1 is in state want: voided and free to be approved anew,
// or with no event but was.
func (w *fiefApprovalWorld) wantAfterRemoval(t *testing.T, want fiefs.State, was []string) {
	t.Helper()
	if got := w.get(t, "fief-1").Fief.State; got != want {
		t.Fatalf("the fief is %s, want it %s", got, want)
	}
	if want == fiefs.StateProposed {
		w.wantVoided(t, "fief-1", fiefs.VoidingPasskeyRemoved)
		w.approvesNew(t)
		return
	}
	if now := w.events(t, "fief-1"); !slices.Equal(now, was) {
		t.Errorf("the events are %q, want no more than %q", now, was)
	}
}

// TestRemovalWaitsForNoFief checks that a passkey is removed though the fief it approved
// can't be read, and that the approval is voided once the fief is repaired.
func TestRemovalWaitsForNoFief(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.proposeFor(t)
	w.approvesNew(t)
	remove := w.changesPasskey(t)
	w.exec(t, "UPDATE fiefs.fief SET shortfall = repeat('9', 500)::numeric")
	remove()
	w.exec(t, "UPDATE fiefs.fief SET shortfall = 0")
	if got := w.get(t, "fief-1").Fief.State; got != fiefs.StateApproved {
		t.Fatalf("the fief is %s, want it approved still", got)
	}
	w.at = w.at.Add(time.Hour)
	if failed, err := w.served.approvals.SettleEnds(t.Context()); err != nil || len(failed) > 0 {
		t.Fatalf("trying again left %d, %v", len(failed), err)
	}
	w.wantVoided(t, "fief-1", fiefs.VoidingPasskeyRemoved)
}

// TestVoidsOnlyWhatTheApprovalDecided checks that an approval that didn't approve the fief
// voids nothing of it.
func TestVoidsOnlyWhatTheApprovalDecided(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.approved(t, "fief-1", "agent-1", "sleeve-1")
	f.approved(t, "fief-2", "agent-1", "sleeve-1")
	of := fiefs.Approval(one[string](t, f, "SELECT approval_ref FROM fiefs.decision WHERE fief_id = 'fief-2'"))
	for _, by := range []fiefs.Approval{of, "unknown"} {
		noErr(t, "voiding", f.fiefs.VoidApprovalSignedAs(t.Context(), "fief-1", by))
	}
	if got := f.get(t, "fief-1").Fief.State; got != fiefs.StateApproved {
		t.Errorf("the fief is %s, want it approved still", got)
	}
	if err := f.fiefs.VoidApprovalSignedAs(t.Context(), "none", of); !errors.Is(err, fiefsapp.ErrUnknownFief) {
		t.Errorf("voiding an unknown fief: %v, want ErrUnknownFief", err)
	}
}
