package main

import (
	"errors"
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	attentionpg "github.com/arkadiuss/openfief/internal/attention/postgres"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefview"
)

// What a fief's page says of what waits for the owner, and of what the fief is worth.

// wantWaiting checks what else of the fief waits for the owner. Whether the core trades on its
// account is for TestAnOrderWithoutAConnectionWaitsAtTheBroker.
func wantWaiting(t *testing.T, pages *fiefPages, fief string, want *views.FiefWaiting) {
	t.Helper()
	got, err := pages.Waiting(t.Context(), fief)
	noErr(t, "reading what waits", err)
	got.Connected = want.Connected
	if diff := cmp.Diff(*want, got, asViews()); diff != "" {
		t.Errorf("what of %s waits (-want +got):\n%s", fief, diff)
	}
}

// orderOn returns the fief's order id as its page has it.
func orderOn(t *testing.T, pages *fiefPages, fief, id string) *views.FiefOrder {
	t.Helper()
	got, err := pages.Orders(t.Context(), fief, false, "", 10)
	noErr(t, "reading the orders", err)
	for i := range got {
		if got[i].ID == id {
			return &got[i]
		}
	}
	t.Fatalf("%s has no order %s", fief, id)
	return nil
}

// TestAKeptFillWaitsOnItsFiefsPage keeps a fill for each thing that can be wrong with its report:
// the page has it with its reason until the owner has answered, and no other fief's page does.
func TestAKeptFillWaitsOnItsFiefsPage(t *testing.T) {
	t.Parallel()
	for name, tt := range answeredFills(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			order, fill := tt.wrong(t, f)
			f.open(t, "fief-2", "1000", fiefs.ModeAutotrade)
			wantWaiting(t, f.pages(), "fief-1", &views.FiefWaiting{KeptFills: []views.FiefKeptFill{{
				ID: string(fill.ID), Reason: string(tt.why), Order: "buy-2", OtherAccount: order.Account == "account-2",
				Said: &views.FiefSaid{Side: string(order.Side), Instrument: order.Instrument, Quantity: fill.Quantity, Price: fill.Price, Fee: fill.Fee, At: fill.At},
			}}})
			wantWaiting(t, f.pages(), "fief-2", &views.FiefWaiting{})
			f.answers(t, "fief-1", f.keptFor(t, "fief-1"))
			wantWaiting(t, f.pages(), "fief-1", &views.FiefWaiting{})
		})
	}
	if _, err := newLedgerFixture(t).pages().Waiting(t.Context(), "fief-9"); !errors.Is(err, fiefview.ErrUnknownFief) {
		t.Errorf("a fief there isn't: %v, want ErrUnknownFief", err)
	}
}

// TestAFillThatWaitsForARepairIsSaid damages the fief's own rows under a fill: its page can't show
// the budget and still says that the fill waits, and that only a repair ends that.
func TestAFillThatWaitsForARepairIsSaid(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	order := f.openWithOrder(t)
	f.exec(t, "UPDATE fiefs.fief SET reserved = reserved + 1 WHERE fief_id = 'fief-1'")
	got, err := f.ledger.Fill(t.Context(), "buy-1", order, f.fillOf(t, "exec-late", 1))
	noErr(t, "filling", err)
	if got.Unbooked != executionapp.WhyUnreadable {
		t.Fatalf("the fill is kept as %q, want unreadable", got.Unbooked)
	}
	waits, err := f.pages().Waiting(t.Context(), "fief-1")
	noErr(t, "reading what waits", err)
	if len(waits.KeptFills) != 1 || waits.KeptFills[0].Reason != "unreadable" || !waits.KeptFills[0].AwaitsRepair || waits.KeptFills[0].ID != "exec-late" {
		t.Errorf("the kept fills are %+v, want the one that awaits a repair", waits.KeptFills)
	}
}

