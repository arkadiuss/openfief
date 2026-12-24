package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// historySize says how many random histories there are, how many steps each has,
// and the seed of the first.
type historySize struct {
	runs, steps, seed int
}

// modelSize returns how many random histories to make, how long each is and the
// seed of the first: as many as catch an order placed again too early every time,
// unless the environment says otherwise.
// The long run:
//
//	OPENFIEF_GATEWAY_RUNS=200 OPENFIEF_GATEWAY_STEPS=200 task test:pg -- -run TestGatewayUnderRandomFaults
func modelSize(t *testing.T) historySize {
	t.Helper()
	size := historySize{runs: 24, steps: 150, seed: 1}
	for name, n := range map[string]*int{"OPENFIEF_GATEWAY_RUNS": &size.runs, "OPENFIEF_GATEWAY_STEPS": &size.steps, "OPENFIEF_GATEWAY_SEED": &size.seed} {
		if v := os.Getenv(name); v != "" {
			var err error
			*n, err = strconv.Atoi(v)
			noErr(t, name, err)
		}
	}
	return size
}

// TestGatewayUnderRandomFaults makes random histories of two fiefs' intents, the
// broker's fills and faults, outages, a broker that forgets, crashes, kills, trades
// made directly, reported, reported as ours or not, cash that comes and goes unreported,
// suspensions that fail, and the owner's settling and answers, by two replicas whose clocks
// differ, one after the other or both at once. Whatever happens the broker has at most one order for an intent,
// none is open whose intent is released, and no fief reserves more than its lease,
// or spends more, counted at the broker; no fief is active whose order was settled on the
// owner's word that no approval names, and none is suspended for cash that the account has;
// and once the faults end, the ledger and the broker agree or the fief is suspended, as is
// each that the account is short for.
func TestGatewayUnderRandomFaults(t *testing.T) {
	t.Parallel()
	size := modelSize(t)
	for run := range size.runs {
		seed := uint64(size.seed + run) //nolint:gosec // a seed is any number
		t.Run(fmt.Sprintf("seed %d", seed), func(t *testing.T) {
			t.Parallel()
			h := &history{
				gatewayFixture: newGatewayFixture(t), spent: map[fiefs.ID]kernel.Decimal{}, rng: rand.New(rand.NewPCG(seed, seed)), //nolint:gosec // a test's history is to be repeated
			}
			h.startCash(t)
			h.trading(t, "fief-1")
			h.trading(t, "fief-2")
			h.replicas = []replica{h.replica, h.newReplicaAt(t, func() time.Time { return h.clock.now().Add(skew) })}
			for range size.steps {
				h.step(t)
				h.wantBounds(t)
				h.wantNoFalseShortage(t)
				h.wantWordsNamed(t)
			}
			h.settleDown(t)
			h.wantAgreement(t)
			h.wantShortSuspended(t)
			if t.Failed() {
				t.Logf("the history:\n%s", strings.Join(h.did, "\n"))
			}
		})
	}
}

// skew is how far the second replica's clock is ahead.
const skew = 3 * time.Second

// history is one random history.
type history struct {
	*gatewayFixture

	rng      *rand.Rand
	replicas []replica
	sent     []execution.IntentID
	// delayed is how long an order has been on its way to the broker.
	delayed time.Duration
	// lagging is how long the broker's list of orders has stood still, if it does.
	lagging time.Duration
	lags    bool
	// unknown are the orders open in the ledger that the broker forgot.
	unknown []execution.IntentID
	// spent is what each fief's orders really cost at the broker, fees too, less what
	// its sales brought.
	spent map[fiefs.ID]kernel.Decimal
	// direct are the orders made at the broker directly.
	direct []execution.BrokerOrderID
	// misreports are the fills of direct trades that were reported as an order's of ours,
	// and answered is how many the owner said aren't the fief's.
	misreports, answered int
	// settled is how many orders the owner settled.
	settled int
	// besides is the cash that the ledger has besides fills, and moved what came to the
	// account at the broker since, or left it, that the ledger lacks. besidesUnits are the
	// units that it has besides fills.
	besides, moved kernel.Decimal
	besidesUnits   int64
	// shortAt is when the account last had little more than its fiefs need, or less.
	shortAt time.Time
	// unreported are the units bought directly, less those sold, that nobody reported or
	// imported.
	unreported int64
	did        []string
}

