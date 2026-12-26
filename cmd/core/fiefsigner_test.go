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

// TestRemovalCrossesTheActivation removes the passkey that approved a new fief while the fief
// is being activated, each of the two held at its very end while the other comes (D-276).
// Either the removal waits until the fief is active, whose approval was acted on by then, or
// the fief isn't activated and is proposed again. Never does it become active on a passkey
// that is gone.
func TestRemovalCrossesTheActivation(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		what, table string
		activeFirst bool
	}{
		"the activation first": {"UPDATE", "fiefs.fief", true},
		"the removal first":    {"DELETE", "identity.passkeys", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			w.proposeFor(t)
			w.approvesNew(t)
			remove := w.changesPasskey(t)
			var activated, removed error
			steps := []func(){
				func() { activated = w.fiefs.Activate(t.Context(), "fief-1") },
				func() { removed = remove() },
			}
			if !tt.activeFirst {
				slices.Reverse(steps)
			}
			release := w.holdsCommit(t, tt.what, tt.table)
			var both sync.WaitGroup
			both.Go(steps[0])
			w.waits(t, 1)
			both.Go(steps[1])
			w.waits(t, 2)
			if n := one[int](t, w.ledgerFixture, "SELECT count(*) FROM identity.passkeys"); n != 2 {
				t.Errorf("%d passkeys while the first of the two is under way, want both", n)
			}
			release()
			both.Wait()
			noErr(t, "removing the passkey", removed)
			w.wantActivated(t, activated, tt.activeFirst)
		})
	}
}

// wantActivated checks that fief-1 was activated, or that it wasn't, since the passkey that
// signed its approval is gone, and is proposed again.
func (w *fiefApprovalWorld) wantActivated(t *testing.T, err error, active bool) {
	t.Helper()
	want, state := error(nil), fiefs.StateActive
	if !active {
		want, state = fiefsapp.ErrSignerGone, fiefs.StateProposed
	}
	if !errors.Is(err, want) {
		t.Errorf("activating: %v, want %v", err, want)
	}
	if got := w.get(t, "fief-1").Fief.State; got != state {
		t.Errorf("the fief is %s, want it %s", got, state)
	}
}

// TestNoActivationWhileTheVoidingFails removes the passkey that approved a new fief while the
// approval can't be voided, and checks that the fief isn't activated meanwhile and that the
// approval is voided later (D-276).
func TestNoActivationWhileTheVoidingFails(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.proposeFor(t)
	w.approvesNew(t)
	remove := w.changesPasskey(t)
	w.exec(t, `CREATE FUNCTION public.zz_fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'broken'; END $$`,
		`CREATE TRIGGER zz_fail BEFORE UPDATE ON fiefs.fief FOR EACH ROW WHEN (NEW.state = 'proposed') EXECUTE FUNCTION public.zz_fail()`)
	noErr(t, "removing the passkey", remove())
	was := w.events(t, "fief-1")
	if err := w.fiefs.Activate(t.Context(), "fief-1"); !errors.Is(err, fiefsapp.ErrSignerGone) {
		t.Errorf("activating: %v, want ErrSignerGone", err)
	}
	if got := w.get(t, "fief-1").Fief.State; got != fiefs.StateApproved {
		t.Fatalf("the fief is %s, want it approved still", got)
	}
	if now := w.events(t, "fief-1"); !slices.Equal(now, was) {
		t.Errorf("the events are %q, want no more than %q", now, was)
	}
	w.exec(t, "DROP TRIGGER zz_fail ON fiefs.fief")
	w.at = w.at.Add(time.Hour)
	if failed, err := w.served.approvals.SettleEnds(t.Context()); err != nil || len(failed) > 0 {
		t.Fatalf("trying again left %d, %v", len(failed), err)
	}
	w.wantVoided(t, "fief-1", fiefs.VoidingPasskeyRemoved)
}

// TestActivationNeedsTheSignersPasskey checks which end of a passkey or of the owner's
// sessions keeps the fief it approved from being activated: a disabled passkey does, and
// signing out everywhere doesn't, unless the owner takes the approvals back with it.
func TestActivationNeedsTheSignersPasskey(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		before func(t *testing.T, w *fiefApprovalWorld)
		want   error
	}{
		"a disabled passkey": {want: fiefsapp.ErrSignerGone, before: func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			w.exec(t, "UPDATE identity.passkeys SET disabled_at = created_at")
		}},
		"an approval nobody signed here": {want: fiefsapp.ErrSignerGone, before: func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			_, err := w.fiefs.VoidApprovals(t.Context(), []fiefs.ID{"fief-1"})
			noErr(t, "voiding", err)
			noErr(t, "approving", w.fiefs.ApproveWithRules(t.Context(), "fief-1", terms(fiefs.ModeAutotrade), w.rules(t, func(*fiefs.RuleSpec) {})))
		}},
		"signed out everywhere": {before: func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			_, err := w.auth.SignOutEverywhere(t.Context(), localUI, w.session, false)
			noErr(t, "signing out", err)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			w.proposeFor(t)
			w.approvesNew(t)
			tt.before(t, w)
			if err := w.fiefs.Activate(t.Context(), "fief-1"); !errors.Is(err, tt.want) {
				t.Errorf("activating: %v, want %v", err, tt.want)
			}
		})
	}
}
