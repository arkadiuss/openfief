package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// confirms is the n-th confirmation the connector received of an order's cancel,
// n seconds after the clock by the broker's time, with filled units filled.
func (f *ledgerFixture) confirms(n, filled int64) *executionapp.Cancellation {
	return &executionapp.Cancellation{Event: execution.EventCancel, Confirmation: execution.Confirmation{
		Filled: quantity(filled), Reference: fmt.Sprintf("cancel-%d", n), Received: n,
		// Finer than the database keeps.
		At: f.at.Add(time.Duration(n)*time.Second + 123*time.Nanosecond),
	}}
}

// confirm reports confirmations of the cancel of the intent id, the first
// received being 1.
func (f *ledgerFixture) confirm(t *testing.T, id execution.IntentID, filled ...int64) {
	t.Helper()
	for n, units := range filled {
		_, err := f.ledger.ConfirmCancel(t.Context(), id, f.confirms(int64(n+1), units))
		noErr(t, "confirming the cancel", err)
	}
}

// reservedFor is what a fief holds for an order of 10 units whose cancel confirmed
// filled units at once.
func (f *ledgerFixture) reservedFor(t *testing.T, filled int64) string {
	t.Helper()
	fief := fiefs.ID(fmt.Sprintf("fief-like-%d", filled))
	f.open(t, fief, "5000", fiefs.ModeAutotrade)
	f.confirm(t, f.place(t, fief, string(fief), execution.SideBuy, 10), filled)
	return f.usage(t, fief)
}

// TestCorrectionDownThenUpFreesUnitsOnce corrects a cancel's confirmation down, up
// and down again: each unit is released once and none is held again, whatever is
// delivered twice or late (D-279).
func TestCorrectionDownThenUpFreesUnitsOnce(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	atFive, atThree, atTwo := f.reservedFor(t, 5), f.reservedFor(t, 3), f.reservedFor(t, 2)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 10)
	for n, step := range []struct {
		filled    int64
		usage     string
		reconcile bool
	}{{5, atFive, false}, {3, atThree, false}, {5, atThree, true}, {3, atThree, true}, {2, atTwo, true}, {2, atTwo, true}, {4, atTwo, true}} {
		f.deliverTwice(t, i, n, step.filled)
		if usage := f.usage(t, "fief-1"); usage != step.usage {
			t.Errorf("confirmation %d of %d units left usage %s, want %s", n, step.filled, usage, step.usage)
		}
		if marked := one[bool](t, f, "SELECT for_reconciler FROM execution.broker_order WHERE intent_id = 'buy-1'"); marked != step.reconcile {
			t.Errorf("confirmation %d: marked for the reconciler: %t", n, marked)
		}
	}
	late := f.confirms(1, 9)
	late.Confirmation.Reference, late.Confirmation.Received = "cancel-late", 50
	if _, err := f.ledger.ConfirmCancel(t.Context(), i, late); !errors.Is(err, execution.ErrStaleConfirmation) {
		t.Errorf("an older confirmation: %v, want ErrStaleConfirmation", err)
	}
	stored := one[[]string](t, f, "SELECT array_agg(trim_scale(filled)::text ORDER BY seq) FROM execution.confirmation WHERE intent_id = 'buy-1'")
	if diff := cmp.Diff([]string{"5", "3", "5", "3", "2", "2", "4"}, stored); diff != "" {
		t.Errorf("the confirmations (-want +got):\n%s", diff)
	}
	if n := f.intentEvents(t, "order.corrected"); n != 6 {
		t.Errorf("%d events say the order was corrected, want 6", n)
	}
	f.wantCorrectedFills(t, i)
}

