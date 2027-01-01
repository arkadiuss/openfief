package main

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// What the owner says of a fill that is kept: that it isn't this fief's (D-294).

// answers says that the fill, kept under name for the fief, isn't the fief's.
func (f *ledgerFixture) answers(t *testing.T, fief fiefs.ID, name *executionapp.KeptName) executionapp.Answered {
	t.Helper()
	got, err := f.ledger.NotTheFiefs(t.Context(), fief, name, ownerSessionID)
	noErr(t, "answering for "+string(fief), err)
	return got
}

// keptFor returns the only name a fill is kept under that may be the fief's.
func (f *ledgerFixture) keptFor(t *testing.T, fief fiefs.ID) *executionapp.KeptName {
	t.Helper()
	kept, err := executionpg.New(joined(f.pool)).Unresolved(t.Context(), fief)
	noErr(t, "the kept fills", err)
	if len(kept) != 1 {
		t.Fatalf("%s has %d kept fills, want 1", fief, len(kept))
	}
	return &kept[0]
}

// outside returns the fills booked outside any fief.
func (f *ledgerFixture) outside(t *testing.T) string {
	t.Helper()
	return one[string](t, f, `SELECT COALESCE(string_agg(concat_ws(' ', account_id, execution_id, broker_order_id, side, trim_scale(units), trim_scale(price),
		trim_scale(fee), isin || '/' || symbol = $1), ', '), '') FROM execution.outside_fill`, f.in.String())
}

// answeredFill is a fill of the account's that a broker's report names buy-2 for by mistake.
type answeredFill struct {
	// change makes the report wrong, starting from one that names another order than
	// buy-2's and says all of what it traded.
	change func(o *execution.Order, f *execution.Fill)
	why    executionapp.Why
	// outside is how it is booked outside any fief once the owner answered, if it is.
	outside string
}

// answeredFills are the fills by what is wrong with their reports.
func answeredFills(t *testing.T) map[string]answeredFill {
	t.Helper()
	return map[string]answeredFill{
		"another order": {
			change: func(*execution.Order, *execution.Fill) {}, why: executionapp.WhyInvalidOrder, outside: "account-1 exec-late order-other sell 1 100 1 t",
		},
		"another account": {
			change: func(o *execution.Order, _ *execution.Fill) {
				o.Account, o.BrokerID, o.Side = "account-2", "order-buy-2", execution.SideBuy
			},
			why: executionapp.WhyInvalidOrder, outside: "account-2 exec-late order-buy-2 buy 1 100 1 t",
		},
		"a rebate for a fee": {
			change: func(_ *execution.Order, f *execution.Fill) { f.Fee = zloty(t, "-0.1") },
			why:    executionapp.WhyFee, outside: "account-1 exec-late order-other sell 1 100 -0.1 t",
		},
		"the order of buy-2, but a sale": {
			change: func(o *execution.Order, _ *execution.Fill) { o.BrokerID = "order-buy-2" },
			why:    executionapp.WhyInvalidOrder, outside: "account-1 exec-late order-buy-2 sell 1 100 1 t",
		},
		"the order of buy-2, but another instrument": {
			change: func(o *execution.Order, _ *execution.Fill) {
				o.BrokerID, o.Side, o.Instrument.Symbol = "order-buy-2", execution.SideBuy, "ELSEWHERE"
			},
			why: executionapp.WhyInvalidOrder, outside: "account-1 exec-late order-buy-2 buy 1 100 1 f",
		},
		"no time": {
			change: func(_ *execution.Order, f *execution.Fill) { f.At = time.Time{} }, why: executionapp.WhyNoTime,
		},
		"no side": {
			change: func(o *execution.Order, _ *execution.Fill) { o.Side = "" }, why: executionapp.WhyInvalidOrder,
		},
		"no instrument": {
			change: func(o *execution.Order, _ *execution.Fill) { o.Instrument = ledger.Instrument{} }, why: executionapp.WhyInvalidOrder,
		},
		"no account": {
			change: func(o *execution.Order, _ *execution.Fill) { o.Account = "" }, why: executionapp.WhyInvalidOrder,
		},
		"the execution ID of buy-1's": {
			change: func(_ *execution.Order, f *execution.Fill) { f.ID = "exec-buy-1" }, why: executionapp.WhyTaken,
		},
	}
}

