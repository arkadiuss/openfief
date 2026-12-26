package main

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
)

// kills has the scope killed and returns the kill.
func (w *fiefApprovalWorld) kills(t *testing.T, scope fiefsapp.Scope) fiefsapp.StandingKill {
	t.Helper()
	_, err := w.ledger.Kill(t.Context(), scope, ownerSessionID)
	noErr(t, "killing", err)
	return w.newest(t, scope)
}

// asksClear has the owner ask to clear the kill k.
func (w *fiefApprovalWorld) asksClear(t *testing.T, k *fiefsapp.StandingKill) fiefsapp.RequestID {
	t.Helper()
	id, err := w.served.asking.AskKillClear(t.Context(), ownerSessionID, k.Scope, k.ID)
	noErr(t, "asking to clear", err)
	return id
}

// TestOwnerClearsAKill has the owner clear a kill of each scope (D-244, D-275): asking changes
// nothing, the approval ends the kill and the one before it, once and with its event, and the
// fief stays suspended until it is approved again. A kill of a name that no fief can have is
// cleared too.
func TestOwnerClearsAKill(t *testing.T) {
	t.Parallel()
	for name, scope := range map[string]fiefsapp.Scope{"global": {}, "sleeve": {Sleeve: "sleeve-1"}, "agent": {Agent: "agent-1"}, "a name of nobody": {Agent: "agent \u202e1\n"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			w.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			w.kills(t, scope)
			k := w.kills(t, scope)
			id := w.asksClear(t, &k)
			if again := w.asksClear(t, &k); again != id || w.newest(t, scope).ID != k.ID {
				t.Errorf("asking again is the request %s, want %s, and the kill still standing", again, id)
			}
			w.wantTaken(t, id)
			w.wantCleared(t, id)
			if got, reached := w.get(t, "fief-1").Fief.State, name != "a name of nobody"; (got == fiefs.StateSuspended) != reached {
				t.Errorf("the fief is %s, want it suspended: %v", got, reached)
			}
		})
	}
}

// wantCleared checks that no kill stands, and that the approval id cleared two.
func (w *fiefApprovalWorld) wantCleared(t *testing.T, id fiefsapp.RequestID) {
	t.Helper()
	if kills, err := w.fiefs.Kills(t.Context()); err != nil || len(kills) != 0 {
		t.Errorf("after the clear these stand: %+v, %v", kills, err)
	}
	if n := one[int](t, w.ledgerFixture, "SELECT count(*) FROM fiefs.kill_clear WHERE approval_ref = '"+string(id)+"'"); n != 2 {
		t.Errorf("%d kills are cleared on the approval, want both", n)
	}
}

// TestLaterKillOutlivesTheClear checks that a kill the owner didn't see when they were asked
// stands, whether it began before their approval or while that was being used (D-275).
func TestLaterKillOutlivesTheClear(t *testing.T) {
	t.Parallel()
	t.Run("before the approval", func(t *testing.T) {
		t.Parallel()
		w := newFiefApprovalWorld(t)
		k := w.kills(t, fiefsapp.Scope{})
		id := w.asksClear(t, &k)
		later := w.kills(t, fiefsapp.Scope{})
		(&refusedChange{rule: "changed_since"}).want(t, w, id)
		if got := w.newest(t, fiefsapp.Scope{}); got.ID != later.ID {
			t.Errorf("the kill %d stands, want %d", got.ID, later.ID)
		}
	})
	t.Run("while it is used", func(t *testing.T) {
		t.Parallel()
		w := newFiefApprovalWorld(t)
		k := w.kills(t, fiefsapp.Scope{})
		finish := w.signs(t, w.asksClear(t, &k))
		release := w.holdsCommit(t, "INSERT", "fiefs.kill_clear")
		var (
			done identityapp.FinishedApproval
			err  error
			use  sync.WaitGroup
		)
		use.Go(func() { done, err = finish() })
		w.waits(t, 1)
		// It waits for nothing the clear holds, or this would never end.
		later := w.kills(t, fiefsapp.Scope{})
		release()
		use.Wait()
		if err != nil || done.Approval.State != identity.ApprovalUsed {
			t.Errorf("clearing: %s, %v; want the approval used", done.Approval.State, err)
		}
		kills, err := w.fiefs.Kills(t.Context())
		if err != nil || !slices.EqualFunc(kills, []fiefsapp.KillID{later.ID}, func(s fiefsapp.StandingKill, id fiefsapp.KillID) bool { return s.ID == id }) {
			t.Errorf("these stand: %+v, %v; want only %d", kills, err, later.ID)
		}
	})
}