// deliverTwice delivers confirmation n of the cancel twice, and checks that it
// counts once, as a correction unless it is the first.
func (f *ledgerFixture) deliverTwice(t *testing.T, i execution.IntentID, n int, filled int64) {
	t.Helper()
	c := f.confirms(int64(n+1), filled)
	for again := range 2 {
		// Delivered again, it gets a receive sequence of its own.
		c.Confirmation.Received += int64(again * 100)
		got, err := f.ledger.ConfirmCancel(t.Context(), i, c)
		noErr(t, "confirming", err)
		if got.Repeated != (again == 1) || (got.Correction != nil) != (again == 0 && n > 0) {
			t.Errorf("confirmation %d, delivery %d: repeated %t, corrected %t", n, again, got.Repeated, got.Correction != nil)
		}
	}
}

// intentEvents counts the events of a kind that name buy-1.
func (f *ledgerFixture) intentEvents(t *testing.T, kind string) int {
	t.Helper()
	return one[int](t, f, "SELECT count(*) FROM river.river_job WHERE args->'event'->>'Kind' = $1 AND args->'event'->>'Intent' = 'buy-1'", kind)
}

// wantCorrectedFills books the 4 units the last confirmation left: 2 are held for,
// and the others past the reservation, which suspends the fief.
func (f *ledgerFixture) wantCorrectedFills(t *testing.T, i execution.IntentID) {
	t.Helper()
	got, err := f.fill(t, i, f.fillOf(t, "exec-1", 2))
	noErr(t, "filling what is held", err)
	if len(got.Booking.Breaches) != 0 {
		t.Errorf("the fill that is held for breached %v", got.Booking.Breaches)
	}
	rest := f.fillOf(t, "exec-2", 2)
	rest.Fee = zloty(t, "0")
	if got, err = f.fill(t, i, rest); err != nil || !slices.Equal(got.Booking.Breaches, []fiefs.Breach{fiefs.BreachPastReservation}) {
		t.Errorf("the units released before breached %v, %v, want past_reservation alone", got.Booking.Breaches, err)
	}
	_, err = f.ledger.Settle(t.Context(), i)
	noErr(t, "settling", err)
	if usage := f.usage(t, "fief-1"); !strings.HasPrefix(usage, "0 400 ") {
		t.Errorf("settled, usage is %s, want nothing reserved and the cost of 4 units", usage)
	}
	f.exec(t, "UPDATE execution.broker_order SET confirmed_filled = 9 WHERE intent_id = 'buy-1'")
	if _, err = f.ledger.ConfirmCancel(t.Context(), i, f.confirms(8, 4)); !errors.Is(err, executionapp.ErrCorrupt) {
		t.Errorf("an order that disagrees with its last confirmation: %v, want ErrCorrupt", err)
	}
}

// TestCorrectionRacingAFillAddsUp reports a correction and a fill of an order at
// once, each twice: whichever is first, both count once and nothing stays held.
func TestCorrectionRacingAFillAddsUp(t *testing.T) {
	t.Parallel()
	const runs = 20
	f := newLedgerFixture(t)
	for run := range runs {
		fief := fiefs.ID(fmt.Sprintf("fief-%d", run))
		f.open(t, fief, "5000", fiefs.ModeAutotrade)
		i := f.place(t, fief, string(fief)+"-buy", execution.SideBuy, 10)
		f.confirm(t, i, 5)
		// To the fill's 3 units, or below them: then either the correction comes first
		// and the fill breaches, or it is refused.
		corrected := int64(3 - run%2)
		var errs [4]error
		var fills [2]executionapp.Booked
		atOnce(len(errs), func(n int) {
			if n < 2 {
				_, errs[n] = f.ledger.ConfirmCancel(t.Context(), i, f.confirms(2, corrected))
				return
			}
			fills[n-2], errs[n] = f.fill(t, i, f.fillOf(t, fmt.Sprintf("exec-%d", run), 3))
		})
		noErr(t, "filling", errors.Join(errs[2:]...))
		refused := errors.Is(errs[0], execution.ErrCorrectionBounds) && errors.Is(errs[1], execution.ErrCorrectionBounds)
		if err := errors.Join(errs[:2]...); err != nil && (corrected == 3 || !refused) {
			t.Errorf("run %d: correcting to %d: %v", run, corrected, err)
		}
		if fills[0].Repeated == fills[1].Repeated {
			t.Errorf("run %d: both fills repeated: %t", run, fills[0].Repeated)
		}
		if refused {
			// The broker's first figure stands, and its other 2 units never come.
			_, err := f.ledger.SettleAtBooked(t.Context(), i, ownerSessionID)
			noErr(t, "settling at what is booked", err)
		} else {
			_, err := f.ledger.Settle(t.Context(), i)
			noErr(t, "settling", err)
		}
		f.wantThreeBooked(t, fief, corrected == 2 || refused)
	}
}

