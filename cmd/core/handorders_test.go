package main

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	ledgerpg "github.com/arkadiuss/openfief/internal/ledger/postgres"
)

// The orders that the owner places by hand (D-291), over the budget ledger and the real
// ledger of an account with no trading connection.

// handFixture is a ledgerFixture, whose clock stands on 2 March, with fief-1 in manual mode.
type handFixture struct {
	*ledgerFixture

	hand    *executionapp.HandOrders
	imports *ledgerapp.Ledger
}

func newHandFixture(t *testing.T) *handFixture {
	t.Helper()
	lf := newLedgerFixture(t)
	f := &handFixture{ledgerFixture: lf, imports: ledgerapp.New(ledgerpg.New(joined(lf.pool)))}
	noErr(t, "the account", f.imports.SaveAccount(t.Context(), ledger.Account{ID: manualAccount, Institution: "made-up", Name: "By hand"}))
	f.hand = f.newHand()
	f.open(t, "fief-1", "5000", fiefs.ModeManual)
	return f
}

// newHand returns the use cases as another replica has them.
func (f *handFixture) newHand() *executionapp.HandOrders {
	return executionapp.NewHandOrders(f.ledger, executionpg.New(joined(f.pool)), f.store, f.imports)
}

// marchDay is a day of March 2026.
func marchDay(t *testing.T, day int) kernel.Date {
	t.Helper()
	d, err := kernel.NewDate(2026, time.March, day)
	noErr(t, "the day", err)
	return d
}

// imported is the header of the transaction id on a day of March.
func imported(t *testing.T, id string, day int) ledger.TransactionHeader {
	t.Helper()
	return ledger.TransactionHeader{Key: ledger.TransactionKey{Source: "made-up/1", ExternalID: id}, Account: manualAccount, Date: marchDay(t, day)}
}

// trade returns the ID of the transaction id as a fill.
func trade(t *testing.T, id string) fiefs.FillID {
	t.Helper()
	return execution.TradeID(imported(t, id, 1).Key)
}

// first is the intent buy-1 and the transaction 7.
func first(t *testing.T) execution.HandMatch {
	t.Helper()
	return execution.HandMatch{Intent: "buy-1", Trade: trade(t, "7")}
}

// bought imports a purchase of n units for cost PLN and a fee of 1 PLN.
func (f *handFixture) bought(t *testing.T, id string, day int, n int64, cost string) {
	t.Helper()
	tx, err := ledger.NewBuy(imported(t, id, day), f.in, quantity(n), zloty(t, cost), zloty(t, "1"))
	noErr(t, "the purchase", err)
	f.imported(t, tx)
}

func (f *handFixture) imported(t *testing.T, txs ...ledger.Transaction) {
	t.Helper()
	_, err := f.imports.Import(t.Context(), txs, nil)
	noErr(t, "importing", err)
}

// lost has the import lose the transaction 7 of 3 March.
func (f *handFixture) lost(t *testing.T) {
	t.Helper()
	f.gone(t, "7")
}

// gone has the import lose the transaction id of 3 March.
func (f *handFixture) gone(t *testing.T, id string) {
	t.Helper()
	gone, err := ledger.NewDeletion(imported(t, id, 3))
	noErr(t, "the deletion", err)
	f.imported(t, gone)
}

// enteredCash enters what cash the owner saw on a day of March, as they would in the app.
func (f *handFixture) enteredCash(t *testing.T, day int) error {
	t.Helper()
	_, err := f.imports.RecordCashCheckpoint(t.Context(), manualAccount, marchDay(t, day), zloty(t, "0"))
	return err //nolint:wrapcheck // the test reads the use case's own error
}

// match runs the matching.
func (f *handFixture) match(t *testing.T) *executionapp.Matched {
	t.Helper()
	m, err := f.hand.Match(t.Context(), manualAccount)
	noErr(t, "matching", err)
	return &m
}

// mark marks the intent as placed on 2 March.
func (f *handFixture) mark(t *testing.T, id execution.IntentID) *executionapp.Matched {
	t.Helper()
	m, err := f.hand.MarkPlaced(t.Context(), id, marchDay(t, 2), ownerSessionID)
	noErr(t, "marking", err)
	return &m
}