// TestAKeptFillWithoutAReportAwaitsARepair keeps a fill whose report's currency there is none of:
// nobody can answer for what nobody can read.
func TestAKeptFillWithoutAReportAwaitsARepair(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	kept := answeredFills(t)["no time"]
	_, fill := kept.wrong(t, f)
	f.exec(t,
		"ALTER TABLE execution.unbooked_fill DISABLE TRIGGER USER",
		"UPDATE execution.unbooked_fill SET price = repeat('9', 500)::numeric",
		"ALTER TABLE execution.unbooked_fill ENABLE TRIGGER USER",
	)
	wantWaiting(t, f.pages(), "fief-1", &views.FiefWaiting{KeptFills: []views.FiefKeptFill{{ID: string(fill.ID), Order: "buy-2", AwaitsRepair: true}}})
}

// TestAnOrderWithoutAConnectionWaitsAtTheBroker leaves an order at the broker and one whose sending
// nobody answered yet, and takes the core's connection to their account away: both wait on the
// fief's page, as many as the attention item orders-unwatched counts.
func TestAnOrderWithoutAConnectionWaitsAtTheBroker(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.trading(t, "fief-2")
	f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.run(t)
	sent := f.routed(t, "fief-1", "buy-2", execution.SideBuy, 1)
	f.conn.FaultNext(brokertest.LoseRequest)
	if err := f.gateway.Place(t.Context(), sent); !errors.Is(err, brokertest.ErrLost) {
		t.Fatalf("placing: %v, want ErrLost", err)
	}
	f.submit(t, "fief-1", "buy-3", execution.SideBuy, 1) // not sent
	wantUnwatched := func(fief string, connections tradingConnections, connected bool, want ...string) {
		t.Helper()
		pages := f.pages()
		pages.connections = connections
		got, err := pages.Waiting(t.Context(), fief)
		noErr(t, "reading what waits", err)
		ids := make([]string, 0, len(got.Unwatched))
		for i := range got.Unwatched {
			ids = append(ids, got.Unwatched[i].ID)
		}
		if !slices.Equal(ids, want) || got.Connected != connected {
			t.Errorf("%s with %v: connected %t and unwatched %v, want %t and %v", fief, connections.accounts(), got.Connected, ids, connected, want)
		}
	}
	wantUnwatched("fief-1", tradingConnections{{account: "account-1"}}, true)
	wantUnwatched("fief-1", tradingConnections{{account: "account-2"}}, false, "buy-1", "buy-2")
	wantUnwatched("fief-1", nil, false, "buy-1", "buy-2")
	wantUnwatched("fief-2", nil, false)
	open, err := executionpg.New(joined(f.pool)).OpenOrdersByAccount(t.Context())
	noErr(t, "counting the open orders", err)
	if diff := cmp.Diff([]executionapp.OpenAt{{Account: "account-1", Orders: 2}}, open); diff != "" {
		t.Errorf("what orders-unwatched counts (-want +got):\n%s", diff)
	}
}

// TestAnOrderByHandIsTheOwnersToWatch marks an order as placed by hand, and has a part of it filled: no connection ever watches
// it, and the page doesn't tell the owner to cancel it.
func TestAnOrderByHandIsTheOwnersToWatch(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.mark(t, "buy-1")
	wantWaiting(t, f.byHand(), "fief-1", &views.FiefWaiting{})
	f.bought(t, "7", 3, 10, "1000")
	f.match(t)
	// No use case books a part of one yet.
	f.exec(t, "UPDATE execution.broker_order SET state = 'partially_filled' WHERE intent_id = 'buy-1'")
	wantWaiting(t, f.byHand(), "fief-1", &views.FiefWaiting{})
	f.exec(t, "UPDATE execution.broker_order SET state = 'committed' WHERE intent_id = 'buy-1'")
}

