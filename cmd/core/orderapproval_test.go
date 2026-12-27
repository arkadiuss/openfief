package main

import (
	"errors"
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

// orderWorld is an owner with a passkey and a gateway over a simulated broker, with the
// approval of orders served: fief-1 is in approve-each mode, and its orders are approved on
// signatures that the gateway asks for.
type orderWorld struct {
	*gatewayFixture

	owner  *fiefApprovalWorld
	orders *orderApprovals
}

func newOrderWorld(t *testing.T) *orderWorld {
	t.Helper()
	w := &orderWorld{orders: &orderApprovals{}}
	w.owner = newFiefApprovalWorldWith(t, w.orders.kinds())
	w.gatewayFixture = newGatewayFixtureOn(t, w.owner.ledgerFixture)
	w.orders.approvals, w.orders.gateway = w.owner.served.approvals, w.gateway
	w.orders.asking = executionapp.NewOrderAsking(w.replica.ledger, &simulatedVenue{trades: []ledger.Instrument{w.in}, loc: time.UTC}, w.orders)
	w.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	w.sources.signers = w.owner.served
	w.run(t)
	return w
}

// asks has the agent send an order for 2 units and the core ask the owner for it, and
// returns the request.
func (w *orderWorld) asks(t *testing.T) fiefsapp.RequestID {
	t.Helper()
	w.submit(t, "fief-1", "buy-1", execution.SideBuy, 2)
	noErr(t, "asking", w.orders.asking.AskWaiting(t.Context()))
	return w.asked(t)
}

// asked returns the one request of an order that is open.
func (w *orderWorld) asked(t *testing.T) fiefsapp.RequestID {
	t.Helper()
	return fiefsapp.RequestID(one[string](t, w.ledgerFixture, "SELECT id FROM identity.approvals WHERE kind = 'fief.order' AND state = 'open'"))
}

// requests returns how many requests of an order there ever were.
func (w *orderWorld) requests(t *testing.T) int {
	t.Helper()
	return one[int](t, w.ledgerFixture, "SELECT count(*)::int FROM identity.approvals WHERE kind = 'fief.order'")
}

// passes lets d pass for the owner's side and the gateway.
func (w *orderWorld) passes(d time.Duration) {
	w.at = w.at.Add(d)
	w.clock.pass(d)
}

// TestApprovedOrderIsSent has the owner approve an order of an agent (D-244): the core asks
// for it once, for as long as the session it would trade in lasts, and the approval routes it
// and is used up, so that it goes to the broker at once.
func TestApprovedOrderIsSent(t *testing.T) {
	t.Parallel()
	w := newOrderWorld(t)
	id := w.asks(t)
	noErr(t, "asking again", w.orders.asking.AskWaiting(t.Context()))
	if n := w.requests(t); n != 1 {
		t.Errorf("there are %d requests, want one", n)
	}
	r := w.owner.request(t, id).Request
	content, err := approvals.Decode[approvals.Order](r.Item.Content.Bytes)
	noErr(t, "reading the content", err)
	want := approvals.Order{
		Fief: "fief-1", Agent: "agent-1", Sleeve: "sleeve-1", Thesis: w.get(t, "fief-1").Thesis, Account: "account-1", Intent: `"buy-1"`, ThesisVersion: 1,
		Side: "buy", ISIN: w.in.ISIN.String(), Symbol: approvals.Quote(w.in.Symbol), Units: "2", Limit: approvals.Amount{Amount: "100", Currency: "PLN"}, Fee: approvals.Amount{Amount: "1", Currency: "PLN"}, ExpiresAt: content.ExpiresAt,
	}
	if content != want {
		t.Errorf("the owner is shown %+v, want %+v", content, want)
	}
	if midnight := time.Date(2026, time.March, 3, 0, 0, 0, 0, time.UTC); !r.ExpiresAt.Equal(midnight) {
		t.Errorf("the request lives until %s, want %s", r.ExpiresAt, midnight)
	}
	w.owner.wantTaken(t, id)
	w.want(t, "buy-1", "routed")
	w.run(t)
	w.wantBroker(t, 1, 1)
	w.want(t, "buy-1", "routed working 0")
	noErr(t, "asking once more", w.orders.asking.AskWaiting(t.Context()))
	if n := w.requests(t); n != 1 {
		t.Errorf("there are %d requests after the approval, want one", n)
	}
}

// checkedOrder is an order that something keeps from being sent as the owner approves it:
// what broke, the rule and the reason the owner is told, and where that leaves the intent.
type checkedOrder struct {
	breaks       func(t *testing.T, w *orderWorld)
	rule, reason string
	state        string
}

func checkedOrders() map[string]checkedOrder {
	const waits = "awaiting_approval"
	return map[string]checkedOrder{
		"a rule denies it": {
			rule: string(execution.RulePriceBand), state: "released",
			breaks: func(t *testing.T, w *orderWorld) { t.Helper(); w.quoteAt(t, "200") },
		},
		"no price": {
			rule: string(execution.RulePriceBand), reason: "quote", state: waits,
			breaks: func(_ *testing.T, w *orderWorld) { w.sources.market.Quote = nil },
		},
		"the market data is down": {
			rule: "pre_trade_rules", reason: "unavailable", state: waits,
			breaks: func(_ *testing.T, w *orderWorld) { w.sources.down = "market" },
		},
		"the market data hangs": {
			rule: "pre_trade_rules", reason: "unavailable", state: waits,
			breaks: func(_ *testing.T, w *orderWorld) { w.sources.marketHangs = true },
		},
		"the account isn't reconciled": {
			rule: "pre_trade_rules", reason: "unavailable", state: waits,
			breaks: func(_ *testing.T, w *orderWorld) { w.sources.notReconciled = "fief-1" },
		},
		"a kill that is under way": {
			rule: "kill", state: waits,
			breaks: func(t *testing.T, w *orderWorld) { t.Helper(); w.owner.records(t, fiefsapp.Scope{}) },
		},
		"the fief is suspended": {
			rule: "fief_state", reason: "not_active", state: waits,
			breaks: func(t *testing.T, w *orderWorld) {
				t.Helper()
				w.byHand = true
				w.exec(t, "UPDATE fiefs.fief SET state = 'suspended', suspension = '"+string(fiefs.SuspensionReconciliation)+"'")
			},
		},
	}
}

// becomesManual has the owner lower fief-1 to manual mode.
func (w *orderWorld) becomesManual(t *testing.T) {
	t.Helper()
	w.sources.accounts[0].Connection = fiefs.ConnectionNone
	_, err := w.replica.ledger.ChangeMode(t.Context(), "fief-1", fiefs.ModeManual, "")
	noErr(t, "lowering the mode", err)
}

// withdraws has the agent withdraw its intent.
func (w *orderWorld) withdraws(t *testing.T, id execution.IntentID) {
	t.Helper()
	_, err := w.replica.ledger.Withdraw(t.Context(), id)
	noErr(t, "withdrawing", err)
}

// settles has the core end the requests whose time is up, and do what is owed for those that
// ended.
func (w *orderWorld) settles(t *testing.T) {
	t.Helper()
	_, err := w.orders.approvals.ExpireDue(t.Context())
	noErr(t, "expiring", err)
	failed, err := w.orders.approvals.SettleEnds(t.Context())
	if err != nil || len(failed) > 0 {
		t.Fatalf("settling left %d, %v", len(failed), err)
	}
}

// TestOrderIsCheckedAsItIsApproved checks that the pre-trade rules hold as the owner approves
// (D-277): a deny ends the order and the request, and while a rule can't be checked both wait.
func TestOrderIsCheckedAsItIsApproved(t *testing.T) {
	t.Parallel()
	for name, tt := range checkedOrders() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newOrderWorld(t)
			id := w.asks(t)
			tt.breaks(t, w)
			(&refusedChange{rule: tt.rule, reason: tt.reason}).want(t, w.owner, id)
			w.want(t, "buy-1", tt.state)
			noErr(t, "placing", w.gateway.PlaceOrders(t.Context()))
			w.wantBroker(t, 0, 0)
		})
	}
}