// wrong opens fief-1 with buy-1 filled and buy-2 cancelled with nothing filled, and reports
// for buy-2 the fill that k is.
func (k *answeredFill) wrong(t *testing.T, f *ledgerFixture) (*execution.Order, *execution.Fill) {
	t.Helper()
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.buy(t, "fief-1", "buy-1", 1)
	buy2 := f.route(t, "fief-1", "buy-2", execution.SideBuy, 1)
	order, fill := orderOf(&buy2), f.fillOf(t, "exec-late", 1)
	_, err := f.ledger.Accept(t.Context(), buy2.ID, order)
	noErr(t, "accepting", err)
	f.confirm(t, buy2.ID, 0)
	order.BrokerID, order.Side, order.Instrument = "order-other", execution.SideSell, f.in
	k.change(order, fill)
	got, err := f.ledger.Fill(t.Context(), "buy-2", order, fill)
	noErr(t, "filling", err)
	if got.Unbooked != k.why {
		t.Fatalf("the fill is kept as %q, want %s", got.Unbooked, k.why)
	}
	return order, fill
}

// TestFillThatIsNotTheFiefs has the owner say of each kept fill that it isn't the fief's:
// it is booked on its account as it stands, or on none when it can't be, and stays a
// record; and the fief goes on only by an approval that names it (D-294).
func TestFillThatIsNotTheFiefs(t *testing.T) {
	t.Parallel()
	for name, tt := range answeredFills(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			order, fill := tt.wrong(t, f)
			kept, before := f.keptFor(t, "fief-1"), f.booked(t)
			if _, err := f.ledger.Settle(t.Context(), "buy-2"); !errors.Is(err, executionapp.ErrFillKept) {
				t.Errorf("settling over the kept fill: %v, want ErrFillKept", err)
			}
			if got := f.answers(t, "fief-1", kept); got != (executionapp.Answered{Booked: tt.outside != ""}) {
				t.Errorf("the answer did %+v, want it booked: %t", got, tt.outside != "")
			}
			if got := f.answers(t, "fief-1", kept); got != (executionapp.Answered{Repeated: true}) {
				t.Errorf("the same answer again did %+v, want nothing", got)
			}
			again, err := f.ledger.Fill(t.Context(), "buy-2", order, fill)
			noErr(t, "the same report again", err)
			if got := f.outside(t); got != tt.outside || !again.Repeated || f.booked(t) != before {
				t.Errorf("booked outside any fief: %q, want %q, the report repeated: %t, the fief's books %s, want %s", got, tt.outside, again.Repeated, f.booked(t), before)
			}
			f.wantSuspended(t, "fief-1")
			f.wantApprovedNaming(t, fill.ID)
		})
	}
}

// wantApprovedNaming checks that the answers are stored with their events, and that only
// an approval that names the fill makes fief-1 active again.
func (f *ledgerFixture) wantApprovedNaming(t *testing.T, id fiefs.FillID) {
	t.Helper()
	if n := f.fillEvents(t, "kept_fill.not_the_fiefs", id); n != 1 {
		t.Errorf("%d events tell of the answer, want 1", n)
	}
	_, err := f.ledger.Settle(t.Context(), "buy-2")
	noErr(t, "settling", err)
	approve := func(by fiefs.Approval, named ...fiefs.FillID) error {
		_, err := f.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: by, Mode: fiefs.ModeAutotrade, AnsweredFills: named})
		return err //nolint:wrapcheck // the test reads the use case's own error
	}
	for _, wrong := range [][]fiefs.FillID{nil, {"another"}, {id, "another"}, {id, id}} {
		if err := approve(newApproval(), wrong...); !errors.Is(err, executionapp.ErrByHandNotNamed) {
			t.Errorf("approving with %q named: %v, want ErrByHandNotNamed", wrong, err)
		}
	}
	by := newApproval()
	noErr(t, "approving again", approve(by, id))
	noErr(t, "by the same approval once more", approve(by, id))
	if err := approve(by); !errors.Is(err, fiefsapp.ErrApprovalUsed) {
		t.Errorf("approving without the fill by the same approval: %v, want ErrApprovalUsed", err)
	}
	if n := one[int](t, f, "SELECT count(*) FROM execution.kept_fill_answer WHERE approval_id = $1 AND session_id <> ''", string(by)); n != 1 {
		t.Errorf("%d answers are named by the approval, want 1", n)
	}
	if got := f.get(t, "fief-1").Fief; got.State != fiefs.StateActive {
		t.Errorf("fief-1 is %s, want it active", got.State)
	}
}

