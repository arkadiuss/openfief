package main

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// What the random histories do with the account's cash, and what has to be so of it and of
// what the owner settled.

// startCash has the account begin with plenty more than the fiefs' leases, with some or
// with little, so that what leaves it may leave them short.
func (h *history) startCash(t *testing.T) {
	t.Helper()
	start := []int64{100000, 20000, 12000}[h.rng.IntN(3)]
	h.besides = kernel.NewDecimal(start, 0)
	h.cashMoves(t, h.besides.Sub(kernel.NewDecimal(100000, 0)).String())
	h.imported(t, h.besides.String())
}

// cashLeaves has cash leave the account at the broker, which nobody reports: some, or more
// than its fiefs can spare.
func (h *history) cashLeaves(t *testing.T) {
	t.Helper()
	n := kernel.NewDecimal(1+h.rng.Int64N(3000), 0)
	if spare := h.spare(t); spare.Sign() > 0 && h.rng.IntN(2) == 0 {
		n = n.Add(spare)
	}
	h.move(t, n.Neg())
}

// cashComes has cash come to the account at the broker, which nobody reports. At times the
// owner buys something with it directly, which is reported, or it is imported in the middle
// of a comparison.
func (h *history) cashComes(t *testing.T) {
	t.Helper()
	units := 1 + h.rng.Int64N(60)
	h.move(t, kernel.NewDecimal(101*units+h.rng.Int64N(100), 0))
	switch h.rng.IntN(3) {
	case 0:
		h.buyDirectly(t, units)
	case 1:
		h.notef("imported once a comparison read the books")
		h.catchUp()
		all := h.ledgerHas(t)
		h.sources.onBesides = func() { h.knows(&all) }
	}
}

// buyDirectly has the owner buy units directly, which fill at once and are reported.
func (h *history) buyDirectly(t *testing.T, n int64) {
	t.Helper()
	id, err := h.conn.Direct(h.in, execution.SideBuy, quantity(n), zloty(t, "100"))
	h.notef("%d bought directly: %s, %v", n, id, err)
	if err != nil {
		return
	}
	h.direct = append(h.direct, id)
	h.brokerFills(t, id, n)
}

// move has cash come to the account, or leave it.
func (h *history) move(t *testing.T, n kernel.Decimal) {
	t.Helper()
	h.notef("%s PLN", n)
	h.cashMoves(t, n.String())
	h.moved = h.moved.Add(n)
}

// unheardTrade has somebody trade n units directly, which the broker never reports.
func (h *history) unheardTrade(t *testing.T, side execution.Side, n int64) {
	t.Helper()
	before := h.broker.Cash().Amount()
	h.ownerTrades(t, side, n)
	h.moved = h.moved.Add(h.broker.Cash().Amount().Sub(before))
	if side == execution.SideSell {
		n = -n
	}
	h.unreported += n
}

// importAll has the ledger learn of all the cash that moved, and of the trades that nobody
// reported. The owner first puts back what the account is short of, and some more.
func (h *history) importAll(t *testing.T) {
	t.Helper()
	if spare := h.spare(t); spare.Sign() < 0 {
		h.move(t, kernel.NewDecimal(h.rng.Int64N(2000), 0).Sub(spare))
	}
	h.sources.onBesides = nil
	h.catchUp()
	all := h.ledgerHas(t)
	h.knows(&all)
}

// catchUp adds to what the ledger has besides fills what it lacked.
func (h *history) catchUp() {
	h.besides, h.besidesUnits = h.besides.Add(h.moved), h.besidesUnits+h.unreported
	h.moved, h.unreported = kernel.Decimal{}, 0
}

// ledgerHas returns what the ledger has besides fills.
func (h *history) ledgerHas(t *testing.T) execution.Amounts {
	t.Helper()
	return execution.Amounts{
		Units: map[ledger.Instrument]kernel.Quantity{h.in: quantity(h.besidesUnits)},
		Cash:  map[kernel.Currency]kernel.Decimal{zloty(t, "1").Currency(): h.besides},
	}
}

// forgetOne has the broker cancel an order of ours that is open, nobody hear of it and the
// broker forget it.
func (h *history) forgetOne(t *testing.T) {
	t.Helper()
	open := h.broker.OpenOrders()
	for _, id := range h.sent {
		for _, fief := range []fiefs.ID{"fief-1", "fief-2"} {
			of := h.conn.IDs(ref(fief, string(id)))
			if len(of) == 0 || !slices.ContainsFunc(open, func(o brokertest.OrderStatus) bool { return o.Order.BrokerID == of[0] }) {
				continue
			}
			h.notef("%s", id)
			h.conn.Reconnect()
			h.conn.ClearFaults()
			h.cancelUnheard(t, fief, string(id))
			h.cut(t)
			return
		}
	}
}

// settleUnsuspended has an order be forgotten while no fief can be suspended, and the owner
// settle it as soon as one can be.
func (h *history) settleUnsuspended(t *testing.T) {
	t.Helper()
	h.outbox.fails = "fief.suspend"
	h.forgetOne(t)
	for range 20 {
		h.wait(t)
		h.runOne(t)
	}
	h.outbox.fails = ""
	h.settleOne(t)
}