// TestMarketIsReadBeforeAnythingIsHeld checks that an approval waits for the market data
// without a lock on the fief or its kills, so that a source that is slow holds up no kill.
func TestMarketIsReadBeforeAnythingIsHeld(t *testing.T) {
	t.Parallel()
	w := newOrderWorld(t)
	id := w.asks(t)
	asked := false
	w.sources.onMarket = func() {
		asked = true
		w.exec(t, "SELECT FROM fiefs.fief FOR UPDATE NOWAIT")
		if n := one[int](t, w.ledgerFixture, "SELECT count(*)::int FROM pg_locks WHERE locktype = 'advisory' AND database = (SELECT oid FROM pg_database WHERE datname = current_database())"); n != 0 {
			t.Errorf("%d advisory locks are held while the market data is read", n)
		}
	}
	w.owner.wantTaken(t, id)
	if !asked {
		t.Error("the market data wasn't read")
	}
}

// TestOrderNotApprovedIsReleased checks what becomes of an intent whose request ends without an
// approval (D-249, D-276): a denied one is released at once, and one nobody answered as the
// session closes, or at the intent's own expiry when that comes first.
func TestOrderNotApprovedIsReleased(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		own time.Duration
		end func(t *testing.T, w *orderWorld, id identity.ApprovalID)
	}{
		"denied": {end: func(t *testing.T, w *orderWorld, id identity.ApprovalID) {
			t.Helper()
			_, err := w.owner.auth.DenyApproval(t.Context(), localUI, w.owner.session, id)
			noErr(t, "denying", err)
		}},
		"not answered": {end: func(t *testing.T, w *orderWorld, _ identity.ApprovalID) {
			t.Helper()
			w.passes(14*time.Hour - time.Second)
			w.settles(t)
			w.want(t, "buy-1", "awaiting_approval")
			w.passes(time.Second)
			w.settles(t)
		}},
		"past its own expiry": {own: time.Hour, end: func(t *testing.T, w *orderWorld, _ identity.ApprovalID) {
			t.Helper()
			w.passes(time.Hour)
			w.settles(t)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newOrderWorld(t)
			s := w.submission(t, "fief-1", "buy-1", execution.SideBuy, 2)
			if tt.own > 0 {
				s.ExpiresAt = w.at.Add(tt.own)
			}
			_, err := w.replica.ledger.Submit(t.Context(), s)
			noErr(t, "submitting", err)
			noErr(t, "asking", w.orders.asking.AskOrder(t.Context(), "buy-1"))
			tt.end(t, w, identity.ApprovalID(w.asked(t)))
			w.want(t, "buy-1", "released")
			if got := w.usage(t, "fief-1"); got != "0 0 0 0" {
				t.Errorf("usage is %s, want nothing reserved", got)
			}
		})
	}
}

