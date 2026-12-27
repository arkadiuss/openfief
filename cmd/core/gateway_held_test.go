package main

import (
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// While the ledger, the audit log or the reconciliation is unavailable or stale no new
// order goes out, what was routed waits, and every cancel is sent.

// outage is one thing that is unavailable: how it breaks and is mended, whether the
// owner's sale goes out all the same, and whether placing says that something failed.
type outage struct {
	breaks, mends func(*testing.T, *gatewayFixture)
	saleGoes      bool
	silent        bool
}

func outages() map[string]outage {
	return map[string]outage{
		"the audit log takes no entry": {
			breaks: func(_ *testing.T, f *gatewayFixture) { f.sources.down = "audit" },
			mends:  func(_ *testing.T, f *gatewayFixture) { f.sources.down = "" },
		},
		"the ledger stores no attempt": {
			breaks: func(_ *testing.T, f *gatewayFixture) { f.gatewayStore.fail("Begin") },
			mends:  func(_ *testing.T, f *gatewayFixture) { f.gatewayStore.fail() },
		},
		"the reconciliation is stale": {
			breaks: func(_ *testing.T, f *gatewayFixture) { f.clock.pass(freshFor + time.Second) },
			mends: func(t *testing.T, f *gatewayFixture) {
				t.Helper()
				_, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount)
				noErr(t, "reconciling", err)
			},
			saleGoes: true, silent: true,
		},
	}
}

// TestRoutedOrdersWaitWhileSomethingIsUnavailable has an agent's order and the owner's sale
// routed and not sent when something breaks: neither goes out, but the sale where only the
// reconciliation is stale; the agent's open order is cancelled meanwhile, and both go out
// once, afterwards.
func TestRoutedOrdersWaitWhileSomethingIsUnavailable(t *testing.T) {
	t.Parallel()
	for name, tt := range outages() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.halted(t) // with buy-2 of fief-2 open
			took := f.conn.Placed()
			f.routed(t, "fief-2", "later", execution.SideBuy, 1)
			noErr(t, "selling", f.sellAll(t))
			tt.breaks(t, f)
			for range 3 {
				if err := f.gateway.PlaceOrders(t.Context()); (err == nil) != tt.silent {
					t.Errorf("placing: %v, want an error: %t", err, !tt.silent)
				}
			}
			f.want(t, "later", "routed")
			if (f.openSale() != "") != tt.saleGoes {
				t.Errorf("the owner's sale is %q at the broker, want it there: %t", f.openSale(), tt.saleGoes)
			}
			noErr(t, "cancelling", f.gateway.Cancel(t.Context(), "fief-2", "buy-2", execution.EventCancel))
			sales := 0
			if tt.saleGoes {
				sales = 1
			}
			f.wantBroker(t, took+sales, sales)
			tt.mends(t, f)
			f.run(t)
			f.run(t)
			f.want(t, "buy-2", "released cancelled 0")
			f.want(t, "later", "routed working 0")
			f.want(t, string(f.saleID(t)), "routed working 0")
			f.wantBroker(t, took+2, 2)
		})
	}
}

// TestLostOrderWaitsForTheAuditLog has the request for an order lost, and the audit log
// down once it is clear that the broker never had it: it isn't placed again until the log
// is back, and then at once, though the broker has forgotten what was before. No attempt is
// made meanwhile, and the order isn't taken for one nobody knows of.
func TestLostOrderWaitsForTheAuditLog(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 1)
	f.placingFails(t, id, brokertest.LoseRequest)
	f.sources.down = "audit"
	for range 3 {
		f.clock.pass(past)
		if err := f.gateway.Place(t.Context(), id); !errors.Is(err, executionapp.ErrUnavailable) {
			t.Errorf("placing: %v, want ErrUnavailable", err)
		}
	}
	f.wantBroker(t, 0, 0)
	if n := one[int](t, f.ledgerFixture, "SELECT attempt FROM execution.placement"); n != 2 {
		t.Errorf("the placement is at attempt %d, want 2, which waits", n)
	}
	f.clock.pass(10 * time.Minute)
	f.conn.Cut(f.clock.now())
	f.tryFor(t, time.Minute)
	f.wantFindings(t, "")
	f.sources.down = ""
	f.run(t)
	f.wantBroker(t, 1, 1)
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
}