// step does one random thing.
func (h *history) step(t *testing.T) {
	t.Helper()
	steps := []struct {
		weight int
		name   string
		do     func(*testing.T)
	}{
		{25, "submit", h.submitOne},
		{25, "fill", h.fillOne},
		{30, "run", h.runOne},
		{8, "run both", h.runBoth},
		{8, "lose track", h.loseTrack},
		{2, "outage", h.outage},
		{10, "wait", h.wait},
		{15, "fault", h.breakSomething},
		{5, "cancel", h.cancelOne},
		{2, "kill", h.killAll},
		{8, "reapprove", h.reapprove},
		{3, "unreported trade", h.tradeUnreported},
		{5, "direct trade", h.tradeDirectly},
		{4, "misreported trade", h.tradeMisreported},
		{6, "answer", h.answerOne},
		{10, "settle", h.settleOne},
		{2, "cut", h.cut},
		{2, "cash leaves", h.cashLeaves},
		{2, "cash comes", h.cashComes},
		{6, "import", h.importAll},
		{4, "forget", h.forgetOne},
		{2, "failing suspension", h.settleUnsuspended},
		{2, "short behind a forgotten order", h.shortBehindOrder},
	}
	total := 0
	for i := range steps {
		total += steps[i].weight
	}
	n := h.rng.IntN(total)
	for i := range steps {
		if n -= steps[i].weight; n < 0 {
			h.did = append(h.did, steps[i].name)
			steps[i].do(t)
			return
		}
	}
}

// notef adds what the step found to the history.
func (h *history) notef(format string, args ...any) {
	h.did = append(h.did, "  "+fmt.Sprintf(format, args...))
}

// submitOne submits and routes an intent, which may be refused.
func (h *history) submitOne(t *testing.T) {
	t.Helper()
	fief := []fiefs.ID{"fief-1", "fief-2"}[h.rng.IntN(2)]
	side := []execution.Side{execution.SideBuy, execution.SideBuy, execution.SideSell}[h.rng.IntN(3)]
	id := fmt.Sprintf("intent-%d", len(h.did))
	i, err := h.replica.ledger.Submit(t.Context(), h.submission(t, fief, id, side, 1+h.rng.Int64N(20)))
	if err != nil || i.State != execution.StateReserved {
		h.notef("%s of %s: %s, %v", id, fief, i.State, err)
		return
	}
	if _, err := h.replica.ledger.Route(t.Context(), i.ID); err != nil {
		h.notef("routing: %v", err)
		return
	}
	h.notef("%s: %s %s for %s", id, side, i.Quantity, fief)
	h.sent = append(h.sent, i.ID)
}

// fillOne has the broker fill some of an open order, and report it now or late.
func (h *history) fillOne(t *testing.T) {
	t.Helper()
	open := h.broker.OpenOrders()
	if len(open) == 0 {
		return
	}
	o := &open[h.rng.IntN(len(open))]
	left := o.Remaining().Decimal().Cmp(kernel.NewDecimal(1, 0))
	n := o.Remaining()
	if left > 0 && h.rng.IntN(2) == 0 {
		n = quantity(1)
	}
	fill := h.conn.Fill
	if h.rng.IntN(4) == 0 {
		fill = h.conn.FillLate
		h.notef("late")
	}
	done, err := fill(o.Order.BrokerID, n)
	noErr(t, "filling", err)
	h.pay(t, o, &done)
	h.notef("%s: %s", o.Order.BrokerID, n)
}

// pay adds to its fief's what the fill of the broker's order really cost or brought.
func (h *history) pay(t *testing.T, o *brokertest.OrderStatus, f *execution.Fill) {
	t.Helper()
	if slices.Contains(h.direct, o.Order.BrokerID) {
		return
	}
	for _, id := range h.sent {
		for _, fief := range []fiefs.ID{"fief-1", "fief-2"} {
			if !slices.Contains(h.conn.IDs(ref(fief, string(id))), o.Order.BrokerID) {
				continue
			}
			cost := f.Cost().Amount()
			if o.Side == execution.SideSell {
				cost = cost.Neg()
			}
			h.spent[fief] = h.spent[fief].Add(cost).Add(f.Fee.Amount())
			return
		}
	}
	t.Fatalf("a fill of %s, which nobody sent", o.Order.BrokerID)
}

