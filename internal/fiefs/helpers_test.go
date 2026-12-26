package fiefs_test

import (
	"crypto/rand"
	"errors"
	"fmt"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// currency parses an ISO code or fails the test.
func currency(t *testing.T, code string) kernel.Currency {
	t.Helper()
	c, err := kernel.ParseCurrency(code)
	if err != nil {
		t.Fatalf("ParseCurrency(%q): %v", code, err)
	}
	return c
}

// pln returns amount in PLN, the synthetic leases' currency.
func pln(t *testing.T, amount string) kernel.Money {
	t.Helper()
	m, err := kernel.ParseMoney(amount, currency(t, "PLN"))
	if err != nil {
		t.Fatalf("ParseMoney(%q): %v", amount, err)
	}
	return m
}

// lease returns a lease of amount PLN.
func lease(t *testing.T, amount string) fiefs.Lease {
	t.Helper()
	l, err := fiefs.NewLease(pln(t, amount))
	if err != nil {
		t.Fatalf("NewLease(%s): %v", amount, err)
	}
	return l
}

// units returns n units.
func units(n int64) kernel.Quantity { return kernel.NewQuantity(kernel.NewDecimal(n, 0)) }

// testa is the synthetic instrument the fiefs hold.
func testa(t *testing.T) ledger.Instrument {
	t.Helper()
	isin, err := ledger.ParseISIN("PLTEST000010")
	if err != nil {
		t.Fatal(err)
	}
	return ledger.Instrument{ISIN: isin, Symbol: "TESTA"}
}

// newBudget returns a fresh budget of a 5,000 PLN lease, the synthetic fiefs'.
func newBudget(t *testing.T) fiefs.Budget {
	t.Helper()
	return fiefs.NewBudget(lease(t, "5000"))
}

// errOf returns the error of an operation's results, for a case that checks
// only how it is refused.
func errOf[T any](_ T, err error) error { return err }

// errOf2 is errOf for an operation with two results before its error.
func errOf2[T, U any](_ T, _ U, err error) error { return err }

// must returns a function that fails the test on its error and returns its
// budget, for wrapping a budget operation's results.
func must(t *testing.T) func(fiefs.Budget, error) fiefs.Budget {
	t.Helper()
	return func(b fiefs.Budget, err error) fiefs.Budget {
		t.Helper()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return b
	}
}

// mustRelease is must for a release, which also returns what it released.
func mustRelease(t *testing.T) func(fiefs.Budget, fiefs.Released, error) fiefs.Budget {
	t.Helper()
	return func(b fiefs.Budget, _ fiefs.Released, err error) fiefs.Budget {
		t.Helper()
		return must(t)(b, err)
	}
}

// fillID returns a random execution ID, so no two fills of the tests share
// one; what it is changes no outcome.
func fillID() fiefs.FillID { return fiefs.FillID("exec-" + rand.Text()) }

// mustBook is must for a fill, which also returns its booking.
func mustBook(t *testing.T) func(fiefs.Budget, fiefs.Booking, error) (fiefs.Budget, fiefs.Booking) {
	t.Helper()
	return func(b fiefs.Budget, booking fiefs.Booking, err error) (fiefs.Budget, fiefs.Booking) {
		t.Helper()
		return must(t)(b, err), booking
	}
}

// equalMoney fails the test unless got equals want.
func equalMoney(t *testing.T, what string, got, want kernel.Money) {
	t.Helper()
	if !got.Equal(want) {
		t.Errorf("%s = %s; want %s", what, got, want)
	}
}

// isMismatch says whether err is a *kernel.CurrencyMismatchError.
func isMismatch(err error) bool {
	_, ok := errors.AsType[*kernel.CurrencyMismatchError](err)
	return ok
}

// feeTable is a synthetic fee schedule, no real broker's: rate times an
// execution's value, and at least minimum, in the price's currency.
type feeTable struct{ minimum, rate kernel.Decimal }

// Fee returns the fee one execution of units at price is charged.
func (f feeTable) Fee(units kernel.Quantity, price kernel.Money) (kernel.Money, error) {
	fee := price.Mul(units.Decimal()).Mul(f.rate)
	if fee.Amount().Cmp(f.minimum) < 0 {
		return kernel.NewMoney(f.minimum, price.Currency()), nil
	}
	return fee, nil
}

// String names the schedule in a failure.
func (f feeTable) String() string {
	return "fees of " + f.rate.String() + ", at least " + f.minimum.String()
}

// noFees is a synthetic fee schedule that charges nothing.
func noFees() feeTable { return feeTable{} }

// flatFee is a synthetic fee schedule that charges amount PLN for any execution.
func flatFee(t *testing.T, amount string) feeTable {
	t.Helper()
	return feeTable{minimum: pln(t, amount).Amount()}
}

// minFee is a synthetic fee schedule of 0.1% of an execution's value with a
// 10 PLN minimum.
func minFee() feeTable {
	return feeTable{minimum: kernel.NewDecimal(10, 0), rate: kernel.NewDecimal(1, -3)}
}

// badFees is a broken fee schedule that charges a negative fee.
func badFees() feeTable {
	return feeTable{minimum: kernel.NewDecimal(-1, 0), rate: kernel.NewDecimal(-1, 0)}
}

// notional returns a buy of one unit of TESTA at amount PLN with no fee
// allowance: a reservation of amount PLN when the fee schedule charges none.
func notional(t *testing.T, amount string) *fiefs.BuyReservation {
	t.Helper()
	return buyReservation(t, 1, amount, "0")
}

// buyReservation returns a buy of n units of TESTA at a limit of limit PLN
// with a fee allowance of fee PLN.
func buyReservation(t *testing.T, n int64, limit, fee string) *fiefs.BuyReservation {
	t.Helper()
	return &fiefs.BuyReservation{Instrument: testa(t), Units: units(n), Limit: pln(t, limit), Fee: pln(t, fee)}
}

// errFeeSchedule is failingFees' error.
var errFeeSchedule = errors.New("no fee for that")

// failingFees is a fee schedule that knows no fee.
type failingFees struct{}

// Fee fails.
func (failingFees) Fee(kernel.Quantity, kernel.Money) (kernel.Money, error) {
	return kernel.Money{}, errFeeSchedule
}

// usdFees is a fee schedule that charges 1 USD, whatever the price's
// currency.
type usdFees struct{}

// Fee returns 1 USD.
func (usdFees) Fee(kernel.Quantity, kernel.Money) (kernel.Money, error) {
	usd, err := kernel.ParseCurrency("USD")
	if err != nil {
		return kernel.Money{}, fmt.Errorf("usdFees: %w", err)
	}
	return kernel.NewMoney(kernel.NewDecimal(1, 0), usd), nil
}