// TestAFiefThatCantBeReadHasItsKills damages a fief under each kind of kill: one of everything is
// over it, one of an agent or a sleeve may be, and none is over a fief that is closed.
func TestAFiefThatCantBeReadHasItsKills(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "1000", fiefs.ModeAutotrade)
	for _, s := range []fiefsapp.Scope{{}, {Agent: "agent-7"}, {Sleeve: "sleeve-7"}} {
		_, err := ownerKills(t.Context(), f.ledger, s)
		noErr(t, "killing", err)
	}
	f.exec(t, "UPDATE fiefs.fief SET reserved = reserved + 1 WHERE fief_id = 'fief-1'")
	got, err := f.pages().Fief(t.Context(), "fief-1")
	noErr(t, "reading the page", err)
	if !got.Unreadable || got.State != "suspended" || len(got.Kills) != 3 {
		t.Fatalf("the fief is %+v, want it suspended, unreadable and with three kills", got)
	}
	for _, k := range got.Kills {
		if everything := k.Agent == "" && k.Sleeve == ""; k.Uncertain == everything {
			t.Errorf("the kill %+v is uncertain: %t", k, k.Uncertain)
		}
	}
	over := unreadableFief(&fiefsapp.Listed{ID: "fief-2", State: fiefs.StateClosed}, &fiefSurroundings{kills: got.Kills})
	if len(over.Kills) != 0 {
		t.Errorf("a closed fief has the kills %+v", over.Kills)
	}
}

// TestADisputedPriceWaitsOnTheFiefsPage has a second source dispute a close that the value needs:
// the page names it until the owner acknowledges the difference, also once newer prices are there.
func TestADisputedPriceWaitsOnTheFiefsPage(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.holding(t)
	f.closeOf(t, "2026-03-03", "90")
	f.crossCheck(t, "2026-03-03", "100")
	pages := f.pages()
	pages.values = f.worth
	wantDisputed := func(want ...views.FiefDisputedPrice) {
		t.Helper()
		got, err := pages.Fief(t.Context(), "fief-1")
		noErr(t, "reading the page", err)
		if diff := cmp.Diff(want, got.Disputed, asViews()); diff != "" {
			t.Errorf("the disputed prices (-want +got):\n%s", diff)
		}
	}
	tuesday := views.FiefDisputedPrice{Instrument: f.in, Day: demoDate(t, "2026-03-03")}
	f.on(t, "2026-03-04")
	wantDisputed(tuesday)
	f.closeOf(t, "2026-03-04", "91")
	f.on(t, "2026-03-05")
	wantDisputed(tuesday) // Tuesday has no value yet
	r := f.get(t, "fief-1")
	r.Unvalued = true // a cash flow waits for the value
	now, err := f.worth.Current(t.Context(), &r)
	noErr(t, "valuing the fief", err)
	if len(now.Disputed) != 1 || now.Unknown == nil || now.Unknown.Why != fiefs.UnknownFlowWaits {
		t.Errorf("with a flow that waits: %+v, want that said and the disputed price", now)
	}
	f.acknowledge(t)
	wantDisputed()
}

// TestAnOrderNobodyCanAccountForIsNoNormalOne loses the call that places an order: its page says
// that nobody can account for it, and once the owner has settled it that they did.
func TestAnOrderNobodyCanAccountForIsNoNormalOne(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.trading(t, "fief-2")
	id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.conn.FaultNext(brokertest.LoseRequest)
	if err := f.gateway.Place(t.Context(), id); !errors.Is(err, brokertest.ErrLost) {
		t.Fatalf("placing: %v, want ErrLost", err)
	}
	f.clock.pass(time.Hour)
	f.conn.Cut(f.clock.now())
	f.run(t)
	f.tryFor(t, 3*time.Minute)
	pages := f.pages()
	o := orderOn(t, pages, "fief-1", "buy-1")
	if o.Unaccounted != string(executionapp.UnaccountedNoAnswer) || !o.SettledAt.IsZero() {
		t.Errorf("the order is unaccounted for as %q, settled at %v; want no answer and not settled", o.Unaccounted, o.SettledAt)
	}
	listed := *o
	listed.SubmittedAt = time.Time{} // the list alone has it
	wantWaiting(t, pages, "fief-1", &views.FiefWaiting{Unaccounted: []views.FiefOrder{listed}})
	// It may be open at the broker, and without a connection it is still told of once.
	open, err := pages.intents.AtBroker(t.Context(), "fief-1")
	noErr(t, "reading the open orders", err)
	if len(open) != 1 || open[0].Intent != id {
		t.Errorf("the orders that may be open are %+v, want %s", open, id)
	}
	pages.connections = nil
	wantWaiting(t, pages, "fief-1", &views.FiefWaiting{Unaccounted: []views.FiefOrder{listed}})
	wantWaiting(t, pages, "fief-2", &views.FiefWaiting{})

	noErr(t, "settling", f.settle(t, id))
	if o = orderOn(t, pages, "fief-1", "buy-1"); o.Unaccounted != "" || o.SettledAt.IsZero() {
		t.Errorf("once settled, the order is unaccounted for as %q, settled at %v; want only the latter", o.Unaccounted, o.SettledAt)
	}
	wantWaiting(t, pages, "fief-1", &views.FiefWaiting{})
}

