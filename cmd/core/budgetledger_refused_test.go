package main

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// refusedFill is a report of a fill, in order by itself, that is no fill of the
// order it names.
type refusedFill struct {
	// intent is what the report names, buy-2 when empty and none when none is set.
	intent execution.IntentID
	none   bool
	// change makes the report wrong, starting from the right one of buy-2, which is
	// routed and has no order yet, or of buy-1, which has one.
	change func(o *execution.Order, f *execution.Fill)
	why    executionapp.Why
	// details are the units, price, fee, its currency and whether the time is the
	// fixture's, "1 100 1 PLN true" when empty.
	details string
	// row is what is stored of it: its intent, fief, account, broker order, the
	// order's quantity and limit price, and whether its instrument is known.
	row string
}

// refusedFills are the reports by what is wrong with them. The fief trades on
// account-1.
func refusedFills(t *testing.T) map[string]refusedFill {
	t.Helper()
	euros := func(amount int64) kernel.Money {
		eur, err := kernel.ParseCurrency("EUR")
		noErr(t, "the currency", err)
		return kernel.NewMoney(kernel.NewDecimal(amount, 0), eur)
	}
	below := kernel.NewQuantity(kernel.NewDecimal(-1, 0))
	return map[string]refusedFill{
		"another account than the fief's": {
			change: func(o *execution.Order, _ *execution.Fill) { o.Account = "account-2" },
			why:    executionapp.WhyOtherAccount, row: "buy-2 fief-1 account-2 order-buy-2 1 100 t",
		},
		"an unknown intent": {intent: "buy-9", why: executionapp.WhyUnknownIntent, row: "buy-9 - account-1 order-buy-2 1 100 f"},
		"no intent":         {none: true, why: executionapp.WhyUnknownIntent, row: "- - account-1 order-buy-2 1 100 f"},
		"an unknown intent and no order": {
			intent: "buy-9", change: func(o *execution.Order, _ *execution.Fill) { *o = execution.Order{} },
			why: executionapp.WhyUnknownIntent, row: "buy-9 - - - 0 0 f",
		},
		"no account": {
			change: func(o *execution.Order, _ *execution.Fill) { o.Account = "" },
			why:    executionapp.WhyInvalidOrder, row: "buy-2 fief-1 - order-buy-2 1 100 t",
		},
		"no broker's order": {
			change: func(o *execution.Order, _ *execution.Fill) { o.BrokerID = "" },
			why:    executionapp.WhyInvalidOrder, row: "buy-2 fief-1 account-1 - 1 100 t",
		},
		"a negative quantity": {
			change: func(o *execution.Order, _ *execution.Fill) { o.Quantity = below },
			why:    executionapp.WhyInvalidOrder, row: "buy-2 fief-1 account-1 order-buy-2 - 100 t",
		},
		"a limit in another currency": {
			change: func(o *execution.Order, _ *execution.Fill) { o.Limit = euros(100) },
			why:    executionapp.WhyInvalidOrder, row: "buy-2 fief-1 account-1 order-buy-2 1 - t",
		},
		"another quantity than the intent's": {
			change: func(o *execution.Order, _ *execution.Fill) { o.Quantity = quantity(7) },
			why:    executionapp.WhyInvalidOrder, row: "buy-2 fief-1 account-1 order-buy-2 7 100 t",
		},
		"another order than the intent's": {
			intent: "buy-1", why: executionapp.WhyInvalidOrder, row: "buy-1 fief-1 account-1 order-buy-2 1 100 t",
		},
		"another intent's order": {
			change: func(o *execution.Order, _ *execution.Fill) { o.BrokerID = "order-buy-1" },
			why:    executionapp.WhyInvalidOrder, row: "buy-2 fief-1 account-1 order-buy-1 1 100 t",
		},
		"another currency than the order's": {
			change: func(o *execution.Order, f *execution.Fill) {
				o.Limit, f.Price, f.Fee = euros(100), euros(100), euros(1)
			},
			why: executionapp.WhyInvalidOrder, row: "buy-2 fief-1 account-1 order-buy-2 1 100 t", details: "1 100 1 EUR true",
		},
		"a rebate for a fee": {
			change: func(_ *execution.Order, f *execution.Fill) { f.Fee = zloty(t, "-0.1") },
			why:    executionapp.WhyFee, row: "buy-2 fief-1 account-1 order-buy-2 1 100 t", details: "1 100 -0.1 PLN true",
		},
		"a fee in another currency": {
			change: func(_ *execution.Order, f *execution.Fill) { f.Fee = euros(1) },
			why:    executionapp.WhyFee, row: "buy-2 fief-1 account-1 order-buy-2 1 100 t", details: "1 100 1 EUR true",
		},
		"no fee at all": {
			change: func(_ *execution.Order, f *execution.Fill) { f.Fee = kernel.Money{} },
			why:    executionapp.WhyFee, row: "buy-2 fief-1 account-1 order-buy-2 1 100 t", details: "1 100 0 - true",
		},
		"no time": {
			change: func(_ *execution.Order, f *execution.Fill) { f.At = time.Time{} },
			why:    executionapp.WhyNoTime, row: "buy-2 fief-1 account-1 order-buy-2 1 100 t", details: "1 100 1 PLN -",
		},
		"a time in no year there is": {
			change: func(_ *execution.Order, f *execution.Fill) { f.At = time.Date(20000, 1, 1, 0, 0, 0, 0, time.UTC) },
			why:    executionapp.WhyNoTime, row: "buy-2 fief-1 account-1 order-buy-2 1 100 t", details: "1 100 1 PLN -",
		},
		"a rebate and an unknown intent": {
			intent: "buy-9", change: func(_ *execution.Order, f *execution.Fill) { f.Fee, f.At = zloty(t, "-0.1"), time.Time{} },
			why: executionapp.WhyUnknownIntent, row: "buy-9 - account-1 order-buy-2 1 100 f", details: "1 100 -0.1 PLN -",
		},
	}
}