// where is the state of the intent, and of its order with how many fills it has.
func (f *handFixture) where(t *testing.T, id execution.IntentID) string {
	t.Helper()
	return one[string](t, f.ledgerFixture, `
		SELECT concat_ws(' ', i.state, o.state, (SELECT string_agg(trim_scale(units) || ' at ' || trim_scale(price) || ' fee ' || trim_scale(fee), ', ')
			FROM execution.fill WHERE intent_id = $1)) FROM execution.intent i LEFT JOIN execution.broker_order o USING (intent_id) WHERE i.intent_id = $1`, string(id))
}

func (f *handFixture) want(t *testing.T, id execution.IntentID, want string) {
	t.Helper()
	if got := f.where(t, id); got != want {
		t.Errorf("%s is %q, want %q", id, got, want)
	}
}

// told is how many events of the kind there are.
func (f *handFixture) told(t *testing.T, kind string, want int) {
	t.Helper()
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM river.river_job WHERE args->'event'->>'Kind' = $1", kind); n != want {
		t.Errorf("%d events say %s, want %d", n, kind, want)
	}
}

// wantMatched checks what a run over the import found.
func wantMatched(t *testing.T, got, want *executionapp.Matched) {
	t.Helper()
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("matched (-want +got):\n%s", diff)
	}
}

// TestManualModeFromIntentToFill is the scenario of the manual mode (D-233, criterion 9): the
// agent's intent waits, the owner places it by hand and marks it, and the import brings its
// fill, at the price and the fee the import says, however often it comes.
func TestManualModeFromIntentToFill(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.want(t, "buy-1", "awaiting_approval")
	wantMatched(t, f.mark(t, "buy-1"), &executionapp.Matched{})
	f.want(t, "buy-1", "routed")
	if got := f.usage(t, "fief-1"); got != "1002 0 0 0" {
		t.Errorf("marked, usage is %s, want its reservation", got)
	}
	f.bought(t, "7", 4, 10, "990")
	wantMatched(t, f.match(t), &executionapp.Matched{Fills: []execution.HandMatch{first(t)}})
	for range 2 {
		f.bought(t, "7", 4, 10, "990")
		wantMatched(t, f.match(t), &executionapp.Matched{})
		f.want(t, "buy-1", "routed committed 10 at 99 fee 1")
	}
	if r := f.get(t, "fief-1"); len(r.Fief.Budget.Reservations()) != 0 || len(r.Lots) != 1 || !r.Lots[0].Quantity.Equal(quantity(10)) || r.Lots[0].Opened != marchDay(t, 4) {
		t.Errorf("the fief has the lots %v and %d reservations, want 10 units of 4 March and none", r.Lots, len(r.Fief.Budget.Reservations()))
	}
	want := []string{"intent.awaiting_approval", "intent.routed", "fill.booked", "order.filled", "order.committed"}
	if diff := cmp.Diff(want, f.events(t, "fief-1")[4:]); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
	if by := one[string](t, f.ledgerFixture, "SELECT session_id || ' ' || placed_on FROM execution.placed_by_hand"); by != string(ownerSessionID)+" 2026-03-02" {
		t.Errorf("it was marked by %s, want the owner's session and the day", by)
	}
	_, err := f.ledger.Revoke(t.Context(), revoking("fief-1"))
	noErr(t, "revoking", err)
	_, err = f.ledger.HandOver(t.Context(), "fief-1")
	noErr(t, "handing over", err)
}