// TestAKillThatIsntFinishedIsSaid holds one fief's row while its agent is killed.
func TestAKillThatIsntFinishedIsSaid(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.trading(t, "fief-2")
	letGo := f.holdRow(t, "fief-2")
	if err := f.halts()["kill"](t.Context()); err == nil || errors.Is(err, fiefsapp.ErrKillUnrecorded) {
		t.Fatalf("killing: %v, want that it stands and isn't finished", err)
	}
	for _, unfinished := range []bool{true, false} {
		got, err := f.pages().Fief(t.Context(), "fief-1")
		noErr(t, "reading the page", err)
		if len(got.Kills) != 1 || got.Kills[0].Unfinished != unfinished {
			t.Errorf("the kills are %+v, want one, unfinished: %t", got.Kills, unfinished)
		}
		letGo()
		f.run(t)
	}
}

// byHand returns the pages over the fixture's import too.
func (f *handFixture) byHand() *fiefPages {
	out := f.pages()
	out.imports = f.imports
	return out
}

// TestAHeldTransactionWaitsOnTheFiefsPage has one held for an order of a fief in manual mode: the
// page has it with what it traded, without that once the import lost it, and not once answered.
func TestAHeldTransactionWaitsOnTheFiefsPage(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.open(t, "fief-2", "1000", fiefs.ModeManual)
	f.held(t)
	held := views.FiefHeldTransaction{
		ID: string(trade(t, "7")), Reason: "waiting", Order: "buy-1",
		Trade: &views.FiefTrade{Instrument: f.in, Quantity: quantity(10), Total: zloty(t, "1000"), Fee: zloty(t, "1"), Dated: marchDay(t, 3)},
	}
	wantWaiting(t, f.byHand(), "fief-1", &views.FiefWaiting{Held: []views.FiefHeldTransaction{held}})
	wantWaiting(t, f.byHand(), "fief-2", &views.FiefWaiting{})
	f.lost(t)
	held.Trade = nil
	wantWaiting(t, f.byHand(), "fief-1", &views.FiefWaiting{Held: []views.FiefHeldTransaction{held}})
	f.bought(t, "7", 3, 10, "1000")
	_, err := f.hand.Answer(t.Context(), first(t), execution.HeldWaiting, false, ownerSessionID)
	noErr(t, "answering", err)
	wantWaiting(t, f.byHand(), "fief-1", &views.FiefWaiting{})
}

// TestAHeldTransactionThatIsMatchedWaitsNoMore has the owner mark the order that a transaction is
// held for: it fills the order then, without an answer.
func TestAHeldTransactionThatIsMatchedWaitsNoMore(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.held(t)
	f.mark(t, "buy-1")
	f.want(t, "buy-1", "routed committed 10 at 100 fee 1")
	wantWaiting(t, f.byHand(), "fief-1", &views.FiefWaiting{})
}