// shortBehindOrder has a little more cash leave the account than its fiefs can spare, just
// after the broker forgot an order that nobody can then account for.
func (h *history) shortBehindOrder(t *testing.T) {
	t.Helper()
	h.importAll(t)
	h.quieten(t)
	for range 3 {
		h.submitOne(t)
	}
	h.runOne(t)
	h.forgetOne(t)
	h.move(t, kernel.NewDecimal(51+h.rng.Int64N(400), 0).Add(h.spare(t)).Neg())
	h.quieten(t)
	h.wantShortSuspended(t)
}

// spare returns how much more cash the account really has than its fiefs still have to
// spend, less than none when it is short. What their orders cost at the broker and nobody
// booked is theirs to spend by the ledger, so it counts as there.
func (h *history) spare(t *testing.T) kernel.Decimal {
	t.Helper()
	booked := decimal(t, one[string](t, h.ledgerFixture, `
		SELECT coalesce(sum(CASE i.side WHEN 'buy' THEN 1 ELSE -1 END * f.units * f.price + f.fee), 0)::text
		FROM execution.fill f JOIN execution.intent i ON i.intent_id = f.intent_id`))
	spare := h.broker.Cash().Amount().Sub(booked)
	for _, id := range []fiefs.ID{"fief-1", "fief-2"} {
		r := h.get(t, id)
		spare = spare.Add(h.spent[id]).Sub(r.Fief.Budget.LeftToSpend().Amount())
	}
	return spare
}

// wantNoFalseShortage fails the test if a comparison confirmed that cash is missing that
// the account has had all the time. 500 PLN are more than what fees and the units of direct
// trades that nobody reported can make look missing.
func (h *history) wantNoFalseShortage(t *testing.T) {
	t.Helper()
	if h.spare(t).Cmp(kernel.NewDecimal(500, 0)) < 0 {
		h.shortAt = h.clock.now()
		return
	}
	latest, err := h.gatewayStore.Latest(t.Context(), gatewayAccount)
	noErr(t, "the latest comparison", err)
	for i := range latest.Complete.Findings {
		f := &latest.Complete.Findings[i]
		// Its figures may be that old, and the replicas' clocks differ.
		if f.Kind == execution.DiffMissingCash && f.Confirmed && f.Since.Add(-h.params.Lag-skew).After(h.shortAt) {
			t.Fatalf("%s is suspended for cash missing since %s, and there was enough since %s\n%s", f.Fief, f.Since, h.shortAt, strings.Join(h.did, "\n"))
		}
	}
}

// wantShortSuspended fails the test if the account is short of cash and a fief that has
// some left to spend is active. A direct buy that nobody reported looks like one of a buy
// nobody knows of, and the fees of both are more than may be told apart.
func (h *history) wantShortSuspended(t *testing.T) {
	t.Helper()
	beyond := h.broker.Units(h.in).Decimal().Sub(h.ledgersUnits(t))
	looksBought := kernel.NewDecimal(50, 0)
	if beyond.Sign() > 0 {
		looksBought = looksBought.Add(beyond.Mul(kernel.NewDecimal(101, 0)))
	}
	if h.spare(t).Add(looksBought).Sign() >= 0 {
		return
	}
	for _, id := range []fiefs.ID{"fief-1", "fief-2"} {
		if r := h.get(t, id); r.Fief.State == fiefs.StateActive && r.Fief.Budget.LeftToSpend().Sign() > 0 {
			t.Errorf("the account is short by %s of what the fiefs have left to spend, and %s is active", h.spare(t).Neg(), id)
		}
	}
}

// wantWordsNamed fails the test if a fief is active though no approval names an order of
// it that was settled on the owner's word.
func (h *history) wantWordsNamed(t *testing.T) {
	t.Helper()
	for _, id := range []fiefs.ID{"fief-1", "fief-2"} {
		by, err := h.replica.ledger.ByHand(t.Context(), id)
		noErr(t, "what was settled by hand", err)
		if len(by.Orders) > 0 && h.get(t, id).Fief.State == fiefs.StateActive {
			t.Fatalf("%s is active, and no approval names %q\n%s", id, by.Orders, strings.Join(h.did, "\n"))
		}
	}
}

// ends returns how many orders ended when the owner settled them.
func (h *history) ends(t *testing.T) int {
	t.Helper()
	return one[int](t, h.ledgerFixture, `
		SELECT count(*) FROM river.river_job WHERE args->'event'->>'Kind' IN ('order.settled_by_owner', 'order.ended_by_list', 'order.settled_at_booked')`)
}

// refusedToSettle says whether settling failed since one of the orders can't be settled.
func refusedToSettle(err error) bool {
	return slices.ContainsFunc([]error{
		executionapp.ErrOrderOpen, executionapp.ErrFillMayBeMissing, executionapp.ErrSettleTogether, executionapp.ErrFillKept, execution.ErrNothingMissing,
	}, func(refused error) bool { return errors.Is(err, refused) })
}