// TestManualModeWithEveryAnswer is the rest of the manual mode's scenario (D-233, criterion 9), on
// one fief with an intent of each: a purchase in the import may be the first one's order, and the
// owner says yes before they ever marked it; another may be the second's, and they say no, so it
// stays their own trade; nobody places the second, which expires; and the third sells what the
// first bought. The fief is active throughout, and ends with nothing held or reserved.
func TestManualModeWithEveryAnswer(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	closes := f.at.Add(6 * time.Hour)
	f.sources.market.Closes, f.sources.opens = closes, closes.Add(16*time.Hour)
	asked := func(id string, trade fiefs.FillID, is bool) {
		t.Helper()
		m := execution.HandMatch{Intent: execution.IntentID(id), Trade: trade}
		wantMatched(t, f.match(t), &executionapp.Matched{Held: f.holds(m, execution.HeldWaiting)})
		got, err := f.hand.Answer(t.Context(), m, execution.HeldWaiting, is, ownerSessionID)
		noErr(t, "answering", err)
		wantMatched(t, &got, &executionapp.Matched{})
	}

	f.submit(t, "fief-1", "yes", execution.SideBuy, 10)
	f.bought(t, "7", 3, 10, "990")
	asked("yes", trade(t, "7"), true)
	f.want(t, "yes", "routed committed 10 at 99 fee 1")

	f.submit(t, "fief-1", "no", execution.SideBuy, 5)
	f.bought(t, "8", 3, 5, "500")
	asked("no", trade(t, "8"), false)
	f.want(t, "no", "awaiting_approval")
	f.at = f.sources.opens
	_, err := f.ledger.Expire(t.Context(), "no")
	noErr(t, "the expiry", err)
	f.want(t, "no", "released")
	if got := f.usage(t, "fief-1"); got != "0 990 1 1" {
		t.Errorf("with the first bought and the second expired, usage is %s, want what the first cost alone", got)
	}

	f.sources.market.Closes, f.sources.opens = closes.Add(24*time.Hour), closes.Add(40*time.Hour)
	f.submit(t, "fief-1", "sale", execution.SideSell, 10)
	_, err = f.hand.MarkPlaced(t.Context(), "sale", marchDay(t, 3), ownerSessionID)
	noErr(t, "marking", err)
	sold, err := ledger.NewSell(imported(t, "9", 4), f.in, quantity(10), zloty(t, "1010"), zloty(t, "1"))
	noErr(t, "the sale", err)
	f.imported(t, sold)
	wantMatched(t, f.match(t), &executionapp.Matched{Fills: []execution.HandMatch{{Intent: "sale", Trade: trade(t, "9")}}})
	f.want(t, "sale", "routed committed 10 at 101 fee 1")
	wantMatched(t, f.match(t), &executionapp.Matched{})
	if r := f.get(t, "fief-1"); r.Fief.State != fiefs.StateActive || len(r.Lots) != 0 || len(r.Fief.Budget.Reservations()) != 0 || len(r.Fief.Breaches) != 0 {
		t.Errorf("the fief is %s with the lots %v, %d reservations and the breaches %v, want it active with none", r.Fief.State, r.Lots, len(r.Fief.Budget.Reservations()), r.Fief.Breaches)
	}
	f.told(t, "by_hand.not_the_order", 1)
}

// TestTransactionImportedBeforeTheMarking checks that the owner is shown the transaction their
// marking confirms, and that it is the fill at once.
func TestTransactionImportedBeforeTheMarking(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	if fits, err := f.hand.Fitting(t.Context(), "buy-1", marchDay(t, 2)); err != nil || len(fits.Fills)+len(fits.Held) > 0 {
		t.Errorf("with nothing imported something fits: %v, %v", fits, err)
	}
	f.bought(t, "7", 3, 10, "1000")
	shown, err := f.hand.Fitting(t.Context(), "buy-1", marchDay(t, 2))
	noErr(t, "looking", err)
	if len(shown.Fills) != 1 || shown.Fills[0].ID != trade(t, "7") {
		t.Errorf("what fits is %v, want the transaction 7", shown)
	}
	f.want(t, "buy-1", "awaiting_approval")
	wantMatched(t, f.mark(t, "buy-1"), &executionapp.Matched{Fills: []execution.HandMatch{first(t)}})
	f.want(t, "buy-1", "routed committed 10 at 100 fee 1")
}

// held has buy-1 wait while a transaction that fits it is imported, and checks that nothing is
// booked or suspended for it.
func (f *handFixture) held(t *testing.T) {
	t.Helper()
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.bought(t, "7", 3, 10, "1000")
	for range 2 {
		wantMatched(t, f.match(t), &executionapp.Matched{Held: f.holds(first(t), execution.HeldWaiting)})
	}
	f.told(t, "by_hand.held", 1)
	f.want(t, "buy-1", "awaiting_approval")
	if got := f.get(t, "fief-1").Fief.State; got != fiefs.StateActive {
		t.Errorf("while the owner hasn't answered, the fief is %s, want it active", got)
	}
}

// holds is the pair m held for the reason why, under the one symbol there is.
func (f *handFixture) holds(m execution.HandMatch, why execution.HeldWhy) []execution.HeldTrade {
	return []execution.HeldTrade{{HandMatch: m, Why: why, Symbol: f.in.Symbol, TradeSymbol: f.in.Symbol}}
}