// TestABookedTransactionThatTheImportChangesWaitsOnTheFiefsPage has the import say something else of
// a transaction that is booked, lose it, and have it again: the page says what is booked and what
// the import says now, for as long as they differ, and no other fief's page does.
func TestABookedTransactionThatTheImportChangesWaitsOnTheFiefsPage(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.open(t, "fief-2", "1000", fiefs.ModeManual)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.mark(t, "buy-1")
	f.bought(t, "7", 3, 10, "1000")
	f.match(t)
	pages, nothing := f.byHand(), &views.FiefWaiting{}
	wantWaiting(t, pages, "fief-1", nothing)
	costing := func(total string) views.FiefTrade {
		return views.FiefTrade{Instrument: f.in, Quantity: quantity(10), Total: zloty(t, total), Fee: zloty(t, "1"), Dated: marchDay(t, 3)}
	}
	says := func(now ...views.FiefTrade) *views.FiefWaiting {
		return &views.FiefWaiting{Changed: []views.FiefChangedTransaction{{ID: string(trade(t, "7")), Order: "buy-1", Booked: costing("1000"), Now: now}}}
	}

	f.bought(t, "7", 3, 10, "1010")
	wantWaiting(t, pages, "fief-1", says(costing("1010")))
	f.match(t) // whether a run told the owner or not
	wantWaiting(t, pages, "fief-1", says(costing("1010")))
	wantWaiting(t, pages, "fief-2", nothing)
	f.bought(t, "7", 3, 10, "1000")
	wantWaiting(t, pages, "fief-1", nothing)

	f.lost(t)
	wantWaiting(t, pages, "fief-1", says())
	// It comes back under another name, which the owner says is the same one.
	f.bought(t, "8", 3, 10, "1000")
	f.match(t)
	f.answer(t, execution.HandMatch{Intent: "buy-1", Trade: trade(t, "8")}, true)
	wantWaiting(t, pages, "fief-1", nothing)
	// Then it is there under both names.
	f.bought(t, "7", 3, 10, "1000")
	wantWaiting(t, pages, "fief-1", says(costing("1000"), costing("1000")))
}

// TestAPartInAMergedTransactionIsntChanged has the import replace a booked part, which had no fee,
// by one transaction with the rest of the order, whose fee is in a currency the fief's books don't
// take: the owner says yes, the rest is kept, and the page doesn't say that the part changed, as
// the run doesn't.
func TestAPartInAMergedTransactionIsntChanged(t *testing.T) {
	t.Parallel()
	f := inParts(t)
	part, err := ledger.NewBuy(imported(t, "7", 3), f.in, quantity(4), zloty(t, "396"), zloty(t, "0"))
	noErr(t, "the part", err)
	f.imported(t, part)
	f.match(t)
	f.answer(t, first(t), true)
	f.gone(t, "7")
	fee, err := kernel.ParseCurrency("EUR")
	noErr(t, "the currency", err)
	tx, err := ledger.NewBuy(imported(t, "20", 3), f.in, quantity(10), zloty(t, "990"), kernel.NewMoney(kernel.NewDecimal(1, 0), fee))
	noErr(t, "the purchase", err)
	f.imported(t, tx)
	f.asks(t, map[string]execution.HeldWhy{"20": execution.HeldMerged})
	f.answer(t, pair(t, "20"), true)
	if again := f.match(t); len(again.Changed) != 0 {
		t.Errorf("the run says that %+v changed", again.Changed)
	}
	got, err := f.byHand().Waiting(t.Context(), "fief-1")
	noErr(t, "reading what waits", err)
	if len(got.KeptFills) != 1 || len(got.Changed) != 0 {
		t.Errorf("what waits is %+v, want the kept rest alone", got)
	}
}