// TestOnlyAStandingKillIsAskedToClear checks that the owner is asked to clear no kill but the
// newest of its scope, and none that hasn't stopped every fief.
func TestOnlyAStandingKillIsAskedToClear(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	first := w.kills(t, fiefsapp.Scope{Agent: "agent-1"})
	second := w.kills(t, fiefsapp.Scope{Agent: "agent-1"})
	w.byHand = true // the kill that nobody finished has no entry
	unfinished, err := w.store.RecordKill(t.Context(), fiefsapp.Scope{Sleeve: "sleeve-1"})
	noErr(t, "recording a kill", err)
	const owner fiefsapp.OwnerSessionID = ownerSessionID
	for name, tt := range map[string]struct {
		owner fiefsapp.OwnerSessionID
		scope fiefsapp.Scope
		kill  fiefsapp.KillID
		want  error
	}{
		"an earlier one":            {owner, first.Scope, first.ID, fiefsapp.ErrKillChanged},
		"one of another scope":      {owner, fiefsapp.Scope{}, second.ID, fiefsapp.ErrKillChanged},
		"none":                      {owner, second.Scope, 999, fiefsapp.ErrKillChanged},
		"an agent's and a sleeve's": {owner, fiefsapp.Scope{Agent: "agent-1", Sleeve: "sleeve-1"}, second.ID, fiefsapp.ErrInvalidScope},
		"an unfinished one":         {owner, fiefsapp.Scope{Sleeve: "sleeve-1"}, unfinished, fiefsapp.ErrKillUnfinished},
		"by nobody":                 {"", second.Scope, second.ID, fiefs.ErrOwnerNeeded},
	} {
		if _, err := w.served.asking.AskKillClear(t.Context(), tt.owner, tt.scope, tt.kill); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", name, err, tt.want)
		}
	}
	if n := one[int](t, w.ledgerFixture, "SELECT count(*) FROM identity.approvals") + one[int](t, w.ledgerFixture, "SELECT count(*) FROM fiefs.kill_clear"); n != 0 {
		t.Errorf("%d requests and clears are stored, want none", n)
	}
}

// TestKillClearLosesNothing checks that what the fiefs hold of a clear and what the owner signs
// say the same.
func TestKillClearLosesNothing(t *testing.T) {
	t.Parallel()
	f := killClearFormat()
	at := time.Date(2026, time.March, 2, 10, 0, 0, 1000, time.UTC)
	seen := map[string]bool{}
	for _, c := range []fiefsapp.ClearedKill{
		{Kill: 1, Since: at},
		{Kill: 2, Since: at},
		{Kill: 1, Since: at.Add(1000)},
		{Scope: fiefsapp.Scope{Agent: "a"}, Kill: 1, Since: at},
		{Scope: fiefsapp.Scope{Sleeve: "a"}, Kill: 1, Since: at},
		{Scope: fiefsapp.Scope{Agent: "a\n"}, Kill: 1, Since: at},
	} {
		item, err := f.item(&c)
		noErr(t, "writing it", err)
		signed := f.to(&c)
		back, err := f.from(&signed)
		if err != nil || !back.Same(&c) || seen[string(item.Content.Bytes)] {
			t.Errorf("%+v comes back as %+v, %v, and is written as %s", c, back, err, item.Content.Bytes)
		}
		seen[string(item.Content.Bytes)] = true
	}
}