// runOne runs one of the replicas, whose errors are the faults'. It sends the broker no
// order while the audit log is down.
func (h *history) runOne(t *testing.T) {
	t.Helper()
	before := h.conn.Placed()
	defer func() {
		if n := h.conn.Placed() - before; n > 0 && h.sources.down == "audit" {
			t.Errorf("%d orders were sent while the audit log was down", n)
		}
	}()
	if err := h.replicas[h.rng.IntN(len(h.replicas))].gateway.Run(t.Context()); err != nil {
		h.notef("%v", err)
	}
	h.replicas[0].gatewayStore.fail()
}

// runBoth runs both replicas at the same time.
func (h *history) runBoth(t *testing.T) {
	t.Helper()
	failed := make([]error, len(h.replicas))
	var running sync.WaitGroup
	for i := range h.replicas {
		running.Go(func() { failed[i] = h.replicas[i].gateway.Run(t.Context()) })
	}
	running.Wait()
	h.notef("%v", failed)
	h.replicas[0].gatewayStore.fail()
}

// wait has time pass. An order on its way reaches the broker, and the broker's list
// shows what happened, by the time the broker port promises: within Settle of the
// end of the call, less what the clocks differ, and within Lag.
func (h *history) wait(*testing.T) {
	d := time.Duration(1+h.rng.IntN(20)) * time.Second
	if h.delayed += d; h.conn.Delayed() == 0 || h.delayed >= h.params.CallTimeout+h.params.Settle-skew {
		h.conn.Land()
		h.delayed = 0
	}
	if h.lagging += d; h.lags && h.lagging >= min(h.params.Settle, h.params.Lag)-skew {
		h.thaw()
	}
	h.clock.pass(d)
}

// thaw has the broker's lists and figures catch up.
func (h *history) thaw() {
	h.conn.ThawOrders()
	h.conn.Thaw()
	h.lags = false
}

// loseTrack places an order whose answer is lost, whether the broker took it, takes
// it later or rejected it, and has the call be over, but not yet for long.
func (h *history) loseTrack(t *testing.T) {
	t.Helper()
	h.conn.Land()
	h.delayed = 0
	faults := []brokertest.Fault{brokertest.LoseReply, brokertest.DelayRequest, brokertest.RejectLate}
	h.conn.FaultNext(faults[h.rng.IntN(len(faults))])
	h.submitOne(t)
	h.runOne(t)
	d := h.params.CallTimeout + time.Duration(h.rng.IntN(5))*time.Second
	h.delayed += d
	h.thaw()
	h.clock.pass(d)
	h.runOne(t)
	if h.rng.IntN(2) == 0 {
		return
	}
	// The next attempt's answer is lost too, and only then what became of the first
	// is told.
	h.conn.Land()
	h.conn.FaultNext(brokertest.LoseReply)
	h.clock.pass(past)
	h.runOne(t)
	h.conn.Release()
	h.runOne(t)
}

// outage has nobody run for long and the broker forget meanwhile, with every
// open order filled first or not, and what it says of them lost or late.
func (h *history) outage(t *testing.T) {
	t.Helper()
	h.conn.Land()
	if h.rng.IntN(2) == 0 {
		h.loseTrack(t)
		h.conn.Land()
		h.conn.Hold()
		open := h.broker.OpenOrders()
		for i := range open {
			fill, err := h.conn.Fill(open[i].Order.BrokerID, open[i].Remaining())
			noErr(t, "filling", err)
			h.pay(t, &open[i], &fill)
		}
	}
	h.thaw()
	h.clock.pass(time.Duration(600+h.rng.IntN(60)) * time.Second)
	h.cut(t)
}

// cut has the broker forget what is done, as it does each midnight, however lately
// that was. An order on its way reaches it later.
func (h *history) cut(*testing.T) { h.conn.Cut(h.clock.now()) }

// settleOne has the owner settle an order, open or not, rather one that the latest
// comparison found something about. It may be refused.
func (h *history) settleOne(t *testing.T) {
	t.Helper()
	of := h.sent
	latest, err := h.gatewayStore.Latest(t.Context(), gatewayAccount)
	noErr(t, "the latest comparison", err)
	if found := latest.Last.Findings; len(found) > 0 && h.rng.IntN(4) > 0 {
		of = nil
		for i := range found {
			if found[i].Intent != "" {
				of = append(of, found[i].Intent)
			}
		}
	}
	if len(of) == 0 {
		return
	}
	ids := []execution.IntentID{of[h.rng.IntN(len(of))]}
	if h.rng.IntN(2) == 0 {
		// All of them together, as they have to be when nobody can account for several.
		ids = of
	}
	before := h.ends(t)
	err = h.settle(t, ids...)
	h.notef("settling %q: %v", ids, err)
	if n := h.ends(t); n != before && refusedToSettle(err) {
		t.Errorf("%d of %q ended, though settling them was refused: %v", n-before, ids, err)
	}
	if err == nil {
		h.settled += len(ids)
	}
}