// answered answers twice whether the held transaction is buy-1's order, and checks what buy-1
// is after each and that the other answer isn't taken any more.
func (f *handFixture) answered(t *testing.T, is bool, want string) {
	t.Helper()
	for range 2 {
		got, err := f.hand.Answer(t.Context(), first(t), execution.HeldWaiting, is, ownerSessionID)
		noErr(t, "answering", err)
		wantMatched(t, &got, &executionapp.Matched{})
		f.want(t, "buy-1", want)
	}
	if _, err := f.hand.Answer(t.Context(), first(t), execution.HeldWaiting, !is, ownerSessionID); !errors.Is(err, executionapp.ErrNotHeld) {
		t.Errorf("the other answer after that: %v, want ErrNotHeld", err)
	}
}

// TestHeldTransactionIsTheOrder checks that it is the intent's fill once the owner says so.
func TestHeldTransactionIsTheOrder(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.held(t)
	f.answered(t, true, "routed committed 10 at 100 fee 1")
	f.told(t, "by_hand.not_the_order", 0)
}

// TestHeldTransactionIsTheOwnersTrade checks that the intent waits on once the owner says so,
// and that the transaction never becomes its fill.
func TestHeldTransactionIsTheOwnersTrade(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.held(t)
	f.answered(t, false, "awaiting_approval")
	f.told(t, "by_hand.not_the_order", 1)
	wantMatched(t, f.mark(t, "buy-1"), &executionapp.Matched{})
	f.want(t, "buy-1", "routed")
}

// TestMarkedOrderWaitsForItsTransaction checks that time and suspensions release nothing, and
// that the owner is told once the import goes past the days the transaction could have.
func TestMarkedOrderWaitsForItsTransaction(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.submit(t, "fief-1", "waits", execution.SideBuy, 3)
	f.mark(t, "buy-1")
	out, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
	noErr(t, "suspending", err)
	if diff := cmp.Diff([]execution.IntentID{"waits"}, out.Released); diff != "" {
		t.Errorf("the suspension released (-want +got):\n%s", diff)
	}
	_, err = ownerKills(t.Context(), f.ledger, fiefsapp.Scope{})
	noErr(t, "killing", err)
	f.want(t, "buy-1", "routed")
	f.at = f.at.AddDate(0, 2, 0)
	f.bought(t, "part", 6, 4, "400")
	part := f.holds(execution.HandMatch{Intent: "buy-1", Trade: trade(t, "part")}, execution.HeldPart)
	noErr(t, "the owner's cash", f.enteredCash(t, 20))
	wantMatched(t, f.match(t), &executionapp.Matched{Held: part})
	f.told(t, "by_hand.missing", 0)
	day := ledger.CashAssertion(manualAccount, marchDay(t, 7), zloty(t, "0"))
	_, err = f.imports.Import(t.Context(), nil, []ledger.BalanceAssertion{day})
	noErr(t, "importing", err)
	for range 2 {
		wantMatched(t, f.match(t), &executionapp.Matched{
			Held: part, Missing: []executionapp.MissingTrade{{Intent: "buy-1", Parts: []fiefs.FillID{trade(t, "part")}}},
		})
	}
	f.told(t, "by_hand.missing", 1)
	_, err = f.hand.Answer(t.Context(), part[0].HandMatch, execution.HeldPart, false, ownerSessionID)
	noErr(t, "answering that it is no part", err)
	if got := f.usage(t, "fief-1"); got != "1002 0 0 0" {
		t.Errorf("usage is %s, want the reservation kept", got)
	}
	f.bought(t, "7", 7, 10, "1000")
	wantMatched(t, f.match(t), &executionapp.Matched{Fills: []execution.HandMatch{first(t)}})
	f.want(t, "buy-1", "routed committed 10 at 100 fee 1")
}