// TestOrderIsAskedOnlyWhenItWaits checks which intents no approval is asked for: one the owner
// places by hand, one released, and one whose session nobody knows (D-276).
func TestOrderIsAskedOnlyWhenItWaits(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		breaks func(t *testing.T, w *orderWorld)
		want   error
	}{
		"manual mode": {want: executionapp.ErrNotAsked, breaks: func(t *testing.T, w *orderWorld) { t.Helper(); w.becomesManual(t) }},
		"withdrawn":   {want: executionapp.ErrNotAsked, breaks: func(t *testing.T, w *orderWorld) { t.Helper(); w.withdraws(t, "buy-1") }},
		"expired": {want: executionapp.ErrExpired, breaks: func(t *testing.T, w *orderWorld) {
			t.Helper()
			w.exec(t, "UPDATE execution.intent SET expires_at = submitted_at")
		}},
		"no calendar": {want: errNoCalendar, breaks: func(_ *testing.T, w *orderWorld) {
			w.orders.asking = executionapp.NewOrderAsking(w.replica.ledger, &simulatedVenue{loc: time.UTC}, w.orders)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newOrderWorld(t)
			w.submit(t, "fief-1", "buy-1", execution.SideBuy, 2)
			tt.breaks(t, w)
			if err := w.orders.asking.AskOrder(t.Context(), "buy-1"); !errors.Is(err, tt.want) {
				t.Errorf("asking: %v, want %v", err, tt.want)
			}
			if err := w.orders.asking.AskWaiting(t.Context()); errors.Is(err, errNoCalendar) != errors.Is(tt.want, errNoCalendar) {
				t.Errorf("asking for all that waits: %v", err)
			}
			if n := w.requests(t); n != 0 {
				t.Errorf("there are %d requests, want none", n)
			}
		})
	}
}

