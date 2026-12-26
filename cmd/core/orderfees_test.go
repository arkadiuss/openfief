package main

import (
	"context"
	"errors"
	"slices"
	"testing"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// onePercent is a synthetic fee schedule, no real broker's: 1% of what an execution is worth.
type onePercent struct{}

// Fee returns the hundredth part of units at price.
func (onePercent) Fee(units kernel.Quantity, price kernel.Money) (kernel.Money, error) {
	return price.Mul(units.Decimal()).Mul(kernel.NewDecimal(1, -2)), nil
}

// TestFillIsJudgedByItsOrdersFees books the fills of a buy and of a sale whose whole fee the
// broker charges with the first: the fief goes on, and is suspended only once a later fill is
// charged more on top (D-241, D-247).
func TestFillIsJudgedByItsOrdersFees(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.sources.schedule = onePercent{}
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	fills := func(side execution.Side, id string, state fiefs.State, fees ...string) {
		t.Helper()
		i := f.place(t, "fief-1", id, side, 10)
		for n, fee := range fees {
			fill := f.fillOf(t, id+"-"+fee, []int64{4, 6}[n])
			fill.Fee = zloty(t, fee)
			_, err := f.fill(t, i, fill)
			noErr(t, "filling", err)
		}
		if got := f.get(t, "fief-1").Fief; got.State != state {
			t.Errorf("after %s the fief is %s with %v, want %s", id, got.State, got.Breaches, state)
		}
		_, err := f.ledger.Settle(t.Context(), i)
		noErr(t, "settling", err)
	}
	fills(execution.SideBuy, "buy-1", fiefs.StateActive, "10", "0")
	fills(execution.SideSell, "sell-1", fiefs.StateActive, "10", "0")
	fills(execution.SideBuy, "buy-2", fiefs.StateSuspended, "10", "6")
}

// TestSettlingJudgesTheOrdersFees cancels the rest of an order whose whole fee the broker charged
// with its first fill, and settles one whose fill was booked while nobody could read the fee
// schedule: each is told of as it is settled, with its fill, and its fief is suspended (D-247).
func TestSettlingJudgesTheOrdersFees(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		down string
		fee  string
		late string
		want fiefs.Breach
	}{
		"the rest is cancelled":           {"", "10", "", fiefs.BreachPastFeeSchedule},
		"the fee of what filled":          {"", "4", "", ""},
		"the schedule is read later":      {"fees", "5", "", fiefs.BreachPastFeeSchedule},
		"the schedule is never read":      {"fees", "10", "fees", ""},
		"it says that the fee was right":  {"fees", "4", "", ""},
		"it can't be read for the second": {"", "4", "fees", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.sources.schedule = onePercent{}
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 10)
			fill := f.fillOf(t, "exec-1", 4)
			fill.Fee = zloty(t, tt.fee)
			f.sources.down = tt.down
			_, err := f.fill(t, i, fill)
			noErr(t, "filling", err)
			_, err = f.ledger.ConfirmCancel(t.Context(), i, cancelOf(execution.EventCancel, 4))
			noErr(t, "cancelling", err)
			if got := f.get(t, "fief-1").Fief; got.State != fiefs.StateActive || len(got.Breaches) != 0 {
				t.Fatalf("before it is settled the fief is %s with %v, want active", got.State, got.Breaches)
			}
			f.sources.down = tt.late
			_, err = f.ledger.Settle(t.Context(), i)
			noErr(t, "settling", err)
			var (
				state = fiefs.StateActive
				want  []fiefs.BreachRecord
				told  int
			)
			if tt.want != "" {
				state, want, told = fiefs.StateSuspended, []fiefs.BreachRecord{{Kind: tt.want, Cause: fiefs.SuspensionReconciliation, Fill: "exec-1"}}, 1
			}
			got := f.get(t, "fief-1").Fief
			if got.State != state || !slices.Equal(got.Breaches, want) || len(got.Budget.Reservations()) != 0 {
				t.Errorf("the fief is %s with %v and %d reservations, want %s with %v and none", got.State, got.Breaches, len(got.Budget.Reservations()), state, want)
			}
			if n := one[int](t, f, `SELECT count(*)::int FROM river.river_job WHERE args->'event'->>'Kind' = 'breach.' || $1 AND args->'event'->>'Fill' = 'exec-1'`, string(tt.want)); n != told {
				t.Errorf("%d events tell of it, want %d", n, told)
			}
		})
	}
}

// lostOnce is the intents' store whose first answer to which fief an intent is of is lost.
type lostOnce struct {
	*executionpg.Store

	asked int
}

func (s *lostOnce) Fief(ctx context.Context, id execution.IntentID) (fiefs.ID, error) {
	s.asked++
	if s.asked == 1 {
		return "", errSourceDown
	}
	return s.Store.Fief(ctx, id) //nolint:wrapcheck // as the store itself
}

