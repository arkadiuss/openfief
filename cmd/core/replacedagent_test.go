package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// An agent whose plugin is installed again is another agent (D-307): what the earlier install
// sent and no broker has is refused and released.

// lostAgents are what can become of the install that sent an intent, by what the fixture does.
func lostAgents() map[string]func(*testing.T, *ledgerFixture) {
	return map[string]func(*testing.T, *ledgerFixture){
		"installed again": func(_ *testing.T, f *ledgerFixture) {
			f.sources.agent = &fiefsapp.AgentInstall{UID: "uid-new", Image: "made-up/agent:1"}
		},
		"uninstalled": func(_ *testing.T, f *ledgerFixture) { f.sources.agent = &fiefsapp.AgentInstall{} },
		"installed again, and the fief leased to it": func(t *testing.T, f *ledgerFixture) {
			t.Helper()
			f.leasedAnew(t)
		},
		"nobody knows which it was": func(t *testing.T, f *ledgerFixture) {
			t.Helper()
			f.exec(t, "UPDATE execution.intent SET install_uid = 'unknown' WHERE origin = 'agent'")
		},
	}
}

// leasedAnew has the agent installed again and every fief leased to the new install.
func (f *ledgerFixture) leasedAnew(t *testing.T) {
	t.Helper()
	f.sources.agent = &fiefsapp.AgentInstall{UID: "uid-new", Image: "made-up/agent:1"}
	f.byHand = true
	f.exec(t, "ALTER TABLE fiefs.decision DISABLE TRIGGER USER", "UPDATE fiefs.decision SET agent_uid = 'uid-new' WHERE agent_uid IS NOT NULL", "ALTER TABLE fiefs.decision ENABLE TRIGGER USER")
	if got := f.sender(t, "fief-1"); got != "uid-new" {
		t.Fatalf("the fief is leased to %s, want uid-new", got)
	}
}

// placedOf reads the intent.
func (f *ledgerFixture) placedOf(t *testing.T, id execution.IntentID) *executionapp.Placed {
	t.Helper()
	p, err := executionpg.New(joined(f.pool)).Intent(t.Context(), id)
	noErr(t, "reading the intent", err)
	return &p
}

// wantReplaced fails the test unless the intent ended for its agent, with nothing left reserved in
// fief-1.
func (f *ledgerFixture) wantReplaced(t *testing.T, id string) {
	t.Helper()
	f.wantEndedBy(t, id, execution.RuleAgentReplaced)
}

// wantEndedBy is wantReplaced for an intent that ended by the rule.
func (f *ledgerFixture) wantEndedBy(t *testing.T, id string, rule execution.RuleID) {
	t.Helper()
	p := f.placedOf(t, execution.IntentID(id))
	d := p.Intent.RoutingDecision
	if p.Intent.State != execution.StateReleased || d.Outcome != execution.OutcomeDeny || len(d.Rules) != 1 || d.Rules[0] != rule {
		t.Errorf("the intent is %s on %+v, want it released on %s", p.Intent.State, d, rule)
	}
	if usage := f.usage(t, "fief-1"); usage != "0 0 0 0" {
		t.Errorf("fief-1 has %s in use, want nothing", usage)
	}
}

// TestLostAgentsOrderIsNotRouted loses the agent between its intent and the routing: the order is
// refused and its reservation released, also when the fief is leased to the new install by then.
func TestLostAgentsOrderIsNotRouted(t *testing.T) {
	t.Parallel()
	for name, lost := range lostAgents() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			f.submit(t, "fief-1", "buy-1", execution.SideBuy, 2)
			lost(t, f)
			out, err := f.ledger.Route(t.Context(), "buy-1")
			if err != nil || len(out.Released) != 1 {
				t.Errorf("routing released %v, %v; want the intent", out.Released, err)
			}
			f.wantReplaced(t, "buy-1")
		})
	}
}

// TestLostAgentsOrderIsNotApproved loses the agent while its order waits for the owner, who then
// approves it: the order is refused, its request ends, and nothing reaches the broker.
func TestLostAgentsOrderIsNotApproved(t *testing.T) {
	t.Parallel()
	for name, lost := range lostAgents() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newOrderWorld(t)
			id := w.asks(t)
			lost(t, w.ledgerFixture)
			(&refusedChange{rule: string(execution.RuleAgentReplaced)}).want(t, w.owner, id)
			w.wantReplaced(t, "buy-1")
			noErr(t, "placing", w.gateway.PlaceOrders(t.Context()))
			w.wantBroker(t, 0, 0)
		})
	}
}