// succeeded counts the calls that succeeded, and checks that the others failed
// with want.
func succeeded(t *testing.T, errs []error, want error) int {
	t.Helper()
	n := 0
	for _, err := range errs {
		if err == nil {
			n++
		} else if !errors.Is(err, want) {
			t.Errorf("%v, want %v", err, want)
		}
	}
	return n
}

// wantThreeBooked checks that the fief holds three units and nothing more, and is
// suspended if a fill breached or the owner settled the order.
func (f *ledgerFixture) wantThreeBooked(t *testing.T, fief fiefs.ID, suspended bool) {
	t.Helper()
	r := f.get(t, fief)
	usage := r.Fief.Budget.Usage()
	if !usage.Reserved.IsZero() || !usage.Cost.Amount().Equal(zloty(t, "300").Amount()) || len(r.Fief.Budget.Reservations()) != 0 {
		t.Errorf("%s: usage is %s with %d reservations, want the cost of 3 units alone", fief, f.usage(t, fief), len(r.Fief.Budget.Reservations()))
	}
	if want := map[bool]fiefs.State{true: fiefs.StateSuspended, false: fiefs.StateActive}[suspended]; r.Fief.State != want {
		t.Errorf("%s: the fief is %s, want %s", fief, r.Fief.State, want)
	}
}

// TestSettlingAtBookedRacingAFill settles an order whose confirmed fill is missing
// while that fill comes, each twice: the fill is booked once and the order's
// reservation released once, whichever is first (D-279).
func TestSettlingAtBookedRacingAFill(t *testing.T) {
	t.Parallel()
	const runs = 20
	f := newLedgerFixture(t)
	for run := range runs {
		fief := fiefs.ID(fmt.Sprintf("fief-%d", run))
		f.open(t, fief, "5000", fiefs.ModeAutotrade)
		i := f.place(t, fief, string(fief)+"-buy", execution.SideBuy, 10)
		f.confirm(t, i, 3)
		var errs [4]error
		var fills [2]executionapp.Booked
		atOnce(len(errs), func(n int) {
			if n < 2 {
				_, errs[n] = f.ledger.SettleAtBooked(t.Context(), i, ownerSessionID)
				return
			}
			fills[n-2], errs[n] = f.fill(t, i, f.fillOf(t, fmt.Sprintf("exec-%d", run), 3))
		})
		noErr(t, "filling", errors.Join(errs[2:]...))
		if fills[0].Repeated == fills[1].Repeated {
			t.Errorf("run %d: both fills repeated: %t", run, fills[0].Repeated)
		}
		settled := succeeded(t, errs[:2], execution.ErrNothingMissing)
		if settled > 1 {
			t.Errorf("run %d: the order was settled %d times", run, settled)
		}
		_, err := f.ledger.Settle(t.Context(), i)
		noErr(t, "settling after the fill", err)
		f.wantThreeBooked(t, fief, settled == 1)
	}
}

