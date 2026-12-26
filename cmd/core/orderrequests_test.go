package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// waiting returns how many requests of an order of the fief wait for the owner.
func (w *orderWorld) waiting(t *testing.T, fief fiefs.ID) int {
	t.Helper()
	return one[int](t, w.ledgerFixture, "SELECT count(*)::int FROM identity.approvals WHERE kind = 'fief.order' AND state = 'open' AND convert_from(content, 'UTF8') LIKE '%\"fief\":\""+string(fief)+"\"%'")
}

// notAsked returns the fiefs the owner is told of.
func (w *orderWorld) notAsked(t *testing.T) []string {
	t.Helper()
	out, err := w.orders.FiefsNotAsked(t.Context())
	noErr(t, "looking for orders nobody was asked about", err)
	return out
}

// TestManualModeEndsTheRequest has the owner lower a fief to manual mode while they are asked
// to approve its order (D-269): the request ends and the intent waits to be placed by hand.
// Whatever still comes of the request leaves the intent alone, as the owner may have placed it.
func TestManualModeEndsTheRequest(t *testing.T) {
	t.Parallel()
	w := newOrderWorld(t)
	id := w.asks(t)
	finish := w.owner.signs(t, id)
	w.becomesManual(t)
	if state := w.owner.request(t, id).State; state != identity.ApprovalWithdrawn {
		t.Errorf("the request is %s, want it withdrawn", state)
	}
	if done, late := finish(); late == nil {
		t.Errorf("the signature from before was taken: %s", done.Approval.State)
	}
	w.passes(24 * time.Hour)
	w.settles(t)
	w.want(t, "buy-1", "awaiting_approval")
	for _, on := range []execution.Event{execution.EventDeny, execution.EventExpire} {
		noErr(t, "ending the request", w.orders.asking.EndOrder(t.Context(), "buy-1", on))
		w.want(t, "buy-1", "awaiting_approval")
	}
}

// TestDenialBeforeManualModeLeavesTheOrder has the owner deny an order, and lower the fief to
// manual mode before the core comes to release the intent.
func TestDenialBeforeManualModeLeavesTheOrder(t *testing.T) {
	t.Parallel()
	w := newOrderWorld(t)
	id := w.asks(t)
	asking := w.orders.asking
	w.orders.asking = nil // so the ender panics, and is still owed
	_, err := w.owner.auth.DenyApproval(t.Context(), localUI, w.owner.session, identity.ApprovalID(id))
	noErr(t, "denying", err)
	w.orders.asking = asking
	w.want(t, "buy-1", "awaiting_approval")
	w.becomesManual(t)
	w.passes(time.Hour)
	w.settles(t)
	w.want(t, "buy-1", "awaiting_approval")
}

// TestReleasedOrderEndsItsRequest checks that nobody is asked about an order that is no longer
// wanted, whichever way its intent was released before it was routed (D-249).
func TestReleasedOrderEndsItsRequest(t *testing.T) {
	t.Parallel()
	for name, release := range map[string]func(t *testing.T, w *orderWorld) error{
		"withdrawn": func(t *testing.T, w *orderWorld) error { t.Helper(); w.withdraws(t, "buy-1"); return nil },
		"expired": func(t *testing.T, w *orderWorld) error {
			t.Helper()
			w.exec(t, "UPDATE execution.intent SET expires_at = '"+w.at.Format(time.RFC3339)+"'")
			_, err := w.replica.ledger.Expire(t.Context(), "buy-1")
			return err //nolint:wrapcheck // the test names it
		},
		"draft only": func(t *testing.T, w *orderWorld) error {
			t.Helper()
			_, err := w.replica.ledger.ChangeMode(t.Context(), "fief-1", fiefs.ModeDraftOnly, "")
			return err //nolint:wrapcheck // the test names it
		},
		"suspended": func(t *testing.T, w *orderWorld) error {
			t.Helper()
			_, err := w.replica.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
			return err //nolint:wrapcheck // the test names it
		},
		"revoked": func(t *testing.T, w *orderWorld) error {
			t.Helper()
			_, err := w.replica.ledger.Revoke(t.Context(), "fief-1", ownerSessionID)
			return err //nolint:wrapcheck // the test names it
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newOrderWorld(t)
			id := w.asks(t)
			noErr(t, "releasing", release(t, w))
			w.want(t, "buy-1", "released")
			if state := w.owner.request(t, id).State; state != identity.ApprovalWithdrawn {
				t.Errorf("the request is %s, want it withdrawn", state)
			}
		})
	}
}