// ownersUnits is how many units the trades made directly brought, reported or not.
func (h *history) ownersUnits(t *testing.T) kernel.Quantity {
	t.Helper()
	var own kernel.Quantity
	add := func(side execution.Side, n kernel.Quantity) {
		if side == execution.SideSell {
			own = own.Sub(n)
			return
		}
		own = own.Add(n)
	}
	trades := h.broker.ManualTrades()
	for i := range trades {
		add(trades[i].Side, trades[i].Quantity)
	}
	for _, id := range h.direct {
		o, err := h.broker.Status(id)
		noErr(t, "the direct order", err)
		add(o.Side, o.Filled)
	}
	return own
}

// reapprove has the owner clear the kill and approve the fiefs again, where they
// can.
func (h *history) reapprove(t *testing.T) {
	t.Helper()
	kills, err := h.fiefs.Kills(t.Context())
	noErr(t, "listing the kills", err)
	if len(kills) > 0 {
		h.notef("clearing: %v", h.clear(t, fiefsapp.Scope{Agent: "agent-1"}, newApproval()))
	}
	for _, id := range []fiefs.ID{"fief-1", "fief-2"} {
		if r := h.get(t, id); r.Fief.State != fiefs.StateSuspended {
			continue
		}
		err := h.approveAgain(t, id)
		h.notef("%s: %v", id, err)
		if errors.Is(err, executionapp.ErrByHandNotNamed) {
			t.Errorf("approving %s again: %v, though all that was settled by hand was named", id, err)
		}
	}
}

// lag notes that the broker's lists or figures stand still from now on.
func (h *history) lag() {
	if !h.lags {
		h.lags, h.lagging = true, 0
	}
}

// breakSomething switches a fault on, or all of them off.
func (h *history) breakSomething(*testing.T) {
	faults := []func(){
		func() { h.conn.FaultNext(brokertest.LoseReply) },
		func() { h.conn.FaultNext(brokertest.LoseRequest) },
		func() { h.conn.FaultNext(brokertest.DelayRequest) },
		func() { h.conn.FaultNext(brokertest.RejectLate) },
		func() { h.conn.FreezeOrders(); h.lag() },
		func() {
			kinds := []executionapp.BrokerEventKind{executionapp.EventAccepted, executionapp.EventRejected, executionapp.EventFill, executionapp.EventCancelled}
			h.conn.Lose(kinds[h.rng.IntN(len(kinds))])
		},
		func() { h.conn.Lose() },
		func() { h.conn.Lose() },
		func() { h.conn.Deafen(true) },
		func() { h.conn.Deafen(false) },
		func() { h.conn.FaultNextCancel(brokertest.LoseReply) },
		func() { h.conn.FaultNextCancel(brokertest.LoseRequest) },
		func() { h.conn.OverReportNext(quantity(1)) },
		h.conn.Repeat, h.conn.Hold, h.conn.Release, h.conn.Land, h.conn.Disconnect, h.conn.Reconnect, h.conn.Reconnect,
		func() { h.conn.Freeze(); h.lag() },
		h.broker.RejectNext,
		func() { h.replicas[0].gatewayStore.fail("End") },
		func() { h.replicas[0].gatewayStore.fail("Booked") },
		func() { h.outbox.fails = "fief.suspend" },
		func() { h.outbox.fails = "" },
		func() { h.sources.down = "audit" },
		func() { h.sources.down = "" },
	}
	n := h.rng.IntN(len(faults))
	h.notef("fault %d", n)
	faults[n]()
}

// cancelOne cancels an intent's order, if it can.
func (h *history) cancelOne(t *testing.T) {
	t.Helper()
	if len(h.sent) == 0 {
		return
	}
	id := h.sent[h.rng.IntN(len(h.sent))]
	event := []execution.Event{execution.EventCancel, execution.EventExpire}[h.rng.IntN(2)]
	fief, err := h.gatewayStore.Fief(t.Context(), id)
	noErr(t, "finding the fief", err)
	h.notef("%s of %s: %v", event, id, h.gateway.Cancel(t.Context(), fief, id, event))
}