// TestOwnerSettlesAtWhatIsBooked settles an order at none and at some of what its
// cancel confirmed: it takes the owner, ends the order and frees the rest, and the
// missing fill is still booked if it comes.
func TestOwnerSettlesAtWhatIsBooked(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		booked int64
		states string
	}{"nothing": {0, "released cancelled"}, "some": {1, "routed committed"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 10)
			f.confirm(t, i, 3)
			if tt.booked > 0 {
				_, err := f.fill(t, i, f.fillOf(t, "exec-1", tt.booked))
				noErr(t, "filling", err)
			}
			f.settleThree(t, i, tt.booked)
			f.wantEnded(t, tt.states)
			late, err := f.fill(t, i, f.fillOf(t, "exec-late", 3-tt.booked))
			noErr(t, "filling late", err)
			if !slices.Contains(late.Booking.Breaches, fiefs.BreachPastReservation) || slices.Contains(late.Booking.Breaches, fiefs.BreachPastOrder) {
				t.Errorf("the missing fill breached %v, want past_reservation and not past_order", late.Booking.Breaches)
			}
		})
	}
}

// settleThree settles the order of i, whose cancel confirmed 3 units and which has
// booked of them, and checks that it takes the owner, once.
func (f *ledgerFixture) settleThree(t *testing.T, i execution.IntentID, booked int64) {
	t.Helper()
	if _, err := f.ledger.SettleAtBooked(t.Context(), i, ""); !errors.Is(err, fiefs.ErrOwnerNeeded) {
		t.Errorf("settling without the owner: %v, want ErrOwnerNeeded", err)
	}
	got, err := f.ledger.SettleAtBooked(t.Context(), i, ownerSessionID)
	noErr(t, "settling", err)
	if s := got.Settlement; !s.Booked.Equal(quantity(booked)) || !s.Confirmed.Equal(quantity(3)) || !s.Difference.Equal(quantity(3-booked)) {
		t.Errorf("with %d units booked, the settlement found other figures", booked)
	}
	if _, err = f.ledger.SettleAtBooked(t.Context(), i, ownerSessionID); !errors.Is(err, execution.ErrNothingMissing) {
		t.Errorf("settling again: %v, want ErrNothingMissing", err)
	}
}

// wantEnded checks the states of buy-1 and its order, that nothing of it is
// reserved, and that one event names the owner's session.
func (f *ledgerFixture) wantEnded(t *testing.T, states string) {
	t.Helper()
	if got := one[string](t, f, "SELECT i.state || ' ' || o.state FROM execution.intent i JOIN execution.broker_order o USING (intent_id) WHERE o.settled"); got != states {
		t.Errorf("the intent and its order are %s, want %s", got, states)
	}
	r := f.get(t, "fief-1")
	if n := len(r.Fief.Budget.Reservations()); n != 0 {
		t.Errorf("%d reservations are open, want none", n)
	}
	n := one[int](t, f, "SELECT count(*) FROM river.river_job WHERE args->'event'->>'Kind' = 'order.settled_at_booked' AND args->'event'->>'Session' = $1", string(ownerSessionID))
	if n != 1 {
		t.Errorf("%d events name the owner's session, want 1", n)
	}
}

// TestCorrectionAfterTheReleaseIsSettled checks that an order released with
// nothing filled, which the broker then confirms filled after all, holds nothing
// again and can be settled at what is booked.
func TestCorrectionAfterTheReleaseIsSettled(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.confirm(t, i, 0)
	_, err := f.ledger.Settle(t.Context(), i)
	noErr(t, "settling", err)
	_, err = f.ledger.ConfirmCancel(t.Context(), i, f.confirms(2, 2))
	noErr(t, "correcting", err)
	if got := f.usage(t, "fief-1"); got != "0 0 0 0" {
		t.Errorf("usage is %s, want nothing held again", got)
	}
	_, err = f.ledger.SettleAtBooked(t.Context(), i, ownerSessionID)
	noErr(t, "settling at what is booked", err)
	f.wantEnded(t, "released cancelled")
}

// waiting opens fief-1 in approve_each mode with the intent buy-1 awaiting the
// owner.
func (f *ledgerFixture) waiting(t *testing.T) {
	t.Helper()
	f.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 2)
}

// quoteAt makes the instrument's quote price PLN.
func (f *ledgerFixture) quoteAt(t *testing.T, price string) {
	t.Helper()
	f.sources.market.Quote = &fiefs.Quote{Price: zloty(t, price), Basis: fiefs.QuoteSession}
}