// report returns the report of exec-late that r is, with the right order of buy-2.
func (r *refusedFill) report(t *testing.T, f *ledgerFixture, buy2 *execution.Intent) (execution.IntentID, *execution.Order, *execution.Fill) {
	t.Helper()
	id, order, fill := buy2.ID, orderOf(buy2), f.fillOf(t, "exec-late", 1)
	if r.intent != "" || r.none {
		id = r.intent
	}
	if r.change != nil {
		r.change(order, fill)
	}
	return id, order, fill
}

// reportTwice reports the fill twice, and checks that it is said to be kept once.
func (r *refusedFill) reportTwice(t *testing.T, f *ledgerFixture, buy2 *execution.Intent) {
	t.Helper()
	for n := range 2 {
		id, order, fill := r.report(t, f, buy2)
		got, err := f.ledger.Fill(t.Context(), id, order, fill)
		noErr(t, "filling", err)
		if (got.Unbooked == r.why) != (n == 0) || got.Repeated != (n == 1) {
			t.Errorf("report %d left %+v (repeated: %t), want it kept once as %s", n, got.Outcome, got.Repeated, r.why)
		}
	}
}

// TestRefusedFillIsKeptOnce reports each wrong fill twice, with the fief's rows in
// order: it is kept once with its reason and its event, suspends the fief whose
// books miss it, changes nothing else, and doesn't stand in the way of the right report (D-247).
func TestRefusedFillIsKeptOnce(t *testing.T) {
	t.Parallel()
	for name, tt := range refusedFills(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.openWithOrder(t)
			buy2 := f.route(t, "fief-1", "buy-2", execution.SideBuy, 1)
			before, held := f.booked(t), one[int](t, f, "SELECT count(*) FROM fiefs.reservation WHERE released_at IS NULL")
			tt.reportTwice(t, f, &buy2)
			f.wantRefused(t, &tt)
			if after := f.booked(t); after != before {
				t.Errorf("a refused fill took the books from %s to %s", before, after)
			}
			state := fiefs.StateSuspended
			if tt.why == executionapp.WhyUnknownIntent {
				state = fiefs.StateActive
			}
			if got := f.get(t, "fief-1").Fief; got.State != state || len(got.Budget.Reservations()) != held {
				t.Errorf("a refused fill left the fief %s with %d reservations, want it %s with %d", got.State, len(got.Budget.Reservations()), state, held)
			}
			got, err := f.ledger.Fill(t.Context(), buy2.ID, orderOf(&buy2), f.fillOf(t, "exec-late", 1))
			noErr(t, "reporting it right", err)
			if got.Repeated || got.Unbooked != "" {
				t.Errorf("the right report left %+v (repeated: %t), want it booked", got.Outcome, got.Repeated)
			}
		})
	}
}