// wantVoiding checks that n events say an order ended for want of its approval, by why.
func (w *orderWorld) wantVoiding(t *testing.T, why fiefs.Voiding, n int) {
	t.Helper()
	if got := one[int](t, w.ledgerFixture, "SELECT count(*)::int FROM river.river_job WHERE args->'event'->>'Intent' = 'buy-1' AND args->'event'->>'Cause' = $1", string(why)); got != n {
		t.Errorf("%d events name %s as the cause, want %d", got, why, n)
	}
}

// TestRemovedPasskeyStopsAnUnsentOrder removes the passkey that approved an order (D-276): one
// that wasn't tried yet is withdrawn and never sent, also while the voiding still fails, and one
// that was sent stands.
func TestRemovedPasskeyStopsAnUnsentOrder(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		before func(t *testing.T, w *orderWorld)
		took   int
		state  string
	}{
		"not sent": {before: func(*testing.T, *orderWorld) {}, state: "released cancelled 0"},
		"sent":     {before: func(t *testing.T, w *orderWorld) { t.Helper(); w.run(t) }, took: 1, state: "routed working 0"},
		"while the voiding fails": {state: "released cancelled 0", before: func(t *testing.T, w *orderWorld) {
			t.Helper()
			w.orders.gateway = nil // so the voider panics
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newOrderWorld(t)
			w.owner.wantTaken(t, w.asks(t))
			tt.before(t, w)
			noErr(t, "removing the passkey", w.owner.changesPasskey(t)())
			w.run(t)
			w.wantBroker(t, tt.took, tt.took)
			w.want(t, "buy-1", tt.state)
			w.wantVoiding(t, fiefs.VoidingPasskeyRemoved, 1-tt.took)
			w.wantVoiding(t, fiefs.VoidingTakenBack, 0)
		})
	}
}

// TestRemovalWaitsForTheAttempt checks that a passkey can't go while the first attempt at the
// order it approved is being stored: the removal waits for that, and the order stands.
func TestRemovalWaitsForTheAttempt(t *testing.T) {
	t.Parallel()
	w := newOrderWorld(t)
	w.owner.wantTaken(t, w.asks(t))
	remove := w.owner.changesPasskey(t)
	removed := make(chan error, 1)
	w.gatewayStore.once("Begin", func() {
		go func() { removed <- remove() }()
		w.until(t, "SELECT count(*) > 0 FROM pg_locks WHERE NOT granted AND locktype IN ('transactionid', 'tuple')")
		if n := one[int](t, w.ledgerFixture, "SELECT count(*)::int FROM identity.passkeys"); n != 2 {
			t.Errorf("%d passkeys are left while the attempt is stored, want both", n)
		}
	})
	w.run(t)
	noErr(t, "removing the passkey", <-removed)
	w.run(t)
	w.wantBroker(t, 1, 1)
	w.want(t, "buy-1", "routed working 0")
}