// TestAnswerThatIsNotTaken checks who may answer, and for what.
func TestAnswerThatIsNotTaken(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	k := answeredFills(t)["another order"]
	order, fill := k.wrong(t, f)
	f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
	kept := f.keptFor(t, "fief-1")
	if _, err := f.ledger.NotTheFiefs(t.Context(), "fief-1", kept, ""); !errors.Is(err, fiefs.ErrOwnerNeeded) {
		t.Errorf("answering without the owner: %v, want ErrOwnerNeeded", err)
	}
	if _, err := f.ledger.NotTheFiefs(t.Context(), "fief-2", kept, ownerSessionID); !errors.Is(err, executionapp.ErrNotKept) {
		t.Errorf("answering for another fief: %v, want ErrNotKept", err)
	}
	other := *kept
	other.Order = "order-none"
	if _, err := f.ledger.NotTheFiefs(t.Context(), "fief-1", &other, ownerSessionID); !errors.Is(err, executionapp.ErrNotKept) {
		t.Errorf("answering for a fill nobody reported: %v, want ErrNotKept", err)
	}
	f.exec(t, "UPDATE fiefs.fief SET reserved = reserved + 1 WHERE fief_id = 'fief-1'")
	order.BrokerID, order.Side, fill.ID = "order-buy-2", execution.SideBuy, "exec-unread"
	_, err := f.ledger.Fill(t.Context(), "buy-2", order, fill)
	noErr(t, "filling while the fief can't be read", err)
	unread := executionapp.KeptName{Fill: "exec-unread", Intent: "buy-2", Order: "order-buy-2", Account: "account-1"}
	if _, err := f.ledger.NotTheFiefs(t.Context(), "fief-1", &unread, ownerSessionID); !errors.Is(err, executionapp.ErrAwaitsRepair) {
		t.Errorf("answering for a fill that waits for the repair: %v, want ErrAwaitsRepair", err)
	}
	if got := f.outside(t); got != "" {
		t.Errorf("booked outside any fief: %s, want nothing", got)
	}
}

// ofTwo has a fill of fief-1's order reported for fief-2's intent, so that it may be of
// either.
func (f *ledgerFixture) ofTwo(t *testing.T) *executionapp.KeptName {
	t.Helper()
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
	order := f.settledOrder(t, "fief-1", "buy-1")
	f.place(t, "fief-2", "buy-2", execution.SideBuy, 10)
	order.Side, order.Instrument = execution.SideBuy, f.in
	_, err := f.ledger.Fill(t.Context(), "buy-2", order, f.fillOf(t, "exec-1", 10))
	noErr(t, "filling for the wrong intent", err)
	return f.keptFor(t, "fief-2")
}

// ofTwoOutside is the fill of ofTwo booked outside any fief.
const ofTwoOutside = "account-1 exec-1 order-buy-1 buy 10 100 1 t"