// TestWithdrawnOrdersLeaveNoRequest has an agent submit, have the owner asked and withdraw,
// again and again: no request is left that counts against what all fiefs share.
func TestWithdrawnOrdersLeaveNoRequest(t *testing.T) {
	t.Parallel()
	w := newOrderWorld(t)
	for i := range 3 {
		id := fmt.Sprintf("gone-%d", i)
		w.submit(t, "fief-1", id, execution.SideBuy, 1)
		noErr(t, "asking", w.orders.asking.AskWaiting(t.Context()))
		w.withdraws(t, execution.IntentID(id))
	}
	if n := w.waiting(t, "fief-1"); n != 0 {
		t.Errorf("%d requests are left of the orders withdrawn", n)
	}
}

// TestOneFiefLeavesRoomForTheOthers has an agent send more orders than the owner is asked
// about at once: another fief's order is put before the owner all the
// same, the first agent's next ones follow as the owner decides, and the owner is told that
// some weren't.
func TestOneFiefLeavesRoomForTheOthers(t *testing.T) {
	t.Parallel()
	w := newOrderWorld(t)
	signers := w.sources.signers
	w.sources.signers = nil // the approval a fixture opens a fief on has no passkey
	w.open(t, "fief-2", "5000", fiefs.ModeApproveEach)
	w.sources.signers = signers
	const more = 2
	for i := range executionapp.MaxAsked + more {
		w.submit(t, "fief-1", fmt.Sprintf("buy-%02d", i), execution.SideBuy, 1)
	}
	w.submit(t, "fief-2", "other", execution.SideBuy, 1)
	noErr(t, "asking", w.orders.asking.AskWaiting(t.Context()))
	if one, other := w.waiting(t, "fief-1"), w.waiting(t, "fief-2"); one != executionapp.MaxAsked || other != 1 {
		t.Errorf("the owner is asked about %d and %d orders, want %d and 1", one, other, executionapp.MaxAsked)
	}
	if told := w.notAsked(t); len(told) != 0 {
		t.Errorf("the owner is told of %v at once", told)
	}
	w.passes(2 * time.Minute)
	if told := w.notAsked(t); !slices.Equal(told, []string{"fief-1"}) {
		t.Errorf("the owner is told of %v, want fief-1", told)
	}
	for i := range more {
		w.withdraws(t, execution.IntentID(fmt.Sprintf("buy-%02d", i)))
	}
	noErr(t, "asking about the next ones", w.orders.asking.AskWaiting(t.Context()))
	if n, told := w.waiting(t, "fief-1"), w.notAsked(t); n != executionapp.MaxAsked || len(told) != 0 {
		t.Errorf("then the owner is asked about %d and told of %v, want %d and none", n, told, executionapp.MaxAsked)
	}
}

// TestOwnerIsAskedAboutTenOrdersAtMost checks that asking for one order more fails, and that
// one the owner is asked about already doesn't.
func TestOwnerIsAskedAboutTenOrdersAtMost(t *testing.T) {
	t.Parallel()
	w := newOrderWorld(t)
	id := func(i int) execution.IntentID { return execution.IntentID(fmt.Sprintf("buy-%02d", i)) }
	for i := range executionapp.MaxAsked + 1 {
		w.submit(t, "fief-1", string(id(i)), execution.SideBuy, 1)
	}
	for i := range executionapp.MaxAsked {
		noErr(t, "asking", w.orders.asking.AskOrder(t.Context(), id(i)))
	}
	if err := w.orders.asking.AskOrder(t.Context(), id(executionapp.MaxAsked)); !errors.Is(err, executionapp.ErrTooManyAsked) {
		t.Errorf("asking about one more: %v, want ErrTooManyAsked", err)
	}
	noErr(t, "asking about the last of the ten again", w.orders.asking.AskOrder(t.Context(), id(executionapp.MaxAsked-1)))
}

// closesAfter is a venue that doesn't know when it closes the first times it is asked.
type closesAfter struct {
	*simulatedVenue

	fails int
}

// NextClose fails until fails is used up.
func (c *closesAfter) NextClose(ctx context.Context, in ledger.Instrument, at time.Time) (time.Time, error) {
	if c.fails > 0 {
		c.fails--
		return time.Time{}, errNoCalendar
	}
	return c.simulatedVenue.NextClose(ctx, in, at)
}