// TestDelayedOrderIsAdoptedNotSentTwice has the request for an order reach the broker only
// after it was clear that there is none, while the order waits, and the event that says so
// lost: the broker is asked once more before the order goes, and the one it has is adopted.
// While it can't be asked the order waits on, and still expires. One found too late for its
// expiry is adopted all the same, since it is at the broker, and cancelled there (D-306).
func TestDelayedOrderIsAdoptedNotSentTwice(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		lands, away bool
		back        bool // The broker is back by the time it expires.
		want        string
		took, open  int
	}{
		"it lands":                       {lands: true, want: "routed working 0", took: 1, open: 1},
		"it lands, and expires too late": {lands: true, away: true, want: "released cancelled 0", took: 1},
		"it lands, and is found late":    {lands: true, away: true, back: true, want: "released cancelled 0", took: 1},
		"it never lands, and expires":    {away: true, want: "released cancelled 0"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.routedUntil(t, "buy-1", 3*time.Minute)
			f.placingFails(t, "buy-1", brokertest.DelayRequest)
			f.sources.down = "audit"
			f.tryFor(t, time.Minute)
			f.wantBroker(t, 0, 0)
			f.conn.Lose(executionapp.EventAccepted)
			if tt.away {
				f.conn.Disconnect()
			}
			if tt.lands {
				f.conn.Land()
			}
			f.tryFor(t, 10*time.Second)
			f.sources.down = ""
			if tt.away {
				f.expiresAway(t, tt.back)
			}
			f.tryFor(t, time.Minute)
			f.want(t, "buy-1", tt.want)
			f.wantBroker(t, tt.took, tt.open)
			f.wantFief(t, "fief-1", fiefs.StateActive, "")
		})
	}
}

// expiresAway has buy-1, which waits, expire while the broker is away, and the broker come
// back: before the next run, or after one that ends the intent.
func (f *gatewayFixture) expiresAway(t *testing.T, back bool) {
	t.Helper()
	f.tryFor(t, 10*time.Second)
	if n := one[int](t, f.ledgerFixture, "SELECT attempt FROM execution.placement"); n != 2 {
		t.Errorf("the placement is at attempt %d, want 2, which waits", n)
	}
	f.clock.pass(2 * time.Minute)
	if !back {
		f.tryFor(t, 2*time.Second)
		f.want(t, "buy-1", "released cancelled 0")
	}
	f.conn.Reconnect()
}

// TestHeldOrderEndsWithoutBeingSent has the intent of an order that waits for the audit log
// expire, be withdrawn, or be killed, while the log is down or just as it is back, with no
// attempt at the order and with one that was lost: it is released and never sent.
func TestHeldOrderEndsWithoutBeingSent(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(*testing.T, *gatewayFixture){
		"expired": func(_ *testing.T, f *gatewayFixture) { f.clock.pass(10 * time.Minute) },
		"withdrawn": func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			noErr(t, "withdrawing", f.gateway.Cancel(t.Context(), "fief-1", "buy-1", execution.EventCancel))
		},
		"killed": func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			_, err := f.replica.ledger.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"}, ownerSessionID)
			noErr(t, "killing", err)
		},
	} {
		for when, lost := range map[string]bool{"never tried": false, "lost": true} {
			for then, back := range map[string]bool{"while it is down": false, "once it is back": true} {
				t.Run(name+", "+when+", "+then, func(t *testing.T) {
					t.Parallel()
					f := newGatewayFixture(t)
					f.trading(t, "fief-1")
					f.routedForFiveMinutes(t, lost)
					f.sources.down = "audit"
					f.tryFor(t, 30*time.Second)
					end(t, f)
					if back {
						f.sources.down = ""
					}
					f.tryFor(t, time.Minute)
					f.want(t, "buy-1", "released cancelled 0")
					f.wantBroker(t, 0, 0)
				})
			}
		}
	}
}