// TestRoundEndsALostAgentsOrders runs a round with no market data after the agent is lost: what
// it sent ends without anybody asking for it, also what waits for the owner.
func TestRoundEndsALostAgentsOrders(t *testing.T) {
	t.Parallel()
	for name, lost := range lostAgents() {
		for _, mode := range []fiefs.Mode{fiefs.ModeAutotrade, fiefs.ModeApproveEach} {
			t.Run(name+", "+string(mode), func(t *testing.T) {
				t.Parallel()
				f := newLedgerFixture(t)
				f.open(t, "fief-1", "5000", mode)
				f.submit(t, "fief-1", "buy-1", execution.SideBuy, 2)
				lost(t, f)
				r := executionapp.NewRouter(f.ledger, func(context.Context, fiefs.ID, error) {})
				f.sources.down = "market"
				noErr(t, "a round", r.RouteWaiting(t.Context()))
				f.wantReplaced(t, "buy-1")
			})
		}
	}
}

// TestRoundEndsNothingWhileAgentsAreNotKnown runs a round while nobody can tell which agents are
// installed: what waits to be routed or for the owner waits on.
func TestRoundEndsNothingWhileAgentsAreNotKnown(t *testing.T) {
	t.Parallel()
	for mode, want := range map[fiefs.Mode]execution.State{fiefs.ModeAutotrade: execution.StateReserved, fiefs.ModeApproveEach: execution.StateAwaitingApproval} {
		t.Run(string(mode), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", mode)
			f.submit(t, "fief-1", "buy-1", execution.SideBuy, 2)
			f.sources.agent, f.sources.down = &fiefsapp.AgentInstall{}, "agents"
			err := executionapp.NewRouter(f.ledger, func(context.Context, fiefs.ID, error) {}).RouteWaiting(t.Context())
			if waits := mode == fiefs.ModeAutotrade; errors.Is(err, executionapp.ErrUnavailable) != waits || (err != nil && !waits) {
				t.Errorf("a round: %v", err)
			}
			if got := f.placedOf(t, "buy-1").Intent.State; got != want {
				t.Errorf("the intent is %s, want it %s", got, want)
			}
		})
	}
}

// TestLostAgentsOrderIsNotSent loses the agent after its order was routed and before any broker
// has it, never tried or tried without an order: it isn't sent, and what it held is released.
func TestLostAgentsOrderIsNotSent(t *testing.T) {
	t.Parallel()
	for name, lost := range lostAgents() {
		for _, tried := range []bool{false, true} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				f := newGatewayFixture(t)
				f.trading(t, "fief-1")
				id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
				if tried {
					f.placingFails(t, id, brokertest.LoseRequest)
				}
				lost(t, f.ledgerFixture)
				f.clock.pass(past)
				f.run(t)
				f.wantBroker(t, 0, 0)
				f.want(t, "buy-1", "released cancelled 0")
				if n := one[int](t, f.ledgerFixture, `
					SELECT count(*)::int FROM river.river_job WHERE args->>'action' = 'order_changed'
					AND args->'refs' @> '[{"kind": "intent", "id": "buy-1"}, {"kind": "change", "id": "cancel_requested"}, {"kind": "cause", "id": "agent_lost"}]'`); n != 1 {
					t.Errorf("%d audit entries say that the order ended for its agent, want one", n)
				}
				if usage := f.usage(t, "fief-1"); usage != "0 0 0 0" {
					t.Errorf("fief-1 has %s in use, want nothing", usage)
				}
			})
		}
	}
}

// TestOrderWaitsWhileAgentsAreNotKnown has nobody able to tell which agents are installed as a
// routed order would go: it isn't sent and isn't released, and goes once they are known.
func TestOrderWaitsWhileAgentsAreNotKnown(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.sources.down = "agents"
	if err := f.gateway.Place(t.Context(), id); !errors.Is(err, fiefsapp.ErrAgentUnknown) {
		t.Errorf("placing: %v, want ErrAgentUnknown", err)
	}
	f.wantBroker(t, 0, 0)
	f.want(t, "buy-1", "routed")
	f.sources.down = ""
	noErr(t, "placing", f.gateway.Place(t.Context(), id))
	f.wantBroker(t, 1, 1)
}