// TestSettlingFailsWhileTheFiefIsUnknown checks that an order whose fief can't be read for its
// fee schedule isn't settled with its fees unjudged: it fails and changes nothing, and the next
// try settles it and judges them.
func TestSettlingFailsWhileTheFiefIsUnknown(t *testing.T) {
	t.Parallel()
	for name, settle := range map[string]func(t *testing.T, l *executionapp.BudgetLedger, i execution.IntentID) error{
		"settled": func(t *testing.T, l *executionapp.BudgetLedger, i execution.IntentID) error {
			t.Helper()
			_, err := l.Settle(t.Context(), i)
			return err //nolint:wrapcheck // the test reads the use case's own error
		},
		"settled at what is booked": func(t *testing.T, l *executionapp.BudgetLedger, i execution.IntentID) error {
			t.Helper()
			_, err := l.SettleAtBooked(t.Context(), i, ownerSessionID)
			return err //nolint:wrapcheck // the test reads the use case's own error
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.sources.schedule = onePercent{}
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 10)
			fill, confirmed := f.fillOf(t, "exec-1", 4), int64(4)
			fill.Fee = zloty(t, "10")
			_, err := f.fill(t, i, fill)
			noErr(t, "filling", err)
			if name != "settled" {
				confirmed = 5 // one that never comes
			}
			_, err = f.ledger.ConfirmCancel(t.Context(), i, cancelOf(execution.EventCancel, confirmed))
			noErr(t, "cancelling", err)
			l := executionapp.New(f.store, &lostOnce{Store: executionpg.New(joined(f.pool))}, f.sources, f.fiefs, f.sources, f.outbox)
			if err = settle(t, l, i); !errors.Is(err, errSourceDown) {
				t.Errorf("settling while the fief can't be read: %v, want it to fail", err)
			}
			if got := f.get(t, "fief-1").Fief; got.State != fiefs.StateActive || len(got.Breaches) != 0 || len(got.Budget.Reservations()) != 1 {
				t.Fatalf("the fief is %s with %v and %d reservations, want it as it was", got.State, got.Breaches, len(got.Budget.Reservations()))
			}
			noErr(t, "settling again", settle(t, l, i))
			want := []fiefs.BreachRecord{{Kind: fiefs.BreachPastFeeSchedule, Cause: fiefs.SuspensionReconciliation, Fill: "exec-1"}}
			if got := f.get(t, "fief-1").Fief; got.State != fiefs.StateSuspended || !slices.Equal(got.Breaches, want) {
				t.Errorf("the fief is %s with %v, want it suspended for %v", got.State, got.Breaches, want)
			}
		})
	}
}

// TestOwnerIsToldOfFeesPastTheirReservation has the broker charge its flat fee on each of three
// parts of a buy and of a sale, for each of which one fee is reserved: every part is booked, the
// fief trades on, and the owner is told once of each order (D-247), for good once they resolved it.
func TestOwnerIsToldOfFeesPastTheirReservation(t *testing.T) {
	t.Parallel()
	f, told := newToldLedger(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	part := func(i execution.IntentID, id string, n int64) {
		t.Helper()
		booked, err := f.fill(t, i, f.fillOf(t, id, n))
		noErr(t, "filling", err)
		if booked.Fief != fiefs.StateActive {
			t.Fatalf("after %s the fief is %s with %v", id, booked.Fief, booked.Booking.Breaches)
		}
	}
	const item = "fees-past-reserved account-1/"
	buy := f.place(t, "fief-1", "buy-1", execution.SideBuy, 10)
	part(buy, "exec-1", 4)
	part(buy, "exec-2", 4)
	if it, there := told.sweep(t)[item+string(buy)]; there {
		t.Errorf("told of the buy while its reservation covers it: %s", it.Current().Detail)
	}
	part(buy, "exec-3", 2)
	items := told.sweep(t)
	says(t, items, item+string(buy), "The fees of a buy of ")
	says(t, items, item+string(buy), "it can't buy, and it can still sell a holding whole")
	_, err := told.items.Resolve(t.Context(), "origin", "session", items[item+string(buy)].ID)
	noErr(t, "resolving", err)
	_, err = f.ledger.Settle(t.Context(), buy)
	noErr(t, "settling", err)
	sale := f.place(t, "fief-1", "sell-1", execution.SideSell, 10)
	for n, id := range []string{"exec-4", "exec-5", "exec-6"} {
		part(sale, id, []int64{4, 4, 2}[n])
	}
	items = told.sweep(t)
	says(t, items, item+string(sale), "The fees of a sale of ")
	if got := items[item+string(buy)].State(); got != attentiondomain.StateResolved {
		t.Errorf("the item the owner resolved is %s", got)
	}
	for _, b := range f.get(t, "fief-1").Fief.Breaches {
		if b.Kind != fiefs.BreachFeePastReservation || b.Cause != "" {
			t.Errorf("the fief reads back with %+v, want fees past their reservation that suspend nothing", b)
		}
	}
}