// routedForFiveMinutes routes buy-1 of fief-1, which expires in five minutes, and has the
// request for its order lost, or makes none.
func (f *gatewayFixture) routedForFiveMinutes(t *testing.T, lost bool) {
	t.Helper()
	f.routedUntil(t, "buy-1", 5*time.Minute)
	if lost {
		f.placingFails(t, "buy-1", brokertest.LoseRequest)
	}
}

// routedUntil routes an intent of fief-1 that expires after d.
func (f *gatewayFixture) routedUntil(t *testing.T, id execution.IntentID, d time.Duration) {
	t.Helper()
	s := f.submission(t, "fief-1", string(id), execution.SideBuy, 1)
	s.ExpiresAt = f.clock.now().Add(d)
	_, err := f.replica.ledger.Submit(t.Context(), s)
	noErr(t, "submitting", err)
	_, err = f.replica.ledger.Route(t.Context(), id)
	noErr(t, "routing", err)
}

// TestHangingAuditLogHoldsUpNoExpiry has three routed orders wait while the audit log
// answers nothing, two of them too late by now: one run ends both, whatever is in front.
func TestHangingAuditLogHoldsUpNoExpiry(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	// Enough to end both on a busy machine: a run whose time is over by then doesn't get as
	// far as asking the log.
	f.params.CallTimeout = 2 * time.Second
	f.replica = f.newReplica(t)
	f.ledgerFixture.ledger = f.replica.ledger
	f.trading(t, "fief-1")
	f.routed(t, "fief-1", "in-time", execution.SideBuy, 1)
	for _, id := range []execution.IntentID{"late-1", "late-2"} {
		f.routedUntil(t, id, time.Minute)
	}
	f.sources.auditHangs = true
	f.clock.pass(2 * time.Minute)
	if err := f.gateway.PlaceOrders(t.Context()); !errors.Is(err, executionapp.ErrUnavailable) {
		t.Errorf("placing: %v, want ErrUnavailable", err)
	}
	f.want(t, "late-1", "released cancelled 0")
	f.want(t, "late-2", "released cancelled 0")
	f.want(t, "in-time", "routed")
	f.wantBroker(t, 0, 0)
}

// TestHangingLookUpHoldsUpNoExpiry has the broker hang while an order without an answer is
// to be looked up, which is too late by now, and so are two behind it that were never tried:
// one run ends those two, since that asks nothing of the broker.
func TestHangingLookUpHoldsUpNoExpiry(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	// Enough to end both on a busy machine: a run whose time is over by then doesn't get as
	// far as asking the broker.
	f.params.CallTimeout = 2 * time.Second
	f.replica = f.newReplica(t)
	f.ledgerFixture.ledger = f.replica.ledger
	f.trading(t, "fief-1")
	f.routedUntil(t, "lost", time.Minute)
	f.placingFails(t, "lost", brokertest.LoseRequest)
	for _, id := range []execution.IntentID{"late-1", "late-2"} {
		f.routedUntil(t, id, time.Minute)
	}
	f.clock.pass(2 * time.Minute)
	f.conn.Hang()
	if err := f.gateway.PlaceOrders(t.Context()); err == nil {
		t.Error("looking an order up while the broker hangs went well")
	}
	f.conn.Resume()
	f.want(t, "lost", "routed")
	f.want(t, "late-1", "released cancelled 0")
	f.want(t, "late-2", "released cancelled 0")
}

