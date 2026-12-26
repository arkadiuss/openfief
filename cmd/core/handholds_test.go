package main

import (
	"cmp"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// What isn't booked before the owner has answered (D-291).

// why is what the owner was last asked about the pair.
func (f *handFixture) why(t *testing.T, m execution.HandMatch) execution.HeldWhy {
	t.Helper()
	return execution.HeldWhy(one[string](t, f.ledgerFixture, `SELECT COALESCE((SELECT says FROM execution.hand_told
		WHERE kind = 'by_hand.held' AND says <> '' AND intent_id = $1 AND trade_id = $2 ORDER BY seq DESC LIMIT 1), '')`, string(m.Intent), string(m.Trade)))
}

// answer answers for the pair what the owner was asked last, and returns what the matching found
// after it.
func (f *handFixture) answer(t *testing.T, m execution.HandMatch, is bool) *executionapp.Matched {
	t.Helper()
	out, err := f.hand.Answer(t.Context(), m, f.why(t, m), is, ownerSessionID)
	noErr(t, "answering", err)
	return &out
}

// limited submits a purchase of n units at a limit.
func (f *handFixture) limited(t *testing.T, fief fiefs.ID, id string, n int64, limit string) {
	t.Helper()
	s := f.submission(t, fief, id, execution.SideBuy, n)
	s.Request.Limit = zloty(t, limit)
	i, err := f.ledger.Submit(t.Context(), s)
	noErr(t, "submitting", err)
	if i.State != execution.StateAwaitingApproval {
		t.Fatalf("%s is %s by %v, want it awaiting the owner", id, i.State, i.Decision.Rules)
	}
}

// state checks the state of a fief.
func (f *handFixture) state(t *testing.T, fief fiefs.ID, want fiefs.State) {
	t.Helper()
	if got := f.get(t, fief).Fief.State; got != want {
		t.Errorf("%s is %s, want it %s", fief, got, want)
	}
}

// TestLostTransactionUnderAnotherName checks that a transaction that comes back under another
// key is no second fill before the owner has said that it is another one.
func TestLostTransactionUnderAnotherName(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		same   bool
		second string
	}{
		"it is the lost one": {true, "routed"},
		"it is another one":  {false, "routed committed 10 at 100 fee 1"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newHandFixture(t)
			for _, id := range []string{"buy-1", "buy-2"} {
				f.submit(t, "fief-1", id, execution.SideBuy, 10)
				f.mark(t, execution.IntentID(id))
			}
			f.bought(t, "7", 3, 10, "1000")
			f.match(t)
			f.lost(t)
			f.bought(t, "8", 3, 10, "1000")
			back := execution.HandMatch{Intent: "buy-1", Trade: trade(t, "8")}
			for range 2 {
				wantMatched(t, f.match(t), &executionapp.Matched{Changed: []execution.HandMatch{first(t)}, Held: f.holds(back, execution.HeldLost)})
			}
			f.want(t, "buy-2", "routed")
			f.answer(t, back, tt.same)
			f.want(t, "buy-1", "routed committed 10 at 100 fee 1")
			f.want(t, "buy-2", tt.second)
			again := f.match(t)
			if lost := len(again.Changed) > 0; lost == tt.same || len(again.Held) > 0 {
				t.Errorf("after the answer, matched is %+v", again)
			}
		})
	}
}

// TestTransactionOfTwoFiefs checks that one that fits both waits for the owner, and that the
// limits tell the fiefs apart where they can.
func TestTransactionOfTwoFiefs(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.open(t, "fief-2", "5000", fiefs.ModeManual)
	f.limited(t, "fief-1", "buy-1", 10, "99")
	f.limited(t, "fief-2", "buy-2", 10, "101")
	f.limited(t, "fief-2", "buy-3", 10, "99")
	for _, id := range []execution.IntentID{"buy-1", "buy-2", "buy-3"} {
		f.mark(t, id)
	}
	f.bought(t, "7", 3, 10, "1005")
	wantMatched(t, f.match(t), &executionapp.Matched{Fills: []execution.HandMatch{{Intent: "buy-2", Trade: trade(t, "7")}}})
	f.bought(t, "8", 3, 10, "980")
	of1, of3 := execution.HandMatch{Intent: "buy-1", Trade: trade(t, "8")}, execution.HandMatch{Intent: "buy-3", Trade: trade(t, "8")}
	wantMatched(t, f.match(t), &executionapp.Matched{Held: append(f.holds(of1, execution.HeldSeveral), f.holds(of3, execution.HeldSeveral)...)})
	f.answer(t, of3, true)
	f.want(t, "buy-1", "routed")
	f.want(t, "buy-3", "routed committed 10 at 98 fee 1")
	f.state(t, "fief-1", fiefs.StateActive)
	f.state(t, "fief-2", fiefs.StateActive)
}