func (h *history) killAll(t *testing.T) {
	t.Helper()
	h.notef("%v", h.halts()["kill"](t.Context()))
}

// tradeUnreported has somebody trade at the broker directly, which the broker never
// reports.
func (h *history) tradeUnreported(t *testing.T) {
	t.Helper()
	h.unheardTrade(t, h.directSide(), 1)
}

// tradeMisreported has somebody trade at the broker directly, which the broker reports as
// a fill of an order of ours.
func (h *history) tradeMisreported(t *testing.T) {
	t.Helper()
	if len(h.sent) == 0 {
		return
	}
	p, err := h.gatewayStore.Intent(t.Context(), h.sent[h.rng.IntN(len(h.sent))])
	noErr(t, "reading the intent", err)
	h.misreports++
	id := fiefs.FillID(fmt.Sprintf("misreported-%d", h.misreports))
	h.misreported(t, ref(p.Intent.Fief, string(p.Intent.ID)), id, h.directSide(), 1)
	h.notef("%s for %s", id, p.Intent.ID)
}

// answerOne has the owner say of a kept fill that it isn't the fief's, which only a trade
// made directly is.
func (h *history) answerOne(t *testing.T) {
	t.Helper()
	fief := []fiefs.ID{"fief-1", "fief-2"}[h.rng.IntN(2)]
	kept, err := h.gatewayStore.Unresolved(t.Context(), fief)
	noErr(t, "the kept fills", err)
	if len(kept) == 0 {
		return
	}
	name := &kept[h.rng.IntN(len(kept))]
	if !strings.HasPrefix(string(name.Fill), "misreported-") {
		t.Errorf("%s is kept for %s, though the broker reported it right", name.Fill, fief)
		return
	}
	got := h.answers(t, fief, name)
	if !got.Booked || got.Repeated || got.Waits {
		t.Errorf("answering for %s: %+v, want it booked", name.Fill, got)
	}
	h.answered++
	h.notef("%s isn't %s's", name.Fill, fief)
}

// directSide returns the side of a trade made directly: a buy, or a sale if the account
// has units to sell.
func (h *history) directSide() execution.Side {
	if h.broker.Units(h.in).Sign() > 0 && h.rng.IntN(3) == 0 {
		return execution.SideSell
	}
	return execution.SideBuy
}

// tradeDirectly has somebody make an order at the broker directly, which fills at once or
// stays open for fillOne.
func (h *history) tradeDirectly(t *testing.T) {
	t.Helper()
	side, n := h.directSide(), 1+h.rng.Int64N(5)
	id, err := h.conn.Direct(h.in, side, quantity(n), zloty(t, "100"))
	h.notef("%s of %d directly: %s, %v", side, n, id, err)
	if err != nil {
		return
	}
	h.direct = append(h.direct, id)
	if h.rng.IntN(3) > 0 {
		h.brokerFills(t, id, n)
	}
}

// wantBounds fails the test if the broker has two orders for one intent or one
// open for an intent that is released, or a fief uses more than its lease, or spent
// more at the broker, whatever the ledger knows of it.
func (h *history) wantBounds(t *testing.T) {
	t.Helper()
	for _, id := range h.sent {
		for _, fief := range []fiefs.ID{"fief-1", "fief-2"} {
			if n := len(h.conn.IDs(ref(fief, string(id)))); n > 1 {
				t.Fatalf("the broker has %d orders for %s\n%s", n, id, strings.Join(h.did, "\n"))
			}
		}
	}
	h.wantHeld(t)
	for _, id := range []fiefs.ID{"fief-1", "fief-2"} {
		r := h.get(t, id)
		u := r.Fief.Budget.Usage()
		used := u.Reserved.Amount().Add(u.Cost.Amount()).Add(u.ExitReserve.Amount()).Add(u.Shortfall.Amount())
		lease := r.Fief.Budget.Lease().Amount().Amount()
		if used.Cmp(lease) > 0 {
			t.Fatalf("%s uses %s of its lease\n%s", id, used, strings.Join(h.did, "\n"))
		}
		if h.spent[id].Cmp(lease) > 0 {
			t.Fatalf("%s spent %s at the broker, past its lease\n%s", id, h.spent[id], strings.Join(h.did, "\n"))
		}
	}
}

