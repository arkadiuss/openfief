package fiefs_test

import (
	"crypto/rand"
	"errors"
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