// TestAuditLogBreaksInTheMiddleOfARun has the audit log fail, or hang, once a run has
// placed the first of three orders: neither of the others is sent.
func TestAuditLogBreaksInTheMiddleOfARun(t *testing.T) {
	t.Parallel()
	for name, breaks := range map[string]func(*ledgerSources){
		"it fails": func(s *ledgerSources) { s.down = "audit" },
		"it hangs": func(s *ledgerSources) { s.auditHangs = true },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.params.CallTimeout = time.Second
			f.replica = f.newReplica(t)
			f.ledgerFixture.ledger = f.replica.ledger
			f.trading(t, "fief-1")
			for _, id := range []string{"buy-1", "buy-2", "buy-3"} {
				f.routed(t, "fief-1", id, execution.SideBuy, 1)
			}
			asked := 0
			f.sources.onAudit = func() {
				asked++
				if asked == 2 { // Once for each order that nothing else holds.
					breaks(f.sources)
				}
			}
			if err := f.gateway.PlaceOrders(t.Context()); !errors.Is(err, executionapp.ErrUnavailable) {
				t.Errorf("placing: %v, want ErrUnavailable", err)
			}
			f.wantBroker(t, 1, 1)
			if asked != 2 {
				t.Errorf("the log was asked %d times, want 2: it is out for this run", asked)
			}
			f.sources.down, f.sources.auditHangs = "", false
			f.run(t)
			f.wantBroker(t, 3, 3)
		})
	}
}

// TestSlowAuditLogStarvesNoOrder has the audit log take more than half of a call's time to
// answer. An order that something else holds doesn't ask it, so the one behind that is
// placed in the same run; with several to place each run places one at least; and one that
// is too late ends in the first run, though it is the last.
func TestSlowAuditLogStarvesNoOrder(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.params.CallTimeout = time.Second
	f.replica = f.newReplica(t)
	f.ledgerFixture.ledger = f.replica.ledger
	f.trading(t, "fief-1")
	f.trading(t, "fief-2")
	f.routed(t, "fief-1", "a-held", execution.SideBuy, 1)
	f.routed(t, "fief-2", "b-1", execution.SideBuy, 1)
	f.routed(t, "fief-2", "b-2", execution.SideBuy, 1)
	f.routed(t, "fief-2", "b-3", execution.SideBuy, 1)
	f.routedUntil(t, "c-late", time.Minute)
	f.clock.pass(2 * time.Minute)
	f.sources.notReconciled = "fief-1"
	f.sources.auditTakes = 600 * time.Millisecond
	for run := 1; run <= 3; run++ {
		if err := f.gateway.PlaceOrders(t.Context()); err != nil && !errors.Is(err, executionapp.ErrUnavailable) {
			t.Errorf("placing: %v, want nothing but ErrUnavailable", err)
		}
		if took := f.conn.Placed(); took < run {
			t.Errorf("run %d: the broker has taken %d orders, want at least %d", run, took, run)
		}
		if run == 1 && f.conn.Placed() == 3 {
			t.Error("the first run went on for as long as the log took for every order")
		}
		f.want(t, "c-late", "released cancelled 0")
	}
	f.want(t, "a-held", "routed")
}

// TestHangingAuditLogHoldsUpNoLookUp has the answer to a request lost, and the audit log
// hang for an order in front of that one: the order the broker has is found in the same run.
func TestHangingAuditLogHoldsUpNoLookUp(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.params.CallTimeout = 2 * time.Second // Enough for the look-up on a busy machine.
	f.replica = f.newReplica(t)
	f.ledgerFixture.ledger = f.replica.ledger
	f.trading(t, "fief-1")
	f.routed(t, "fief-1", "front", execution.SideBuy, 1)
	f.clock.pass(time.Second)
	f.routed(t, "fief-1", "sent", execution.SideBuy, 1)
	f.conn.Lose(executionapp.EventAccepted)
	f.placingFails(t, "sent", brokertest.LoseReply)
	f.clock.pass(past)
	f.sources.auditHangs = true
	if err := f.gateway.PlaceOrders(t.Context()); !errors.Is(err, executionapp.ErrUnavailable) {
		t.Errorf("placing: %v, want ErrUnavailable", err)
	}
	f.want(t, "front", "routed")
	f.want(t, "sent", "routed working 0")
}