// wantHeld fails the test if the broker has an order open whose intent is released.
func (h *history) wantHeld(t *testing.T) {
	t.Helper()
	open := h.broker.OpenOrders()
	ids := make([]execution.BrokerOrderID, 0, len(open))
	for i := range open {
		ids = append(ids, open[i].Order.BrokerID)
	}
	for _, id := range h.sent {
		p, err := h.gatewayStore.Intent(t.Context(), id)
		noErr(t, "reading the intent", err)
		of := h.conn.IDs(ref(p.Intent.Fief, string(id)))
		if p.Intent.State == execution.StateReleased && len(of) > 0 && slices.Contains(ids, of[0]) {
			t.Fatalf("%s is released while its order is open\n%s", id, strings.Join(h.did, "\n"))
		}
	}
}

// settleDown notes what the history had, and lets everything come through.
func (h *history) settleDown(t *testing.T) {
	t.Helper()
	filled := one[int](t, h.ledgerFixture, "SELECT count(*) FROM execution.fill")
	h.did = append(h.did, fmt.Sprintf("settling down, with %d orders sent, %d fills booked, %d orders settled and %d fills answered for by the owner", len(h.sent), filled, h.settled, h.answered))
	t.Log(h.did[len(h.did)-1])
	h.quieten(t)
}

// quieten ends the faults, and has the gateway run until everything has come through.
func (h *history) quieten(t *testing.T) {
	t.Helper()
	h.conn.Reconnect()
	h.conn.Land()
	h.conn.Release()
	h.conn.ClearFaults()
	h.conn.Lose()
	h.conn.Deafen(false)
	h.thaw()
	h.replicas[0].gatewayStore.fail()
	h.sources.down, h.outbox.fails = "", ""
	for range 30 {
		h.clock.pass(10 * time.Second)
		if err := h.gateway.Run(t.Context()); err != nil {
			h.notef("%v", err)
		}
	}
}

// wantAgreement fails the test unless each fief's orders are at the broker what
// they are in the ledger, or the fief is suspended, and the account's holdings
// are the fiefs' and the owner's.
func (h *history) wantAgreement(t *testing.T) {
	t.Helper()
	if err := h.gateway.Run(t.Context()); err != nil {
		t.Errorf("without faults, running: %v", err)
	}
	latest, err := h.gatewayStore.Latest(t.Context(), gatewayAccount)
	noErr(t, "the latest comparison", err)
	for i := range latest.Last.Findings {
		if f := &latest.Last.Findings[i]; f.Kind == execution.DiffUnknownOrder {
			h.unknown = append(h.unknown, f.Intent)
		}
	}
	suspended := map[fiefs.ID]bool{}
	var held kernel.Quantity
	for _, id := range []fiefs.ID{"fief-1", "fief-2"} {
		r := h.get(t, id)
		suspended[id] = r.Fief.State == fiefs.StateSuspended
		held = held.Add(r.Fief.Budget.Holdings()[h.in])
	}
	for _, id := range h.sent {
		held = held.Add(h.wantSame(t, id, suspended))
	}
	if has := h.broker.Units(h.in); !has.Equal(held.Add(h.ownersUnits(t))) {
		t.Errorf("the account holds %s units, the fiefs %s, and %s were traded directly", has, held, h.ownersUnits(t))
	}
	h.wantExact(t, latest.Last.Findings)
}

// wantExact fails the test if the account has other units or cash than its ledger and the
// comparison that found the findings says nothing of the account or of an order.
func (h *history) wantExact(t *testing.T, findings []execution.Finding) {
	t.Helper()
	for i := range findings {
		if findings[i].Kind != execution.DiffDirectOrder {
			return
		}
	}
	cash := decimal(t, one[string](t, h.ledgerFixture, `SELECT coalesce(sum(change), 0)::text FROM (
		SELECT CASE i.side WHEN 'buy' THEN -1 ELSE 1 END * f.units * f.price - f.fee FROM execution.fill f JOIN execution.intent i ON i.intent_id = f.intent_id
		UNION ALL SELECT CASE side WHEN 'buy' THEN -1 ELSE 1 END * units * price - fee FROM execution.outside_fill
		) AS booked (change)`)).Add(h.besides)
	units := h.ledgersUnits(t)
	if has := h.broker.Cash().Amount(); !has.Equal(cash) {
		t.Errorf("the account has %s of cash and its ledger %s, and nothing was found", has, cash)
	}
	if has := h.broker.Units(h.in).Decimal(); !has.Equal(units) {
		t.Errorf("the account has %s units and its ledger %s, and nothing was found", has, units)
	}
}