// TestATransactionBookedOutsideTheFiefIsntItsPages has the import lose a transaction that the owner
// said isn't the fief's: the fief's books don't rest on it.
func TestATransactionBookedOutsideTheFiefIsntItsPages(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.mark(t, "buy-1")
	fee, err := kernel.ParseCurrency("EUR")
	noErr(t, "the currency", err)
	tx, err := ledger.NewBuy(imported(t, "7", 3), f.in, quantity(10), zloty(t, "1000"), kernel.NewMoney(kernel.NewDecimal(1, 0), fee))
	noErr(t, "the purchase", err)
	f.imported(t, tx)
	f.match(t)
	f.lost(t)
	got, err := f.byHand().Waiting(t.Context(), "fief-1")
	noErr(t, "reading what waits", err)
	if len(got.KeptFills) != 1 || len(got.Changed) != 0 {
		t.Errorf("what waits is %+v, want the kept fill alone", got)
	}
}

// TestAnOrderWithoutItsTransactionWaitsOnTheFiefsPage has the import go past the days a marked
// order's transaction could have: the page says so until the owner ends the order.
func TestAnOrderWithoutItsTransactionWaitsOnTheFiefsPage(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.mark(t, "buy-1")
	f.match(t)
	wantWaiting(t, f.byHand(), "fief-1", &views.FiefWaiting{})
	f.at = f.at.AddDate(0, 2, 0)
	day := ledger.CashAssertion(manualAccount, marchDay(t, 30), zloty(t, "0"))
	_, err := f.imports.Import(t.Context(), nil, []ledger.BalanceAssertion{day})
	noErr(t, "importing", err)
	f.match(t)
	f.told(t, "by_hand.missing", 1)
	wantWaiting(t, f.byHand(), "fief-1", &views.FiefWaiting{Missing: []views.FiefMissingTransaction{{Order: "buy-1", Placed: marchDay(t, 2), Left: quantity(10)}}})
	_, err = f.hand.CorrectDay(t.Context(), "buy-1", marchDay(t, 28), ownerSessionID)
	noErr(t, "correcting the day", err)
	wantWaiting(t, f.byHand(), "fief-1", &views.FiefWaiting{}) // its transaction may still come
	noErr(t, "cancelling", f.hand.Cancel(t.Context(), "buy-1", ownerSessionID))
	wantWaiting(t, f.byHand(), "fief-1", &views.FiefWaiting{})
	if o := orderOn(t, f.byHand(), "fief-1", "buy-1"); o.Status != "cancelled" || !o.ByHand || len(o.Fills) > 0 {
		t.Errorf("the cancelled order is %+v", o)
	}
}

// TestAFiefsPageHasItsValueByAnOldPrice values a fief whose price gets too old: the page keeps the
// value the limit is checked by, with the price's day, and has no strict value any more. It says
// why when there is none, and it stores nothing.
func TestAFiefsPageHasItsValueByAnOldPrice(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.holding(t)
	f.closeOf(t, "2026-03-03", "90")
	pages := f.pages()
	pages.values = f.worth
	page := func() *views.Fief {
		t.Helper()
		got, err := pages.Fief(t.Context(), "fief-1")
		noErr(t, "reading the page", err)
		return &got
	}
	const stored = "SELECT count(*) FROM fiefs.day_value"
	before := one[int](t, f.ledgerFixture, stored)
	// 40 units at 90 with 999 in cash; the peak is of Monday, with a unit at 100.
	value := views.FiefValue{Value: zloty(t, "4599"), Peak: zloty(t, "5000"), Fall: kernel.NewDecimal(802, -2)}
	latest := views.FiefLatestValue{FiefValue: value, Oldest: demoDate(t, "2026-03-03")}
	f.on(t, "2026-03-04")
	wantWorth(t, page(), &value, &latest, nil)
	f.on(t, "2026-03-20")
	wantWorth(t, page(), nil, &latest, nil)
	if after := one[int](t, f.ledgerFixture, stored); after != before {
		t.Errorf("reading the page stored %d days' values", after-before)
	}
	if got := f.check(t); got.Unwatched() {
		t.Error("the limit isn't checked by the value the page shows")
	}
	f.forgetBooks(t)
	wantWorth(t, page(), nil, nil, &views.FiefValueUnknown{Why: "no_history"})
}

