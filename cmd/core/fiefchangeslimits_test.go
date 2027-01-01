package main

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
	"github.com/arkadiuss/openfief/internal/views/app/fiefchange"
)

// sellsInPart buys 10 units for fief-1 and sells them all at 150 PLN, of which one unit fills for a fee
// of 1 PLN: all that was kept for the fees of selling the ten. The rest of the sale is cancelled.
func (w *fiefApprovalWorld) sellsInPart(t *testing.T) {
	t.Helper()
	w.buy(t, "fief-1", "buy-1", 10)
	s := w.submission(t, "fief-1", "sell-1", execution.SideSell, 10)
	s.Request.Limit = zloty(t, "105")
	i, err := w.ledger.Submit(t.Context(), s)
	noErr(t, "submitting the sale", err)
	_, err = w.ledger.Route(t.Context(), i.ID)
	noErr(t, "routing the sale", err)
	_, err = w.ledger.Accept(t.Context(), i.ID, orderOf(&i))
	noErr(t, "accepting the sale", err)
	fill := w.fillOf(t, "exec-sell-1", 1)
	fill.Price = zloty(t, "150")
	_, err = w.fill(t, i.ID, fill)
	noErr(t, "filling the sale in part", err)
	w.confirm(t, i.ID, 1)
	_, err = w.ledger.Settle(t.Context(), i.ID)
	noErr(t, "settling the sale", err)
}

// wantShownToLack checks what the pages show fief-1 to lack of its exit-fee reserve, and that it lost
// nothing.
func (w *fiefApprovalWorld) wantShownToLack(t *testing.T, want string) {
	t.Helper()
	r := w.get(t, "fief-1")
	shown, lacks := fiefView(&r), zloty(t, "0")
	if shown.ExitLacks != nil {
		lacks = *shown.ExitLacks
	}
	if !lacks.Equal(zloty(t, want)) || shown.Usage.Shortfall.Sign() != 0 {
		t.Errorf("the fief is shown to lack %s and to have lost %s, want %s and nothing", lacks.Amount(), shown.Usage.Shortfall.Amount(), want)
	}
}

// TestAFiefThatOnlyLacksItsExitReserveGoesOn approves a fief again whose gain made up for its fees, while
// what it keeps for the fees of selling is short: the owner sees it, signs that it is put back, and the
// fief goes on.
func TestAFiefThatOnlyLacksItsExitReserveGoesOn(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	w.wantShownToLack(t, "0")
	w.sellsInPart(t)
	suspends(fiefs.SuspensionKill)(t, w)
	w.wantShownToLack(t, "0.9")
	for _, restore := range []bool{false, true} {
		id, err := w.changes().AskReapproval(t.Context(), string(ownerSessionID), "fief-1", &views.FiefReapproval{Mode: string(fiefs.ModeApproveEach), DrawdownLimit: kernel.NewDecimal(30, 0), Restore: restore})
		noErr(t, "asking for the re-approval", err)
		if signed := w.signedAgain(t, fiefsapp.RequestID(id)); signed.TopUp != nil || !signed.RestoreExitReserve {
			t.Errorf("the owner signs the top-up %+v and restoring %t, want only that", signed.TopUp, signed.RestoreExitReserve)
		}
		if restore {
			w.wantTaken(t, fiefsapp.RequestID(id))
		}
	}
	w.wantShownToLack(t, "0")
	if s := w.get(t, "fief-1").Fief.State; s != fiefs.StateActive {
		t.Errorf("the fief is %s, want it active", s)
	}
}