// ledgersUnits returns how many units the account has by its ledger.
func (h *history) ledgersUnits(t *testing.T) kernel.Decimal {
	t.Helper()
	return decimal(t, one[string](t, h.ledgerFixture, `SELECT coalesce(sum(change), 0)::text FROM (
		SELECT CASE i.side WHEN 'buy' THEN 1 ELSE -1 END * f.units FROM execution.fill f JOIN execution.intent i ON i.intent_id = f.intent_id
		UNION ALL SELECT CASE side WHEN 'buy' THEN 1 ELSE -1 END * units FROM execution.outside_fill) AS booked (change)`)).Add(kernel.NewDecimal(h.besidesUnits, 0))
}

// wantSame fails the test unless the intent's order is at the broker what it is in
// the ledger, or its fief is suspended. It returns the units the broker filled that
// were never reported, less than none for a sale.
func (h *history) wantSame(t *testing.T, id execution.IntentID, suspended map[fiefs.ID]bool) kernel.Quantity {
	t.Helper()
	p, err := h.gatewayStore.Intent(t.Context(), id)
	noErr(t, "reading the intent", err)
	if diff := h.differs(t, &p); diff != "" {
		t.Errorf("%s, of a fief suspended %t: %s", id, suspended[p.Intent.Fief], diff)
	}
	missing := h.unheard(t, &p)
	if !missing.IsZero() && !suspended[p.Intent.Fief] {
		t.Errorf("%s: %s units the broker filled were never reported, and its fief is active", id, missing)
	}
	if p.Intent.Side == execution.SideBuy {
		return missing
	}
	return kernel.Quantity{}.Sub(missing)
}

// unheard returns how many units the broker filled of the intent's order that the
// ledger doesn't have, since their events were lost.
func (h *history) unheard(t *testing.T, p *executionapp.Placed) kernel.Quantity {
	t.Helper()
	ids := h.conn.IDs(ref(p.Intent.Fief, string(p.Intent.ID)))
	if len(ids) == 0 {
		return kernel.Quantity{}
	}
	s, err := h.broker.Status(ids[0])
	noErr(t, "the broker's order", err)
	if p.Order == nil {
		return s.Filled
	}
	return s.Filled.Sub(p.Order.Filled())
}

// awaitsOwner says whether the intent's order is one only the owner can settle, of
// a suspended fief: nobody knows of it, or what the broker filled was never
// reported.
func (h *history) awaitsOwner(t *testing.T, p *executionapp.Placed) bool {
	t.Helper()
	if h.get(t, p.Intent.Fief).Fief.State != fiefs.StateSuspended {
		return false
	}
	if p.Order != nil && p.Order.Pending().Sign() > 0 {
		return true
	}
	if pl, err := h.gatewayStore.Placement(t.Context(), p.Intent.ID); err == nil && pl.State == executionapp.PlacementUnknown {
		return true
	}
	// The broker forgot it before its end was told.
	return slices.ContainsFunc(h.unknown, func(id execution.IntentID) bool { return id == p.Intent.ID })
}

// differs says how the ledger's order differs from the broker's, if it does and
// doesn't wait for the owner.
func (h *history) differs(t *testing.T, p *executionapp.Placed) string {
	t.Helper()
	if h.awaitsOwner(t, p) {
		return ""
	}
	ids := h.conn.IDs(ref(p.Intent.Fief, string(p.Intent.ID)))
	if len(ids) == 0 {
		if p.Intent.State != execution.StateReleased {
			return "the broker has no order, and the intent is " + string(p.Intent.State)
		}
		return ""
	}
	s, err := h.broker.Status(ids[0])
	if err != nil {
		return err.Error()
	}
	switch {
	case p.Order == nil:
		return "the ledger has no order"
	case !p.Order.Filled().Equal(s.Filled):
		return fmt.Sprintf("the ledger has %s filled and the broker %s", p.Order.Filled(), s.Filled)
	case p.Order.Pending().Sign() > 0:
		return "it awaits fills that never were, and its fief is active"
	case (s.State == brokertest.OrderWorking) != slices.Contains([]execution.OrderState{execution.OrderWorking, execution.OrderPartiallyFilled}, p.Order.State):
		return fmt.Sprintf("the ledger's order is %s and the broker's %s", p.Order.State, s.State)
	}
	return ""
}