// wantInbox checks which open attention items the page of fief has, by kind.
func wantInbox(t *testing.T, pages *fiefPages, fief string, want ...attentiondomain.Kind) {
	t.Helper()
	got, err := pages.Waiting(t.Context(), fief)
	noErr(t, "reading what waits", err)
	kinds := make([]attentiondomain.Kind, 0, len(got.Inbox))
	for _, it := range got.Inbox {
		kinds = append(kinds, attentiondomain.Kind(it.Kind))
		if it.ID == 0 {
			t.Errorf("the item %s has no ID", it.Kind)
		}
	}
	if !slices.Equal(kinds, want) {
		t.Errorf("the items of %s are %v, want %v", fief, kinds, want)
	}
}

// TestAnOpenItemOfTheInboxWaitsOnItsFiefsPage suspends one fief by a kill: the item about it is on
// its page while it is open, not once it is over, and on no other fief's.
func TestAnOpenItemOfTheInboxWaitsOnItsFiefsPage(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.trading(t, "fief-1")
	f.trading(t, "fief-2")
	pages := f.pages()
	pages.inbox = attentionpg.New(joined(f.pool))
	scope := fiefsapp.Scope{Agent: "agent-1"}
	_, err := ownerKills(t.Context(), f.replica.ledger, scope)
	noErr(t, "killing", err)
	noErr(t, "clearing", f.replica.ledger.ClearKill(t.Context(), scope, f.newest(t, scope).ID, newApproval()))
	noErr(t, "approving again", f.approveAgain(t, "fief-2"))
	f.sweep(t)
	wantInbox(t, pages, "fief-1", attentiondomain.KindFiefSuspended)
	wantInbox(t, pages, "fief-2")
	noErr(t, "approving again", f.approveAgain(t, "fief-1"))
	f.sweep(t)
	wantInbox(t, pages, "fief-1")
}

// TestAnItemAboutAnOrderWaitsOnItsFiefsPage fills an order once its fief was over: nothing else of
// the fief waits, and its page has the item.
func TestAnItemAboutAnOrderWaitsOnItsFiefsPage(t *testing.T) {
	t.Parallel()
	for name, late := range lateFills() {
		if late.why != executionapp.WhyOutsideFief {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f, inbox := newToldLedger(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
			i := late.until(t, f)
			_, err := f.fill(t, i, f.fillOf(t, "exec-late", 1))
			noErr(t, "filling", err)
			inbox.sweep(t)
			pages := f.pages()
			pages.inbox = attentionpg.New(joined(f.pool))
			// The ledger alone compares no account with a broker.
			wantInbox(t, pages, "fief-1", attentiondomain.KindOutsideFiefFill, attentiondomain.KindComparisonLate)
			wantInbox(t, pages, "fief-2", attentiondomain.KindComparisonLate)
		})
	}
}