// TestLostAgentsOrderAtTheBrokerStays loses the agent once the broker has its order: the order
// stays and is booked as it fills.
func TestLostAgentsOrderAtTheBrokerStays(t *testing.T) {
	t.Parallel()
	for name, lost := range lostAgents() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			order := f.placed(t, "buy-1", execution.SideBuy, 10)
			lost(t, f.ledgerFixture)
			noErr(t, "a round", executionapp.NewRouter(f.replica.ledger, func(context.Context, fiefs.ID, error) {}).RouteWaiting(t.Context()))
			f.brokerFills(t, order, 4)
			f.run(t)
			f.wantBroker(t, 1, 1)
			f.want(t, "buy-1", "routed partially_filled 4")
		})
	}
}

// TestOwnersSaleGoesOutWithoutTheAgent has the owner sell what a suspended fief holds, with its
// agent lost before the sale is sent: no install sent it, so none is asked, and it goes out.
func TestOwnersSaleGoesOutWithoutTheAgent(t *testing.T) {
	t.Parallel()
	for name, lost := range lostAgents() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.halted(t)
			noErr(t, "selling", f.sellAll(t))
			lost(t, f.ledgerFixture)
			noErr(t, "a round", executionapp.NewRouter(f.replica.ledger, func(context.Context, fiefs.ID, error) {}).RouteWaiting(t.Context()))
			noErr(t, "placing", f.gateway.PlaceOrders(t.Context()))
			if f.openSale() == "" {
				t.Error("the owner's sale isn't at the broker")
			}
		})
	}
}

// TestLostAgentsOrderPlacedByHandStays loses the agent of a fief in manual mode after the owner
// marked one of its orders as placed: that one stays, and one they didn't place ends.
func TestLostAgentsOrderPlacedByHandStays(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 2)
	f.submit(t, "fief-1", "buy-2", execution.SideBuy, 2)
	f.mark(t, "buy-1")
	was := f.where(t, "buy-1")
	f.sources.agent = &fiefsapp.AgentInstall{UID: "uid-new", Image: "made-up/agent:1"}
	noErr(t, "a round", executionapp.NewRouter(f.ledger, func(context.Context, fiefs.ID, error) {}).RouteWaiting(t.Context()))
	if got := f.where(t, "buy-1"); got != was {
		t.Errorf("the order placed by hand is %q, want it still %q", got, was)
	}
	if got := f.where(t, "buy-2"); got != "released" {
		t.Errorf("the order that wasn't placed is %q, want it released", got)
	}
}

// TestIntentNamesItsInstall checks that an agent's intent is refused without the install that
// sent it, and that the database keeps none without, nor one for the owner's sale.
func TestIntentNamesItsInstall(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	s := f.submission(t, "fief-1", "buy-1", execution.SideBuy, 2)
	s.Install = ""
	if _, err := f.ledger.Submit(t.Context(), s); !errors.Is(err, execution.ErrInvalidIntent) {
		t.Errorf("submitting: %v, want ErrInvalidIntent", err)
	}
	f.submit(t, "fief-1", "buy-2", execution.SideBuy, 2)
	for _, set := range []string{"install_uid = NULL", "install_uid = ''", "origin = 'sell_all'"} {
		if _, err := f.pool.Exec(t.Context(), "UPDATE execution.intent SET "+set); err == nil {
			t.Errorf("the database takes an intent with %s", set)
		}
	}
}

// TestInstallsShareNoIntentIDs has two installs of an agent send an intent under one ID, one after
// the other: the second is taken as if the ID had never been used, and sent once more it is taken.
func TestInstallsShareNoIntentIDs(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	sends := func() error {
		r := f.submission(t, "fief-1", "buy-1", execution.SideBuy, 2).Request
		s, err := executionapp.FromAgent(f.sender(t, "fief-1"), &r, zloty(t, "1"), time.Time{})
		noErr(t, "the agent's intent", err)
		_, err = f.ledger.Submit(t.Context(), s)
		return err //nolint:wrapcheck // the test matches the error itself
	}
	noErr(t, "the first install's", sends())
	f.leasedAnew(t)
	noErr(t, "the second install's", sends())
	if err := sends(); !errors.Is(err, executionapp.ErrIntentExists) {
		t.Errorf("sent once more: %v, want ErrIntentExists", err)
	}
	if n := one[int](t, f, "SELECT count(DISTINCT install_uid)::int FROM execution.intent WHERE intent_id LIKE 'buy-1.%'"); n != 2 {
		t.Errorf("%d installs have an intent sent as buy-1, want two", n)
	}
	if _, err := executionapp.FromAgent("uid-new", &execution.Request{ID: "Buy 1", Fief: "fief-1"}, kernel.Money{}, time.Time{}); !errors.Is(err, execution.ErrIntentText) {
		t.Errorf("an ID that no agent may choose: %v, want ErrIntentText", err)
	}
}