// TestExpiryNeedsNoAuditLog has an order expire that never went, and one whose request was
// lost and which waited: neither has the audit log asked.
func TestExpiryNeedsNoAuditLog(t *testing.T) {
	t.Parallel()
	for name, lost := range map[string]bool{"never sent": false, "lost": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.routedUntil(t, "buy-1", time.Minute)
			if lost {
				f.placingFails(t, "buy-1", brokertest.LoseRequest)
			}
			f.sources.down = "audit"
			f.tryFor(t, 30*time.Second)
			f.clock.pass(time.Minute)
			f.sources.down = ""
			f.sources.onAudit = func() { t.Error("the audit log is asked") }
			f.run(t)
			f.run(t)
			f.want(t, "buy-1", "released cancelled 0")
			f.wantBroker(t, 0, 0)
		})
	}
}

// ledgerDown are the ways in which the ledger can't say what an intent's order is.
func ledgerDown() map[string]func(*testing.T, *gatewayFixture) {
	return map[string]func(*testing.T, *gatewayFixture){
		"the database is gone": func(_ *testing.T, f *gatewayFixture) { f.closePools() },
		"every connection is taken": func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			for range f.pool.Config().MaxConns {
				conn, err := f.pool.Acquire(t.Context())
				noErr(t, "taking a connection", err)
				t.Cleanup(conn.Release)
			}
		},
		"the intents can't be read": func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			f.exec(t, "ALTER TABLE execution.intent RENAME TO gone")
		},
	}
}

// TestCancelGoesOutWithoutTheLedger has an agent withdraw its order and the owner cancel
// their sale while the ledger can't say what either is: the broker cancels that order and
// no other, and the caller is told what failed. Neither ends what is the other's.
func TestCancelGoesOutWithoutTheLedger(t *testing.T) {
	t.Parallel()
	for name, breaks := range ledgerDown() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.halted(t)
			noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-2", "other", execution.SideBuy, 1)))
			f.saleOpen(t)
			id, buy, sale := f.saleID(t), f.onlyOrder(t, ref("fief-2", "buy-2")), f.openSale()
			breaks(t, f)
			f.byHand = true // the database stays broken
			for _, tt := range []struct {
				what string
				do   func() error
				open int
				gone execution.BrokerOrderID
			}{
				{"withdrawing the owner's sale", func() error { return f.gateway.Cancel(t.Context(), "fief-1", id, execution.EventCancel) }, 3, ""},
				{"cancelling an agent's order as a sale", func() error { return f.gateway.CancelSale(t.Context(), openSaleOf("fief-2", "buy-2"), ownerSessionID) }, 3, ""},
				{"withdrawing", func() error { return f.gateway.Cancel(t.Context(), "fief-2", "buy-2", execution.EventCancel) }, 2, buy},
				{"cancelling the sale", func() error { return f.gateway.CancelSale(t.Context(), openSaleOf("fief-1", id), ownerSessionID) }, 1, sale},
			} {
				if err := tt.do(); err == nil {
					t.Errorf("%s says nothing of what failed", tt.what)
				}
				f.wantBroker(t, f.conn.Placed(), tt.open)
				f.wantCancelled(t, tt.gone)
			}
		})
	}
}