// TestRulesAreCheckedAgainAtApproval approves an intent that waited: the rules
// that denied it are stored and its reservation released, an allow is stored and
// routes it, and it waits on while they can't be read (D-277).
func TestRulesAreCheckedAgainAtApproval(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		quote, usage, row string
		state             execution.State
		rules             []execution.RuleID
	}{
		"denied":  {quote: "200", usage: "0 0 0 0", row: "allow then deny price-band", state: execution.StateReleased, rules: []execution.RuleID{execution.RulePriceBand}},
		"allowed": {quote: "101", usage: "202 0 0 0", row: "allow then allow", state: execution.StateRouted},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.waiting(t)
			f.quoteAt(t, tt.quote)
			f.wantWaitingWhileDown(t)
			by := newApproval()
			got, err := f.ledger.Approve(t.Context(), "buy-1", by)
			noErr(t, "approving", err)
			if got.Result.Intent.State != tt.state || (tt.rules != nil && !slices.Equal(got.Result.Intent.RoutingDecision.Rules, tt.rules)) || len(got.Released) != len(tt.rules) {
				t.Errorf("the approval left the intent %s by %v and released %v, want %s", got.Result.Intent.State, got.Result.Intent.RoutingDecision.Rules, got.Released, tt.state)
			}
			// The first decision stays as it was.
			row := one[string](t, f, `SELECT concat_ws(' then ', d.outcome, r.outcome || CASE WHEN r.outcome = 'deny' THEN ' ' || array_to_string(r.rules, ',') ELSE '' END)
				FROM execution.routing_decision r JOIN execution.policy_decision d USING (intent_id)`)
			if usage := f.usage(t, "fief-1"); usage != tt.usage || row != tt.row {
				t.Errorf("usage is %s and the decisions %q, want %s and %q", usage, row, tt.usage, tt.row)
			}
			f.wantApprovedOnce(t, tt.state, by)
		})
	}
}

// wantWaitingWhileDown approves buy-1 with each source of the rules down, and
// checks that it keeps waiting with its reservation.
func (f *ledgerFixture) wantWaitingWhileDown(t *testing.T) {
	t.Helper()
	for _, down := range []string{"policy", "market"} {
		f.sources.down = down
		if _, err := f.ledger.Approve(t.Context(), "buy-1", newApproval()); !errors.Is(err, executionapp.ErrUnavailable) {
			t.Errorf("approving with the %s down: %v, want ErrUnavailable", down, err)
		}
	}
	f.sources.down = ""
	if got := f.usage(t, "fief-1"); got != "202 0 0 0" {
		t.Errorf("usage is %s before the approval, want 202 reserved", got)
	}
}

// wantApprovedOnce checks that the approval by of buy-1 again changes nothing and
// says what came of it, that another one is refused, and that one event says what
// the approval made of it.
func (f *ledgerFixture) wantApprovedOnce(t *testing.T, state execution.State, by fiefs.Approval) {
	t.Helper()
	before := f.everything(t)
	again, err := f.ledger.Approve(t.Context(), "buy-1", by)
	noErr(t, "approving again", err)
	if !again.Repeated || again.Result.Intent.State != state || (again.Result.Outcome == execution.ApprovalRouted) != (state == execution.StateRouted) {
		t.Errorf("the approval again came out as %s of an intent %s (repeated: %t), want it repeated and %s", again.Result.Outcome, again.Result.Intent.State, again.Repeated, state)
	}
	if diff := cmp.Diff(before, f.everything(t)); diff != "" {
		t.Errorf("the approval again wrote something (-before +after):\n%s", diff)
	}
	if _, err := f.ledger.Approve(t.Context(), "buy-1", newApproval()); !errors.Is(err, execution.ErrTransition) {
		t.Errorf("approving again: %v, want ErrTransition", err)
	}
	if n := f.intentEvents(t, "intent."+string(state)); n != 1 {
		t.Errorf("%d events say the intent is %s, want 1", n, state)
	}
}