// TestAnItemOfTheAccountWaitsOnThePagesOfItsFiefs raises every kind of item that names an account:
// one that names no fief is on the page of each fief of that account, as the account's, until it is
// over, and none of another account is.
func TestAnItemOfTheAccountWaitsOnThePagesOfItsFiefs(t *testing.T) {
	t.Parallel()
	f, inbox := newToldLedger(t)
	f.open(t, "fief-1", "1000", fiefs.ModeAutotrade)
	f.open(t, "fief-2", "1000", fiefs.ModeAutotrade)
	pages := f.pages()
	pages.inbox = attentionpg.New(joined(f.pool))
	raise := func(kind attentiondomain.Kind, subject string) {
		t.Helper()
		noErr(t, "raising an item", inbox.items.Raise(t.Context(), attentiondomain.Condition{Kind: kind, Subject: subject, Detail: "Made up."}))
	}
	account := string(gatewayAccount)
	want := map[attentiondomain.Kind]string{
		attentiondomain.KindComparisonLate: account, attentiondomain.KindOrdersUnwatched: account, attentiondomain.KindDirectTrade: account + "/order-1",
		attentiondomain.KindBrokerReportUnbooked: account + "/order-1", attentiondomain.KindBrokerDifference: account + "/order/order-1",
		attentiondomain.KindBrokerDifferenceLeft: account + "/order/order-1", attentiondomain.KindCashCheckpointMismatch: account + "/2026-03-02/PLN",
		attentiondomain.KindOutsideFiefFill: account + "/intent-unknown",
	}
	for kind, subject := range want {
		raise(kind, subject)
	}
	raise(attentiondomain.KindFillKept, account+"/fill-1")            // the page of the fill's fief has it
	raise(attentiondomain.KindFiefUnwatched, account+"/fief-3")       // another fief's
	raise(attentiondomain.KindComparisonLate, account+"-2")           // another account's
	raise(attentiondomain.KindKillStands, "agent/agent-9")            // no account's
	raise(attentiondomain.KindTickerUnconfirmed, "instance/"+account) // a connector's
	for _, fief := range []string{"fief-1", "fief-2"} {
		got, err := pages.Waiting(t.Context(), fief)
		noErr(t, "reading what waits", err)
		kinds := map[attentiondomain.Kind]bool{}
		for _, it := range got.Inbox {
			if kinds[attentiondomain.Kind(it.Kind)] = true; !it.OfAccount || it.ID == 0 || want[attentiondomain.Kind(it.Kind)] == "" {
				t.Errorf("%s has %+v, want none but the account's", fief, it)
			}
		}
		if len(kinds) != len(want) {
			t.Errorf("%s has the kinds %v, want each of %v", fief, kinds, want)
		}
	}
	for kind, subject := range want {
		noErr(t, "clearing an item", inbox.items.Clear(t.Context(), kind, subject))
	}
	wantInbox(t, pages, "fief-1")
}

// TestAFiefsOwnItemsComeBeforeItsAccounts raises one of each: the page tells them apart.
func TestAFiefsOwnItemsComeBeforeItsAccounts(t *testing.T) {
	t.Parallel()
	f, inbox := newToldLedger(t)
	f.open(t, "fief-1", "1000", fiefs.ModeAutotrade)
	pages := f.pages()
	pages.inbox = attentionpg.New(joined(f.pool))
	for _, c := range []attentiondomain.Condition{
		{Kind: attentiondomain.KindComparisonLate, Subject: string(gatewayAccount), Detail: "Made up."},
		{Kind: attentiondomain.KindFiefUnwatched, Subject: string(gatewayAccount) + "/fief-1", Detail: "Made up."},
	} {
		noErr(t, "raising an item", inbox.items.Raise(t.Context(), c))
	}
	got, err := pages.Waiting(t.Context(), "fief-1")
	noErr(t, "reading what waits", err)
	if len(got.Inbox) != 2 || got.Inbox[0].Kind != attentiondomain.KindFiefUnwatched || got.Inbox[0].OfAccount || !got.Inbox[1].OfAccount {
		t.Errorf("its items are %+v, want its own and then its account's", got.Inbox)
	}
}

// TestOnlyACoreThatTradesValuesFiefs builds the pages as serve does, with the trading and without.
func TestOnlyACoreThatTradesValuesFiefs(t *testing.T) {
	t.Parallel()
	b := buildTradingOn(t)
	deps := &connectorDeps{pool: b.pool, ledger: b.books, log: slog.New(slog.DiscardHandler)}
	if got := newFiefPages(deps, nil, nil); got.values != nil || len(got.connections) != 0 {
		t.Error("a core that doesn't trade values fiefs or has a connection")
	}
	if got := newFiefPages(deps, b.trading, nil); b.worth == nil || got.values != fiefValuer(b.worth) || len(got.connections) != 1 {
		t.Error("the pages don't value fiefs as the check of the limit does, or lack the connection")
	}
}