// TestOrdersThatCantBeAskedTakeNoPlace checks that the owner is asked about an order though
// the ten before it can't be put before them.
func TestOrdersThatCantBeAskedTakeNoPlace(t *testing.T) {
	t.Parallel()
	w := newOrderWorld(t)
	for i := range executionapp.MaxAsked + 1 {
		w.submit(t, "fief-1", fmt.Sprintf("buy-%02d", i), execution.SideBuy, 1)
	}
	w.orders.asking = executionapp.NewOrderAsking(w.replica.ledger,
		&closesAfter{simulatedVenue: &simulatedVenue{trades: []ledger.Instrument{w.in}, loc: time.UTC}, fails: executionapp.MaxAsked}, w.orders)
	if err := w.orders.asking.AskWaiting(t.Context()); !errors.Is(err, errNoCalendar) {
		t.Errorf("asking: %v, want %v", err, errNoCalendar)
	}
	content, err := approvals.Decode[approvals.Order](w.owner.request(t, w.asked(t)).Request.Item.Content.Bytes)
	noErr(t, "reading the one request", err)
	if want := approvals.Quote(fmt.Sprintf("buy-%02d", executionapp.MaxAsked)); content.Intent != want {
		t.Errorf("the owner is asked about %s, want %s", content.Intent, want)
	}
}

// TestRequestThatRanOutIsntMissing checks that the owner isn't told of an order whose request
// ran out, at each step until its intent is released for it, but is when that takes too long.
func TestRequestThatRanOutIsntMissing(t *testing.T) {
	t.Parallel()
	w := newOrderWorld(t)
	w.asks(t)
	w.passes(one[time.Time](t, w.ledgerFixture, "SELECT expires_at FROM identity.approvals WHERE kind = 'fief.order'").Sub(w.at))
	told := func(when string) {
		t.Helper()
		if found := w.notAsked(t); len(found) != 0 {
			t.Errorf("%s, the owner is told of %v", when, found)
		}
	}
	told("before anything ended the request")
	_, err := w.orders.approvals.ExpireDue(t.Context())
	noErr(t, "expiring", err)
	told("before the intent is released")
	w.passes(2 * time.Minute)
	if found := w.notAsked(t); !slices.Equal(found, []string{"fief-1"}) {
		t.Errorf("while the intent isn't released, two minutes on, the owner is told of %v, want the fief", found)
	}
	w.settles(t)
	told("after it is")
	if n := one[int](t, w.ledgerFixture, "SELECT count(*)::int FROM execution.intent WHERE state = 'awaiting_approval'"); n != 0 {
		t.Errorf("%d intents still wait", n)
	}
}

// TestOwnerIsToldOfOrdersNotAsked checks that an order which couldn't be put before the owner
// doesn't wait unnoticed, whatever kept it from them, and which ones are no such order.
func TestOwnerIsToldOfOrdersNotAsked(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		breaks func(t *testing.T, w *orderWorld)
		told   []string
	}{
		"nobody asked": {told: []string{"fief-1"}, breaks: func(*testing.T, *orderWorld) {}},
		"asked": {breaks: func(t *testing.T, w *orderWorld) {
			t.Helper()
			noErr(t, "asking", w.orders.asking.AskWaiting(t.Context()))
		}},
		"no room": {told: []string{"fief-1"}, breaks: func(t *testing.T, w *orderWorld) {
			t.Helper()
			w.exec(t, `INSERT INTO identity.approvals (id, kind, subject, content_format, content, requested_at, expires_at, state)
				SELECT lpad(n::text, 16, '0'), 'fief.order', 'full-' || n, 'fief.order.v1', '{}', now(), '2099-01-01'::timestamptz, 'open' FROM generate_series(1, 100) n`)
			if err := w.orders.asking.AskWaiting(t.Context()); err == nil {
				t.Error("asking found room")
			}
		}},
		"no calendar": {told: []string{"fief-1"}, breaks: func(t *testing.T, w *orderWorld) {
			t.Helper()
			w.orders.asking = executionapp.NewOrderAsking(w.replica.ledger, &simulatedVenue{loc: time.UTC}, w.orders)
			if err := w.orders.asking.AskWaiting(t.Context()); !errors.Is(err, errNoCalendar) {
				t.Errorf("asking: %v, want %v", err, errNoCalendar)
			}
		}},
		"unreadable": {told: []string{"fief-1"}, breaks: func(t *testing.T, w *orderWorld) {
			t.Helper()
			w.exec(t, "UPDATE fiefs.fief SET reserved = reserved + 1 WHERE fief_id = 'fief-1'")
		}},
		"placed by hand": {breaks: func(t *testing.T, w *orderWorld) { t.Helper(); w.becomesManual(t) }},
		"withdrawn":      {breaks: func(t *testing.T, w *orderWorld) { t.Helper(); w.withdraws(t, "buy-1") }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newOrderWorld(t)
			w.submit(t, "fief-1", "buy-1", execution.SideBuy, 2)
			tt.breaks(t, w)
			w.passes(2 * time.Minute)
			if told := w.notAsked(t); !slices.Equal(told, tt.told) {
				t.Errorf("the owner is told of %v, want %v", told, tt.told)
			}
		})
	}
}