// TestTwoApprovalsOfOneIntentCountOnce approves an intent eight times at once,
// with the rules allowing and denying it: one approval takes effect, and a denied
// one releases the reservation once.
func TestTwoApprovalsOfOneIntentCountOnce(t *testing.T) {
	t.Parallel()
	for state, tt := range map[execution.State]struct{ quote, usage string }{
		execution.StateRouted: {"100", "202 0 0 0"}, execution.StateReleased: {"200", "0 0 0 0"},
	} {
		t.Run(string(state), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.waiting(t)
			f.quoteAt(t, tt.quote)
			const approvals = 8
			errs, by, taken := make([]error, approvals), newApproval(), make([]bool, approvals)
			atOnce(approvals, func(n int) {
				got, err := f.ledger.Approve(t.Context(), "buy-1", by)
				errs[n], taken[n] = err, !got.Repeated
			})
			noErr(t, "approving", errors.Join(errs...))
			if n := len(slices.DeleteFunc(taken, func(b bool) bool { return !b })); n != 1 {
				t.Errorf("%d approvals took effect, want 1", n)
			}
			if n := one[int](t, f, "SELECT count(*) FROM execution.routing_decision"); n != 1 {
				t.Errorf("%d routing decisions are stored, want 1", n)
			}
			f.wantApprovedOnce(t, state, by)
			if usage := f.usage(t, "fief-1"); usage != tt.usage {
				t.Errorf("usage is %s, want %s", usage, tt.usage)
			}
		})
	}
}

// everything is every row of the ledger's tables and of the outbox, with the
// transaction that wrote it, so that a row written again as it was shows too. The attempts
// to send an intent aren't in it: they stay whatever comes of one.
func (f *ledgerFixture) everything(t *testing.T) string {
	t.Helper()
	return one[string](t, f, `
		SELECT string_agg(concat_ws(' ', schemaname, tablename, query_to_xml(format('SELECT t.xmin, t.* FROM %I.%I t ORDER BY t::text', schemaname, tablename), nulls => true, tableforest => true, targetns => '')::text),
			E'\n' ORDER BY schemaname, tablename)
		FROM pg_tables WHERE (schemaname IN ('fiefs', 'execution') AND tablename <> 'attempt') OR tablename = 'river_job'`)
}

// TestApprovalNotTakenWritesNothing approves an intent while a rule's data is
// missing: every table stays as it was, the caller learns what was missing, and a
// second approval works once the data is there (D-277).
func TestApprovalNotTakenWritesNothing(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		lose func(*executionapp.Market)
		want []execution.Missing
	}{
		"no quote": {func(m *executionapp.Market) { m.Quote = nil }, []execution.Missing{{Rule: execution.RulePriceBand, Data: execution.DataQuote}}},
		"a quote too old": {
			func(m *executionapp.Market) {
				m.Quote = &fiefs.Quote{Price: m.Quote.Price, Basis: fiefs.QuoteLastClose, AgeTradingDays: 6}
			},
			[]execution.Missing{{Rule: execution.RulePriceBand, Data: execution.DataQuoteTooOld, AgeTradingDays: 6}},
		},
		"no turnover": {func(m *executionapp.Market) { m.Turnover = nil }, []execution.Missing{{Rule: execution.RuleMinimumLiquidity, Data: execution.DataTurnover}}},
		"neither": {func(m *executionapp.Market) { *m = executionapp.Market{} }, []execution.Missing{
			{Rule: execution.RulePriceBand, Data: execution.DataQuote}, {Rule: execution.RuleMinimumLiquidity, Data: execution.DataTurnover},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.waiting(t)
			market, before := f.sources.market, f.everything(t)
			tt.lose(&f.sources.market)
			got, err := f.ledger.Approve(t.Context(), "buy-1", newApproval())
			noErr(t, "approving", err)
			if got.Result.Outcome != execution.ApprovalNotTaken || got.Result.Intent.State != execution.StateAwaitingApproval {
				t.Errorf("the approval came out as %s and left the intent %s, want it not taken", got.Result.Outcome, got.Result.Intent.State)
			}
			if diff := cmp.Diff(tt.want, got.Result.Missing); diff != "" {
				t.Errorf("what was missing (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(before, f.everything(t)); diff != "" {
				t.Errorf("the approval wrote something (-before +after):\n%s", diff)
			}
			f.sources.market = market
			by := newApproval()
			got, err = f.ledger.Approve(t.Context(), "buy-1", by)
			noErr(t, "approving again", err)
			if got.Result.Outcome != execution.ApprovalRouted {
				t.Errorf("the second approval came out as %s, want it routed", got.Result.Outcome)
			}
			f.wantApprovedOnce(t, execution.StateRouted, by)
		})
	}
}