// TestCancelOfAMarkedOrder checks that the owner can end one, and that a transaction imported
// later is their own trade.
func TestCancelOfAMarkedOrder(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	for _, id := range []string{"buy-1", "buy-2"} {
		f.submit(t, "fief-1", id, execution.SideBuy, 10)
	}
	cancel := func(id execution.IntentID, by fiefsapp.OwnerSessionID) error {
		return f.hand.Cancel(t.Context(), id, by)
	}
	if err := cancel("buy-1", ownerSessionID); !errors.Is(err, executionapp.ErrNotByHand) {
		t.Errorf("cancelling one that waits: %v, want ErrNotByHand", err)
	}
	f.mark(t, "buy-1")
	if err := cancel("buy-1", ""); !errors.Is(err, fiefs.ErrOwnerNeeded) {
		t.Errorf("cancelling without the owner: %v, want ErrOwnerNeeded", err)
	}
	noErr(t, "cancelling", cancel("buy-1", ownerSessionID))
	f.want(t, "buy-1", "released cancelled")
	f.told(t, "intent.released", 1)
	if got := f.usage(t, "fief-1"); got != "1002 0 0 0" {
		t.Errorf("usage is %s, want the reservation of buy-2 alone", got)
	}
	_, err := f.ledger.Deny(t.Context(), "buy-2", ownerSessionID)
	noErr(t, "denying the other", err)
	f.bought(t, "7", 3, 10, "1000")
	wantMatched(t, f.match(t), &executionapp.Matched{})
	f.want(t, "buy-1", "released cancelled")
	f.submit(t, "fief-1", "buy-3", execution.SideBuy, 5)
	f.bought(t, "8", 3, 5, "500")
	f.mark(t, "buy-3")
	if err := cancel("buy-3", ownerSessionID); !errors.Is(err, executionapp.ErrMatched) {
		t.Errorf("cancelling a filled one: %v, want ErrMatched", err)
	}
}

// TestImportThatChangesAfterTheMatch checks that the match stays, that the owner is told, and
// that a transaction that comes back is no second fill.
func TestImportThatChangesAfterTheMatch(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	for _, id := range []string{"buy-1", "buy-2"} {
		f.submit(t, "fief-1", id, execution.SideBuy, 10)
		f.mark(t, execution.IntentID(id))
	}
	f.bought(t, "7", 3, 10, "1000")
	f.match(t)
	changed := &executionapp.Matched{Changed: []execution.HandMatch{first(t)}}
	f.lost(t)
	for range 2 {
		wantMatched(t, f.match(t), changed)
	}
	f.told(t, "by_hand.import_changed", 1)
	f.bought(t, "7", 3, 10, "1000")
	wantMatched(t, f.match(t), &executionapp.Matched{})
	f.bought(t, "7", 3, 10, "1010")
	wantMatched(t, f.match(t), changed)
	f.told(t, "by_hand.import_changed", 2)
	f.bought(t, "7", 3, 10, "1000")
	wantMatched(t, f.match(t), &executionapp.Matched{})
	f.bought(t, "7", 3, 10, "1010")
	wantMatched(t, f.match(t), changed)
	f.told(t, "by_hand.import_changed", 3)
	f.want(t, "buy-1", "routed committed 10 at 100 fee 1")
	f.want(t, "buy-2", "routed")
}

// TestFillThatTheFiefsBooksCantTake checks that a transaction with a fee in another currency is
// kept for the owner, and that the order can be cancelled once they answered.
func TestFillThatTheFiefsBooksCantTake(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.mark(t, "buy-1")
	eur, err := kernel.ParseCurrency("EUR")
	noErr(t, "the currency", err)
	tx, err := ledger.NewBuy(imported(t, "7", 3), f.in, quantity(10), zloty(t, "1000"), kernel.NewMoney(kernel.NewDecimal(1, 0), eur))
	noErr(t, "the purchase", err)
	f.imported(t, tx)
	f.match(t)
	f.match(t)
	f.told(t, "fill.fee_not_bookable", 1)
	f.want(t, "buy-1", "routed")
	if err = f.hand.Cancel(t.Context(), "buy-1", ownerSessionID); !errors.Is(err, executionapp.ErrFillKept) {
		t.Errorf("cancelling over the kept fill: %v, want ErrFillKept", err)
	}
	_, err = f.ledger.NotTheFiefs(t.Context(), "fief-1", f.keptFor(t, "fief-1"), ownerSessionID)
	noErr(t, "answering", err)
	noErr(t, "cancelling", f.hand.Cancel(t.Context(), "buy-1", ownerSessionID))
	f.match(t)
	f.want(t, "buy-1", "released cancelled")
}