// TestTransactionPastTheLimit checks that it fills nothing before the owner has answered.
func TestTransactionPastTheLimit(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.mark(t, "buy-1")
	f.bought(t, "7", 3, 10, "1500")
	wantMatched(t, f.match(t), &executionapp.Matched{Held: f.holds(first(t), execution.HeldPastLimit)})
	f.want(t, "buy-1", "routed")
	f.state(t, "fief-1", fiefs.StateActive)
	f.answer(t, first(t), true)
	f.want(t, "buy-1", "routed committed 10 at 150 fee 1")
	f.state(t, "fief-1", fiefs.StateSuspended)
}

// TestTotalRoundedToGrosze checks that what an institution rounds to whole grosze at the limit
// suspends no fief, and that the fief's cost is what the import says.
func TestTotalRoundedToGrosze(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.limited(t, "fief-1", "buy-1", 3, "100.332")
	f.mark(t, "buy-1")
	f.bought(t, "7", 3, 3, "301")
	f.match(t)
	f.state(t, "fief-1", fiefs.StateActive)
	r := f.get(t, "fief-1")
	if len(r.Fief.Breaches) > 0 || len(r.Lots) != 1 || !r.Lots[0].Cost.Equal(zloty(t, "301")) {
		t.Errorf("the fief has the breaches %v and the lots %v, want none and one for 301 PLN", r.Fief.Breaches, r.Lots)
	}
	f.want(t, "buy-1", "routed committed 3 at 100.333333333333 fee 1")
	if total := one[string](t, f.ledgerFixture, "SELECT total::text FROM execution.fill"); total != "301" {
		t.Errorf("the fill's total is %s, want 301", total)
	}
}

// TestAnswerAfterTheIntentEnded checks that nobody but the owner ends an intent a transaction is
// held for, but for a halt, that the question outlives the intent, and that a yes books the fill.
func TestAnswerAfterTheIntentEnded(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(*handFixture) error{
		"a suspension": func(f *handFixture) error {
			_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
			return err //nolint:wrapcheck // the test reads the use case's own error
		},
		"a kill": func(f *handFixture) error {
			_, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{}, ownerSessionID)
			return err //nolint:wrapcheck // the test reads the use case's own error
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newHandFixture(t)
			f.held(t)
			f.exec(t, "UPDATE execution.intent SET expires_at = '2026-03-01'") // It is over (Expire).
			_, withdrawn := f.ledger.Withdraw(t.Context(), "buy-1")
			_, expired := f.ledger.Expire(t.Context(), "buy-1")
			if !errors.Is(withdrawn, executionapp.ErrHeldForOwner) || !errors.Is(expired, executionapp.ErrHeldForOwner) {
				t.Errorf("withdrawing and expiring it: %v and %v, want ErrHeldForOwner", withdrawn, expired)
			}
			f.want(t, "buy-1", "awaiting_approval")
			noErr(t, "ending", end(f))
			f.want(t, "buy-1", "released")
			wantMatched(t, f.match(t), &executionapp.Matched{Held: f.holds(first(t), execution.HeldWaiting)})
			f.told(t, "by_hand.held", 1)
			for range 2 {
				wantMatched(t, f.answer(t, first(t), true), &executionapp.Matched{})
				f.want(t, "buy-1", "released committed 10 at 100 fee 1")
			}
			f.told(t, "by_hand.the_order_late", 1)
			if r := f.get(t, "fief-1"); len(r.Lots) != 1 || !r.Lots[0].Quantity.Equal(quantity(10)) || r.Fief.State != fiefs.StateSuspended {
				t.Errorf("the fief is %s with the lots %v, want it suspended with 10 units", r.Fief.State, r.Lots)
			}
		})
	}
}

// TestAHeldIntentIsNoFailureOfTheRound checks that a round of the router leaves an intent past
// its end as it is while a transaction is held for it, reports nothing, and ends it once the
// owner said that the transaction isn't its order.
func TestAHeldIntentIsNoFailureOfTheRound(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.held(t)
	f.exec(t, "UPDATE execution.intent SET expires_at = '2026-03-01'")
	noErr(t, "a round while it is held", executionapp.NewRouter(f.ledger, nil).RouteWaiting(t.Context()))
	f.want(t, "buy-1", "awaiting_approval")
	f.answer(t, first(t), false)
	noErr(t, "a round after the answer", executionapp.NewRouter(f.ledger, nil).RouteWaiting(t.Context()))
	f.want(t, "buy-1", "released")
}