// TestShortTurnoverDeniesAnApproval checks that an instrument with too few days
// traded isn't taken for one whose days couldn't be read (D-273).
func TestShortTurnoverDeniesAnApproval(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.waiting(t)
	f.sources.market.Turnover = &execution.Turnover{}
	got, err := f.ledger.Approve(t.Context(), "buy-1", newApproval())
	noErr(t, "approving", err)
	if got.Result.Outcome != execution.ApprovalDenied || !slices.Equal(got.Result.Intent.RoutingDecision.Rules, []execution.RuleID{execution.RuleMinimumLiquidity}) {
		t.Errorf("the approval came out as %s by %v, want it denied for its liquidity", got.Result.Outcome, got.Result.Intent.RoutingDecision.Rules)
	}
}

// TestDecisionsKeepTheirQuote checks that each decision reads back with the quote
// its price band judged: the one it was sent on, the one it was approved on, and
// that of an intent the rules or the lease rejected (D-278).
func TestDecisionsKeepTheirQuote(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	sent := &fiefs.Quote{Price: zloty(t, "100.5"), Basis: fiefs.QuoteLastClose, AgeTradingDays: 1, Tick: kernel.NewDecimal(5, -2)}
	approved := &fiefs.Quote{Price: zloty(t, "101"), Basis: fiefs.QuoteLastCloseInSession, AgeTradingDays: 2}
	f.sources.market.Quote = sent
	f.waiting(t)
	_, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "too-big", execution.SideBuy, 48))
	noErr(t, "submitting too much", err)
	f.sources.market.Quote = approved
	_, err = f.ledger.Approve(t.Context(), "buy-1", newApproval())
	noErr(t, "approving", err)
	old := &fiefs.Quote{Price: zloty(t, "100"), Basis: fiefs.QuoteLastClose, AgeTradingDays: 6}
	f.sources.market.Quote = old
	_, err = f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "stale", execution.SideBuy, 1))
	noErr(t, "submitting with an old quote", err)
	f.sources.market.Quote = nil
	far := f.submission(t, "fief-1", "unquoted", execution.SideBuy, 1)
	_, err = f.ledger.Submit(t.Context(), far)
	noErr(t, "submitting with no quote", err)
	for _, tt := range []struct {
		intent          execution.IntentID
		first, approval fiefs.Quote
	}{{"buy-1", *sent, *approved}, {"too-big", *sent, fiefs.Quote{}}, {"stale", *old, fiefs.Quote{}}, {"unquoted", fiefs.Quote{}, fiefs.Quote{}}} {
		p, err := executionpg.New(joined(f.pool)).Intent(t.Context(), tt.intent)
		noErr(t, "reading the intent", err)
		if diff := cmp.Diff([]fiefs.Quote{tt.first, tt.approval}, []fiefs.Quote{p.Intent.Decision.BandQuote, p.Intent.RoutingDecision.BandQuote}); diff != "" {
			t.Errorf("%s: the quotes (-want +got):\n%s", tt.intent, diff)
		}
	}
}