// TestWithoutAValueOnlyANarrowerLimitAndTheLeaseWait changes a fief whose value nobody can say: a narrower
// limit and another lease need it, and nothing is kept of them, while everything else changes.
func TestWithoutAValueOnlyANarrowerLimitAndTheLeaseWait(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	w.compoundsTo(t, "9000")
	w.sources.down = "value"
	compounds := func(ceiling string, limit int64) *views.FiefSettings {
		return &views.FiefSettings{Gains: string(fiefs.GainsCompound), Ceiling: zloty(t, ceiling), DrawdownLimit: kernel.NewDecimal(limit, 0)}
	}
	c, by, ctx := w.changes(), string(ownerSessionID), t.Context()
	_, err := c.ChangeSettings(ctx, by, "fief-1", compounds("9000", 20), compounds("9000", 15))
	wantRefusedBy(t, "a narrower limit", err, "fief_value")
	got, err := c.ChangeSettings(ctx, by, "fief-1", compounds("9000", 20), compounds("8000", 20))
	w.wantHolds(t, "a lower ceiling", got, err)
	got, err = c.ChangeSettings(ctx, by, "fief-1", compounds("8000", 20), sweeps(20))
	w.wantHolds(t, "sweeping", got, err)
	got, err = c.ChangeSettings(ctx, by, "fief-1", sweeps(20), sweeps(30))
	w.wantAsked(t, "a wider limit", got, err)
	got, err = c.ChangeMode(ctx, by, "fief-1", string(fiefs.ModeAutotrade))
	w.wantAsked(t, "a more autonomous mode", got, err)
	got, err = c.ChangeMode(ctx, by, "fief-1", string(fiefs.ModeDraftOnly))
	w.wantHolds(t, "a less autonomous mode", got, err)
	got, err = c.ChangeRules(ctx, by, "fief-1", 1, w.asked(t, func(r *views.FiefRules) { r.MaxOrders = 500 }))
	w.wantAsked(t, "looser rules", got, err)
	got, err = c.ChangeRules(ctx, by, "fief-1", 1, w.asked(t, func(r *views.FiefRules) { r.MaxOrders = 5 }))
	w.wantHolds(t, "tighter rules", got, err)
	for _, lease := range []string{"6000", "4000"} {
		_, err = c.ChangeLease(ctx, by, "fief-1", zloty(t, lease))
		wantRefusedBy(t, "another lease", err, "fief_value")
	}
	if limit := w.get(t, "fief-1").Fief.DrawdownLimit; !limit.Equal(kernel.NewDecimal(20, 0)) {
		t.Errorf("the limit is %s, want the 20 it had", limit)
	}
}

// TestTooManyRequestsAreNoFailure asks for as many leases of one fief as an hour may have, and then for
// as many as may wait: each limit is refused as itself.
func TestTooManyRequestsAreNoFailure(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	c, by := w.changes(), string(ownerSessionID)
	for n := range identityapp.DefaultMaxPerHour {
		_, err := c.ChangeLease(t.Context(), by, "fief-1", zloty(t, strconv.Itoa(4000+n)))
		noErr(t, "asking for a lease", err)
	}
	if _, err := c.ChangeLease(t.Context(), by, "fief-1", zloty(t, "3000")); !errors.Is(err, fiefchange.ErrAskedTooOften) || errors.Is(err, fiefchange.ErrTooManyWait) {
		t.Errorf("one more within the hour: %v, want %v", err, fiefchange.ErrAskedTooOften)
	}

	const kind = approvals.KindLeaseChange
	w = newFiefApprovalWorldWith(t, identityapp.ApprovalKinds{kind: {Lifetime: fiefApprovalLifetime, MaxContent: approvals.MaxContent, MaxPending: 1}})
	c = w.changes()
	w.open(t, "fief-1", "2000", fiefs.ModeApproveEach)
	w.open(t, "fief-2", "2000", fiefs.ModeApproveEach)
	_, err := c.ChangeLease(t.Context(), by, "fief-1", zloty(t, "1000"))
	noErr(t, "asking for the one that may wait", err)
	if _, err = c.ChangeLease(t.Context(), by, "fief-2", zloty(t, "1000")); !errors.Is(err, fiefchange.ErrTooManyWait) {
		t.Errorf("one more than may wait: %v, want %v", err, fiefchange.ErrTooManyWait)
	}
}

// TestAWaitingOrderIsNoFailure reads execution's refusal to leave a mode while an order waits.
func TestAWaitingOrderIsNoFailure(t *testing.T) {
	t.Parallel()
	err := changeRefused(fmt.Errorf("lowering the mode: %w", execution.ErrIntentWaits))
	wantRefusedBy(t, "a mode with an order that waits", err, "waiting_intents")
	if by, ok := errors.AsType[*fiefchange.RefusedError](err); !ok || by.Later == "" {
		t.Errorf("the refusal is %+v, want that it may pass later", by)
	}
}