// TestAgentWithdrawsOnceNothingIsHeld checks that the agent can end its intent again after a no,
// and after the import has lost the transaction.
func TestAgentWithdrawsOnceNothingIsHeld(t *testing.T) {
	t.Parallel()
	for name, free := range map[string]func(*testing.T, *handFixture){
		"a no":               func(t *testing.T, f *handFixture) { t.Helper(); f.answer(t, first(t), false) },
		"a lost transaction": func(t *testing.T, f *handFixture) { t.Helper(); f.lost(t); f.match(t) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newHandFixture(t)
			f.held(t)
			free(t, f)
			_, err := f.ledger.Withdraw(t.Context(), "buy-1")
			noErr(t, "withdrawing", err)
			f.want(t, "buy-1", "released")
		})
	}
}

// TestDayOfThePlacing checks that a transaction on another day waits for the owner, that they can
// correct the day until one is matched, and that the matching goes by the day that stands.
func TestDayOfThePlacing(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.at = f.at.AddDate(0, 0, 10)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	correct := func(day int, by fiefsapp.OwnerSessionID) (*executionapp.Matched, error) {
		m, err := f.hand.CorrectDay(t.Context(), "buy-1", marchDay(t, day), by)
		return &m, err //nolint:wrapcheck // the test reads the use case's own error
	}
	if _, err := correct(12, ownerSessionID); !errors.Is(err, executionapp.ErrNotByHand) {
		t.Errorf("correcting the day of one that waits: %v, want ErrNotByHand", err)
	}
	_, err := f.hand.MarkPlaced(t.Context(), "buy-1", marchDay(t, 13), ownerSessionID)
	noErr(t, "marking", err)
	f.bought(t, "7", 12, 10, "1000")
	wantMatched(t, f.match(t), &executionapp.Matched{Held: f.holds(first(t), execution.HeldOtherDay)})
	if _, err = correct(12, ""); !errors.Is(err, fiefs.ErrOwnerNeeded) {
		t.Errorf("without the owner: %v, want ErrOwnerNeeded", err)
	}
	if _, err = correct(20, ownerSessionID); !errors.Is(err, executionapp.ErrPlacedDay) {
		t.Errorf("a day to come: %v, want ErrPlacedDay", err)
	}
	m, err := correct(12, ownerSessionID)
	noErr(t, "correcting", err)
	wantMatched(t, m, &executionapp.Matched{Fills: []execution.HandMatch{first(t)}})
	f.want(t, "buy-1", "routed committed 10 at 100 fee 1")
	f.told(t, "by_hand.day_corrected", 1)
	if _, err = correct(13, ownerSessionID); !errors.Is(err, executionapp.ErrMatched) {
		t.Errorf("correcting it after the match: %v, want ErrMatched", err)
	}
}

// TestInstrumentOfAFillByHand checks that the import's symbol doesn't matter, that the fill is
// booked under the intent's, and that a purchase in another currency isn't its fill by itself.
func TestInstrumentOfAFillByHand(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.mark(t, "buy-1")
	eur, err := kernel.ParseCurrency("EUR")
	noErr(t, "the currency", err)
	euro := func(n int64) kernel.Money { return kernel.NewMoney(kernel.NewDecimal(n, 0), eur) }
	inEuro, err := ledger.NewBuy(imported(t, "6", 3), f.in, quantity(10), euro(900), euro(1))
	noErr(t, "the purchase in euro", err)
	f.imported(t, inEuro)
	wantMatched(t, f.match(t), &executionapp.Matched{Held: f.holds(execution.HandMatch{Intent: "buy-1", Trade: trade(t, "6")}, execution.HeldOtherCurrency)})
	f.state(t, "fief-1", fiefs.StateActive)
	theirs := f.in
	theirs.Symbol = "ELSE"
	tx, err := ledger.NewBuy(imported(t, "7", 3), theirs, quantity(10), zloty(t, "1000"), zloty(t, "1"))
	noErr(t, "the purchase", err)
	f.imported(t, tx)
	wantMatched(t, f.match(t), &executionapp.Matched{Fills: []execution.HandMatch{first(t)}})
	if r := f.get(t, "fief-1"); len(r.Lots) != 1 || r.Lots[0].Instrument != f.in || r.Fief.State != fiefs.StateActive {
		t.Errorf("the fief is %s with the lots %v, want it active with the intent's instrument", r.Fief.State, r.Lots)
	}
}