// wantRefused checks what is kept of exec-late, once, and its event.
func (f *ledgerFixture) wantRefused(t *testing.T, want *refusedFill) {
	t.Helper()
	row := one[string](t, f, `
		SELECT string_agg(concat_ws(' ', why, COALESCE(NULLIF(intent_id, ''), '-'), COALESCE(fief_id, '-'), COALESCE(NULLIF(account_id, ''), '-'),
			COALESCE(NULLIF(broker_order_id, ''), '-'), COALESCE(trim_scale(order_units)::text, '-'), COALESCE(trim_scale(order_limit)::text, '-'),
			isin IS NOT NULL AND symbol IS NOT NULL AND side IS NOT NULL, trim_scale(units), trim_scale(price), trim_scale(fee), COALESCE(fee_currency, '-'), COALESCE((filled_at = $1)::text, '-')), ', ')
		FROM execution.unbooked_fill WHERE execution_id = 'exec-late'`, f.at)
	details := want.details
	if details == "" {
		details = "1 100 1 PLN true"
	}
	if wanted := fmt.Sprintf("%s %s %s", want.why, want.row, details); row != wanted {
		t.Errorf("the fill is kept as %q, want %q", row, wanted)
	}
	if n := f.fillEvents(t, "fill."+string(want.why), "exec-late"); n != 1 {
		t.Errorf("%d events say the fill is kept, want 1", n)
	}
}

// TestRefusedFillIsKeptWhileItsFiefIsDamaged checks that a report that names no
// order is kept as such though the fief's rows can't be read either.
func TestRefusedFillIsKeptWhileItsFiefIsDamaged(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.openWithOrder(t)
	buy2 := f.route(t, "fief-1", "buy-2", execution.SideBuy, 1)
	f.exec(t, damages()["the fief's totals"].do...)
	tt := refusedFills(t)["no account"]
	tt.reportTwice(t, f, &buy2)
	f.wantRefused(t, &tt)
}

// TestRefusedFillIsKeptOnceWhenReportedAtOnce reports each kind of wrong fill eight
// times at once: one is kept, with one event.
func TestRefusedFillIsKeptOnceWhenReportedAtOnce(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"another account than the fief's", "an unknown intent", "another order than the intent's"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.openWithOrder(t)
			buy2 := f.route(t, "fief-1", "buy-2", execution.SideBuy, 1)
			tt := refusedFills(t)[name]
			id, order, fill := tt.report(t, f, &buy2)
			const reports = 8
			kept, errs := make([]executionapp.Why, reports), make([]error, reports)
			atOnce(reports, func(n int) {
				got, err := f.ledger.Fill(t.Context(), id, order, fill)
				kept[n], errs[n] = got.Unbooked, err
			})
			noErr(t, "filling", errors.Join(errs...))
			if n := len(slices.DeleteFunc(kept, func(w executionapp.Why) bool { return w != tt.why })); n != 1 {
				t.Errorf("%d reports kept the fill, want 1", n)
			}
			f.wantRefused(t, &tt)
		})
	}
}

// TestOnlyWhatIsNoFillFails checks that a report whose own details are invalid is
// refused with an error whatever it names, and leaves nothing.
func TestOnlyWhatIsNoFillFails(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	order := f.openWithOrder(t)
	for name, change := range map[string]func(*execution.Fill){
		"no ID":    func(x *execution.Fill) { x.ID = "" },
		"no units": func(x *execution.Fill) { x.Quantity = quantity(0) },
		"no price": func(x *execution.Fill) { x.Price = zloty(t, "0") },
	} {
		for _, id := range []execution.IntentID{"buy-1", "buy-9"} {
			fill := f.fillOf(t, "exec-late", 1)
			change(fill)
			if _, err := f.ledger.Fill(t.Context(), id, order, fill); !errors.Is(err, execution.ErrInvalidFill) {
				t.Errorf("%s, for %s: %v, want ErrInvalidFill", name, id, err)
			}
		}
	}
	if n := one[int](t, f, "SELECT count(*) FROM execution.unbooked_fill"); n != 0 {
		t.Errorf("%d fills are kept, want none", n)
	}
}