// TestMarkingThatIsRefused checks what can't be marked, and that the same marking again changes
// nothing.
func TestMarkingThatIsRefused(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.open(t, "fief-2", "5000", fiefs.ModeApproveEach)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.submit(t, "fief-2", "asks", execution.SideBuy, 10)
	mark := func(id execution.IntentID, day int, by fiefsapp.OwnerSessionID) error {
		_, err := f.hand.MarkPlaced(t.Context(), id, marchDay(t, day), by)
		return err //nolint:wrapcheck // the test reads the use case's own error
	}
	refused := func(name string, err, want error) {
		t.Helper()
		if !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v", name, err, want)
		}
	}
	refused("without the owner", mark("buy-1", 2, ""), fiefs.ErrOwnerNeeded)
	refused("a day to come", mark("buy-1", 4, ownerSessionID), executionapp.ErrPlacedDay)
	refused("an intent the owner approves", mark("asks", 2, ownerSessionID), executionapp.ErrNotByHand)
	refused("an unknown one", mark("none", 2, ownerSessionID), executionapp.ErrUnknownIntent)
	f.want(t, "buy-1", "awaiting_approval")
	for range 2 {
		refused("marking", mark("buy-1", 2, ownerSessionID), nil)
	}
	f.told(t, "intent.routed", 1)
	refused("another day", mark("buy-1", 1, ownerSessionID), executionapp.ErrPlacedAlready)
}

// TestOneTransactionFillsOneOrder marks many orders at once, that all fit the few transactions
// there are, while the matching runs beside: each transaction is one order's fill, and the
// orders marked first have them.
func TestOneTransactionFillsOneOrder(t *testing.T) {
	t.Parallel()
	const orders, trades = 8, 3
	f := newHandFixture(t)
	f.open(t, "fief-2", "9000", fiefs.ModeManual)
	for i := range orders {
		f.submit(t, "fief-2", fmt.Sprintf("buy-%d", i), execution.SideBuy, 10)
	}
	for i := range trades {
		f.bought(t, fmt.Sprintf("t-%d", i), 3, 10, "1000")
	}
	errs := make([]error, 2*orders)
	atOnce(2*orders, func(i int) {
		hand := f.newHand()
		if i < orders {
			_, errs[i] = hand.MarkPlaced(t.Context(), execution.IntentID(fmt.Sprintf("buy-%d", i)), marchDay(t, 2), ownerSessionID)
			return
		}
		_, errs[i] = hand.Match(t.Context(), manualAccount)
	})
	noErr(t, "at once", errors.Join(errs...))
	f.match(t)
	got := one[string](t, f.ledgerFixture, `
		SELECT concat_ws(' ', (SELECT count(*) FROM execution.hand_fill), (SELECT count(*) FROM execution.fill), (SELECT count(DISTINCT execution_id) FROM execution.fill),
			(SELECT count(*) FROM execution.broker_order WHERE state = 'committed'), (SELECT count(*) FROM execution.unbooked_fill),
			(SELECT trim_scale(sum(units)) FROM fiefs.holding))`)
	if got != "3 3 3 3 0 30" {
		t.Errorf("matches, fills, their transactions, orders done, fills kept and units held are %s, want 3 3 3 3 0 30", got)
	}
}

// TestCrashBetweenTheMatchAndItsFill checks that the next run books what one before matched and
// didn't book.
func TestCrashBetweenTheMatchAndItsFill(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.mark(t, "buy-1")
	f.bought(t, "7", 3, 10, "1000")
	for _, event := range []fiefsapp.EventKind{"fill.booked", "order.committed"} {
		f.outbox.fails = event
		if _, err := f.hand.Match(t.Context(), manualAccount); !errors.Is(err, errOutboxDown) {
			t.Fatalf("with %s failing: %v, want errOutboxDown", event, err)
		}
		if err := f.hand.Cancel(t.Context(), "buy-1", ownerSessionID); !errors.Is(err, executionapp.ErrMatched) {
			t.Errorf("cancelling it meanwhile: %v, want ErrMatched", err)
		}
		// Its fill is booked all the same.
		f.lost(t)
	}
	f.want(t, "buy-1", "routed filled 10 at 100 fee 1")
	f.outbox.fails = ""
	wantMatched(t, f.match(t), &executionapp.Matched{Changed: []execution.HandMatch{first(t)}})
	f.want(t, "buy-1", "routed committed 10 at 100 fee 1")
}