// TestAnOrderPlacedByHandIsNoUnwatchedOne has an order that the owner placed by hand
// stand as filled in part: the rest isn't open at a broker that
// OpenFief should watch.
func TestAnOrderPlacedByHandIsNoUnwatchedOne(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.mark(t, "buy-1")
	f.bought(t, "7", 3, 10, "1000")
	f.match(t)
	is := func(state string) {
		t.Helper()
		_, err := f.pool.Exec(t.Context(), "UPDATE execution.broker_order SET state = $1 WHERE intent_id = 'buy-1'", state)
		noErr(t, "the order's state", err)
	}
	is("partially_filled")
	defer is("committed") // as the audit log has it
	f.want(t, "buy-1", "routed partially_filled 10 at 100 fee 1")
	if open, err := executionpg.New(joined(f.pool)).OpenOrdersByAccount(t.Context()); err != nil || len(open) != 0 {
		t.Errorf("the open orders are %v, %v; want none", open, err)
	}
	noticesOf(t, f.ledgerFixture, nil, noTroubles{}, func() time.Time { return f.at }).wantOpen(t)
}

// TestLostTransactionOnAnotherDay checks that one that comes back dated a day later fills no
// second order by itself, and that the audit entry of the owner's yes names it.
func TestLostTransactionOnAnotherDay(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	for _, id := range []string{"buy-1", "buy-2"} {
		f.submit(t, "fief-1", id, execution.SideBuy, 10)
		f.mark(t, execution.IntentID(id))
	}
	f.bought(t, "7", 3, 10, "1000")
	f.match(t)
	f.lost(t)
	f.bought(t, "8", 4, 10, "1000")
	back := execution.HandMatch{Intent: "buy-1", Trade: trade(t, "8")}
	wantMatched(t, f.match(t), &executionapp.Matched{Changed: []execution.HandMatch{first(t)}, Held: f.holds(back, execution.HeldLost)})
	f.answer(t, back, true)
	f.want(t, "buy-2", "routed")
	if n := one[int](t, f.ledgerFixture, `
		SELECT count(*) FROM river.river_job
		WHERE kind = 'identity.audit_entry' AND args::text LIKE '%'||$1||'%' AND args::text LIKE '%routed%' AND args::text LIKE '%buy-1%'`, string(back.Trade)); n != 1 {
		t.Errorf("%d audit entries name the transaction that the owner said is the order, want 1", n)
	}
}

// TestQuestionOfAnotherFiefStaysOpen checks that a transaction the owner was asked about for one
// fief's intent isn't given to another fief's order, marked after that, before they answer: also
// when a suspension or a kill has ended the intent.
func TestQuestionOfAnotherFiefStaysOpen(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		ended, is     bool
		first, second string
	}{
		"it is the first's":         {is: true, first: "routed committed 10 at 100 fee 1", second: "routed"},
		"it isn't":                  {first: "awaiting_approval", second: "routed committed 10 at 100 fee 1"},
		"it isn't, ended meanwhile": {ended: true, first: "released", second: "routed committed 10 at 100 fee 1"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newHandFixture(t)
			f.open(t, "fief-2", "5000", fiefs.ModeManual)
			f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
			f.bought(t, "7", 3, 10, "1000")
			wantMatched(t, f.match(t), &executionapp.Matched{Held: f.holds(first(t), execution.HeldWaiting)})
			if tt.ended {
				_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
				noErr(t, "suspending", err)
			}
			f.submit(t, "fief-2", "buy-2", execution.SideBuy, 10)
			both := append(f.holds(execution.HandMatch{Intent: "buy-2", Trade: trade(t, "7")}, execution.HeldSeveral), f.holds(first(t), execution.HeldWaiting)...)
			shown, err := f.hand.Fitting(t.Context(), "buy-2", marchDay(t, 2))
			noErr(t, "looking", err)
			bySubject := func(a, b execution.HeldTrade) int { return cmp.Compare(a.Intent, b.Intent) }
			slices.SortFunc(shown.Held, bySubject)
			slices.SortFunc(both, bySubject)
			if len(shown.Fills) > 0 || !slices.Equal(shown.Held, both) {
				t.Errorf("before the marking %+v is shown, want both questions", shown)
			}
			f.mark(t, "buy-2")
			f.want(t, "buy-2", "routed")
			f.told(t, "by_hand.held", 2)
			f.answer(t, first(t), tt.is)
			f.want(t, "buy-1", tt.first)
			f.want(t, "buy-2", tt.second)
		})
	}
}