// TestCancelIsKeptUntilTheLedgerAnswers has an agent withdraw an intent, and the owner
// cancel their sale, while the ledger can't be read and the broker lists no order of it:
// one is on its way, or none was ever sent. The caller is told so, and the order is
// cancelled once it is there, or never placed, though nobody asks again. A cancel the
// ledger then refuses is forgotten.
func TestCancelIsKeptUntilTheLedgerAnswers(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		sent, landsFirst, sale bool
	}{
		"never sent":                           {},
		"it lands once the ledger is back":     {sent: true},
		"it lands before":                      {sent: true, landsFirst: true},
		"a sale never sent":                    {sale: true},
		"a sale lands before the ledger is up": {sent: true, landsFirst: true, sale: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.halted(t)
			cancel, id := f.toCancel(t, tt.sale)
			if tt.sent {
				f.conn.FaultNext(brokertest.DelayRequest)
				if err := f.gateway.Place(t.Context(), id); !errors.Is(err, brokertest.ErrLost) {
					t.Fatalf("placing: %v, want the lost answer", err)
				}
			}
			f.exec(t, "ALTER TABLE execution.intent RENAME TO gone")
			if err := cancel(); !errors.Is(err, executionapp.ErrOrderNotListed) {
				t.Errorf("cancelling: %v, want ErrOrderNotListed", err)
			}
			if tt.landsFirst {
				f.conn.Land()
				f.tryFor(t, 4*time.Second)
				f.wantBroker(t, f.conn.Placed(), 1) // buy-2 of fief-2 alone
			}
			f.exec(t, "ALTER TABLE execution.gone RENAME TO intent")
			f.tryFor(t, 4*time.Second)
			f.conn.Land()
			f.clock.pass(past)
			f.tryFor(t, 30*time.Second)
			f.want(t, string(id), "released cancelled 0")
			f.wantBroker(t, f.conn.Placed(), 1)
		})
	}
}

// toCancel routes an agent's intent of fief-2, or has the owner sell what fief-1 holds, and
// returns the intent and its cancel.
func (f *gatewayFixture) toCancel(t *testing.T, sale bool) (func() error, execution.IntentID) {
	t.Helper()
	if !sale {
		id := f.routed(t, "fief-2", "later", execution.SideBuy, 1)
		return func() error { return f.gateway.Cancel(t.Context(), "fief-2", id, execution.EventCancel) }, id
	}
	noErr(t, "selling", f.sellAll(t))
	id := f.saleID(t)
	return func() error { return f.gateway.CancelSale(t.Context(), openSaleOf("fief-1", id), ownerSessionID) }, id
}

// TestRefusedCancelIsForgotten has an agent withdraw the owner's sale while the ledger
// can't be read: once it can, it refuses that, and the sale stays open.
func TestRefusedCancelIsForgotten(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.halted(t)
	f.saleOpen(t)
	id := f.saleID(t)
	f.exec(t, "ALTER TABLE execution.intent RENAME TO gone")
	if err := f.gateway.Cancel(t.Context(), "fief-1", id, execution.EventCancel); !errors.Is(err, executionapp.ErrOrderNotListed) {
		t.Errorf("withdrawing the sale: %v, want ErrOrderNotListed", err)
	}
	f.exec(t, "ALTER TABLE execution.gone RENAME TO intent")
	if err := f.gateway.Run(t.Context()); !errors.Is(err, executionapp.ErrOwnersSale) {
		t.Errorf("the next run: %v, want ErrOwnersSale", err)
	}
	f.run(t)
	if f.openSale() == "" {
		t.Error("the owner's sale is cancelled")
	}
}

// wantCancelled checks that the broker has cancelled the order, unless id is empty.
func (f *gatewayFixture) wantCancelled(t *testing.T, id execution.BrokerOrderID) {
	t.Helper()
	if id == "" {
		return
	}
	if s, err := f.broker.Status(id); err != nil || s.State != brokertest.OrderCancelled {
		t.Errorf("order %s is %s, %v, want it cancelled", id, s.State, err)
	}
}

// openSaleOf names the sale by its intent, as a kill lists it.
func openSaleOf(fief fiefs.ID, id execution.IntentID) *executionapp.OpenSale {
	return &executionapp.OpenSale{OpenOrder: executionapp.OpenOrder{Intent: id}, Fief: fief}
}

// TestCancelNamesTheIntentsOwnFief refuses the cancel of an intent under another fief.
func TestCancelNamesTheIntentsOwnFief(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 1)
	if err := f.gateway.Cancel(t.Context(), "fief-2", "buy-1", execution.EventCancel); !errors.Is(err, executionapp.ErrUnknownIntent) {
		t.Errorf("cancelling under another fief: %v, want ErrUnknownIntent", err)
	}
	f.wantBroker(t, 1, 1)
}