// TestAnswerWaitsForTheOtherFief answers for a fill that may be of two fiefs: it is booked
// outside them only once it is neither's, whoever is asked first.
func TestAnswerWaitsForTheOtherFief(t *testing.T) {
	t.Parallel()
	for _, order := range [][]fiefs.ID{{"fief-1", "fief-2"}, {"fief-2", "fief-1"}} {
		t.Run(string(order[0])+" first", func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			kept := f.ofTwo(t)
			if got := f.answers(t, order[0], kept); got != (executionapp.Answered{Waits: true}) || f.outside(t) != "" {
				t.Errorf("the first answer did %+v and booked %q, want it to wait for the other", got, f.outside(t))
			}
			if other := f.keptFor(t, order[1]); *other != *kept {
				t.Errorf("%+v is kept for %s, want %+v", other, order[1], kept)
			}
			if got := f.answers(t, order[1], kept); got != (executionapp.Answered{Booked: true}) || f.outside(t) != ofTwoOutside {
				t.Errorf("the second answer did %+v and booked %q, want %q", got, f.outside(t), ofTwoOutside)
			}
		})
	}
}

// TestAnswersThatComeTogether answers for one fief of a fill before the answer for the
// other is stored: it waits for that one, and books the fill.
func TestAnswersThatComeTogether(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	kept := f.ofTwo(t)
	var (
		second executionapp.Answered
		failed error
		once   sync.Once
		done   = make(chan struct{})
	)
	f.outbox.before = func(fiefsapp.EventKind) {
		once.Do(func() {
			go func() {
				defer close(done)
				second, failed = f.ledger.NotTheFiefs(t.Context(), "fief-2", kept, ownerSessionID)
			}()
			f.until(t, "SELECT EXISTS (SELECT FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock')")
		})
	}
	first := f.answers(t, "fief-1", kept)
	<-done
	noErr(t, "answering for fief-2", failed)
	if first != (executionapp.Answered{Waits: true}) || second != (executionapp.Answered{Booked: true}) || f.outside(t) != ofTwoOutside {
		t.Errorf("the answers did %+v and %+v and booked %q, want the second to book %q", first, second, f.outside(t), ofTwoOutside)
	}
}

// TestReportAfterTheAnswer has the broker report the fill of buy-2 in order after the
// owner said of a wrong report of it that it isn't the fief's: it is booked to the fief
// while nothing else has it (D-247), and kept anew, with the fief suspended, once it is
// booked outside.
func TestReportAfterTheAnswer(t *testing.T) {
	t.Parallel()
	for name, why := range map[string]executionapp.Why{"no time": "", "another order": executionapp.WhyTaken} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			k := answeredFills(t)[name]
			order, fill := k.wrong(t, f)
			f.answers(t, "fief-1", f.keptFor(t, "fief-1"))
			f.wantApprovedNaming(t, fill.ID)
			order.BrokerID, order.Side, fill.At = "order-buy-2", execution.SideBuy, f.at
			first, err := f.ledger.Fill(t.Context(), "buy-2", order, fill)
			noErr(t, "reporting it in order", err)
			again, err := f.ledger.Fill(t.Context(), "buy-2", order, fill)
			noErr(t, "reporting it in order again", err)
			if first.Repeated || first.Unbooked != why || !again.Repeated {
				t.Errorf("it is kept as %q (repeated: %t, then %t), want %q once", first.Unbooked, first.Repeated, again.Repeated, why)
			}
			f.wantSuspended(t, "fief-1")
			if why == "" {
				return
			}
			if got := f.answers(t, "fief-1", f.keptFor(t, "fief-1")); got != (executionapp.Answered{}) {
				t.Errorf("the second answer did %+v, want nothing booked", got)
			}
		})
	}
}

// TestAnsweredFillHoldsNothingBack hands a revoked fief over once the owner said that its
// only kept fill isn't its.
func TestAnsweredFillHoldsNothingBack(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	kept := f.ofTwo(t)
	_, err := f.ledger.Revoke(t.Context(), revoking("fief-1"))
	noErr(t, "revoking", err)
	if _, err = f.ledger.HandOver(t.Context(), "fief-1"); !errors.Is(err, executionapp.ErrFillKept) {
		t.Errorf("handing over: %v, want ErrFillKept", err)
	}
	f.answers(t, "fief-1", kept)
	_, err = f.ledger.HandOver(t.Context(), "fief-1")
	noErr(t, "handing over after the answer", err)
	f.keptFor(t, "fief-2")
}