// TestRecordedKillKeepsEveryChangeBack records a kill that hasn't reached the fief yet, in each
// scope: no change of the fief the owner was asked about is taken any more, and none can be
// asked for (D-275).
func TestRecordedKillKeepsEveryChangeBack(t *testing.T) {
	t.Parallel()
	for name, tt := range askedChanges() {
		for _, scope := range killScopes() {
			t.Run(name+"/"+kindOf(scope), func(t *testing.T) {
				t.Parallel()
				w := newFiefApprovalWorld(t)
				tt.before(t, w)
				id, err := tt.ask(t, w)
				noErr(t, "asking", err)
				was := w.get(t, "fief-1")
				w.records(t, scope)
				(&refusedChange{rule: "kill"}).want(t, w, id)
				if now := w.get(t, "fief-1"); now.Version != was.Version {
					t.Errorf("the fief went from version %d to %d", was.Version, now.Version)
				}
				if _, err = tt.other(t, w); !errors.Is(err, fiefsapp.ErrKilled) {
					t.Errorf("asking for another: %v, want ErrKilled", err)
				}
			})
		}
	}
}

// TestOwnerSignsTheFeeSetAside checks that what an agent has set aside for the broker's fee is
// among what the owner signs, so that two orders that differ in it alone aren't one (D-244).
func TestOwnerSignsTheFeeSetAside(t *testing.T) {
	t.Parallel()
	w := newOrderWorld(t)
	for _, tt := range []struct {
		intent execution.IntentID
		most   string
	}{{"cheap", "1"}, {"dear", "500"}} {
		s := w.submission(t, "fief-1", string(tt.intent), execution.SideBuy, 2)
		s.MaxFee = zloty(t, tt.most)
		_, err := w.replica.ledger.Submit(t.Context(), s)
		noErr(t, "submitting", err)
		noErr(t, "asking", w.orders.asking.AskOrder(t.Context(), tt.intent))
		id := w.asked(t)
		content, err := approvals.Decode[approvals.Order](w.owner.request(t, id).Request.Item.Content.Bytes)
		noErr(t, "reading the content", err)
		if want := (approvals.Amount{Amount: tt.most, Currency: "PLN"}); content.Fee != want {
			t.Errorf("the owner signs a fee of %+v, want %+v", content.Fee, want)
		}
		w.owner.wantTaken(t, id)
	}
}

// TestRemovalLeavesSentOrdersAlone checks that the removal of a passkey owes nothing for the
// orders it approved that were sent, however many (D-276).
func TestRemovalLeavesSentOrdersAlone(t *testing.T) {
	t.Parallel()
	w := newOrderWorld(t)
	owed := func(sent bool) {
		t.Helper()
		found, err := w.orders.unsent(t.Context())
		noErr(t, "listing the orders not sent yet", err)
		if (len(found) == 0) != sent {
			t.Errorf("%d approved orders count as not sent, sent is %t", len(found), sent)
		}
	}
	w.owner.wantTaken(t, w.asks(t))
	owed(false)
	w.run(t)
	owed(true)
	w.orders.gateway = nil // so the voider panics, and what is owed stays
	noErr(t, "removing the passkey", w.owner.changesPasskey(t)())
	if n := one[int](t, w.ledgerFixture, "SELECT count(*)::int FROM identity.approval_ends_owed"); n != 0 {
		t.Errorf("%d ends are owed for orders that were sent", n)
	}
}
