package main

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
)

// approvesNew has the owner approve fief-1 with the passkey they hold now. From then on a
// fief is activated only on an approval signed with a passkey that works.
func (w *fiefApprovalWorld) approvesNew(t *testing.T) {
	t.Helper()
	w.sources.signers = w.served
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
func (w *fiefApprovalWorld) changesPasskey(t *testing.T) func() error {
	t.Helper()
	old := (&identity.Passkey{CredentialID: w.dev.CredentialID()}).ID()
	origins, err := identity.NewOrigins([]string{localUI})
	noErr(t, "the origins", err)
	w.enroll(t, origins)
	return func() error {
		_, err := w.auth.RemovePasskey(t.Context(), localUI, w.session, old)
		return err //nolint:wrapcheck // the test reads the use case's own error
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
			noErr(t, "removing the passkey", remove())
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
	noErr(t, "removing the passkey", remove())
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
		noErr(t, "voiding", f.fiefs.VoidApprovalSignedAs(t.Context(), "fief-1", by, fiefs.VoidingPasskeyRemoved))
	}
	if got := f.get(t, "fief-1").Fief.State; got != fiefs.StateApproved {
		t.Errorf("the fief is %s, want it approved still", got)
	}
	if err := f.fiefs.VoidApprovalSignedAs(t.Context(), "none", of, fiefs.VoidingPasskeyRemoved); !errors.Is(err, fiefsapp.ErrUnknownFief) {
		t.Errorf("voiding an unknown fief: %v, want ErrUnknownFief", err)
	}
}

// holdsCommit has every transaction that does what to the table wait at its very end, once
// all it does and checks is done, and returns what lets them commit.
func (w *fiefApprovalWorld) holdsCommit(t *testing.T, what, table string) func() {
	t.Helper()
	const key = 4711
	w.exec(t, fmt.Sprintf(`CREATE FUNCTION public.zz_hold() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM pg_advisory_xact_lock(%d); RETURN NULL; END $$`, key),
		// Of the deferred triggers of one change the last by name runs last.
		fmt.Sprintf(`CREATE CONSTRAINT TRIGGER zz_hold AFTER %s ON %s DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.zz_hold()`, what, table))
	tx, err := w.pool.Begin(t.Context())
	noErr(t, "opening a transaction", err)
	_, err = tx.Exec(t.Context(), "SELECT pg_advisory_xact_lock($1)", key)
	noErr(t, "holding the commits", err)
	return func() { t.Helper(); noErr(t, "letting go", tx.Rollback(t.Context())) }
}

// waits returns once n statements wait for a lock.
func (w *fiefApprovalWorld) waits(t *testing.T, n int) {
	t.Helper()
	w.until(t, fmt.Sprintf(`SELECT count(*) = %d FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`, n))
}

// TestRemovalCrossesTheUse removes the passkey while the approval of a new fief that it
// signed is being used, each of the two held at its very end while the other comes (D-276).
// Either the removal waits, sees the approval used and has it voided, or the approval can't
// be used any more. Never is the fief left approved by a passkey that is gone.
func TestRemovalCrossesTheUse(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		what, table string
		useFirst    bool
	}{
		"the use first":     {"UPDATE", "identity.approvals", true},
		"the removal first": {"DELETE", "identity.passkeys", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			w.proposeFor(t)
			id, err := askNew(fiefTerms(1))(t, w)
			noErr(t, "asking", err)
			old := w.dev
			remove := w.changesPasskey(t)
			w.dev = old
			use := w.signs(t, id)
			var used, removed error
			steps := []func(){
				func() { _, used = use() },
				func() { removed = remove() },
			}
			if !tt.useFirst {
				slices.Reverse(steps)
			}
			release := w.holdsCommit(t, tt.what, tt.table)
			var both sync.WaitGroup
			both.Go(steps[0])
			w.waits(t, 1)
			both.Go(steps[1])
			w.waits(t, 2)
			release()
			both.Wait()
			noErr(t, "removing the passkey", removed)
			if (used == nil) != tt.useFirst {
				t.Errorf("using the approval: %v", used)
			}
			r := w.get(t, "fief-1").Fief
			if voided := r.Voided == fiefs.VoidingPasskeyRemoved; r.State != fiefs.StateProposed || voided != tt.useFirst {
				t.Errorf("the fief is %s, voided by %q", r.State, r.Voided)
			}
		})
	}
}

// TestRemovedPasskeyMakesNoChange asks for a change of each kind and removes the passkey the
// owner signed it with before the signature arrives: nothing changes and the request waits on,
// to be approved with the passkey they have. One it signed and that was made stands (D-276).
func TestRemovedPasskeyMakesNoChange(t *testing.T) {
	t.Parallel()
	for name, tt := range askedChanges() {
		if name == "new fief" {
			// It is acted on once it is activated, so its approval is voided.
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			tt.before(t, w)
			id, err := tt.other(t, w)
			noErr(t, "asking", err)
			first := w.dev
			remove := w.changesPasskey(t)
			second := w.dev
			w.dev = first
			finish := w.signs(t, id)
			was := w.get(t, "fief-1")
			noErr(t, "removing the passkey", remove())
			if done, late := finish(); late == nil {
				t.Errorf("the signature of a removed passkey was taken: %s", done.Approval.State)
			}
			if now, state := w.get(t, "fief-1"), w.request(t, id).State; now.Version != was.Version || state != identity.ApprovalOpen {
				t.Errorf("the fief went from version %d to %d and the request is %s", was.Version, now.Version, state)
			}

			w.dev = second
			remove = w.changesPasskey(t)
			third := w.dev
			w.dev = second
			w.wantTaken(t, id)
			w.dev = third
			noErr(t, "removing the passkey that signed it", remove())
			if now := w.get(t, "fief-1"); !tt.fits(t, &now) {
				t.Errorf("a change that was made is taken back: %+v", now)
			}
		})
	}
}
