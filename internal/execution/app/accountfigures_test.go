package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// oneAccount is the ledger and the booked fills of an account. It says what it was asked, and
// the part down fails.
type oneAccount struct {
	txs    []ledger.Transaction
	booked []execution.BookedFill
	down   string
	asked  []string
}

func (a *oneAccount) CurrentTransactions(context.Context, ledger.AccountID) ([]ledger.Transaction, error) {
	return a.txs, a.ask("ledger")
}

func (a *oneAccount) BookedFills(context.Context, ledger.AccountID) ([]execution.BookedFill, error) {
	return a.booked, a.ask("fills")
}

func (a *oneAccount) Traded(context.Context, ledger.AccountID) (app.Traded, error) {
	return app.Traded{Fills: int64(len(a.booked))}, a.ask("traded")
}

func (a *oneAccount) ask(what string) error {
	a.asked = append(a.asked, what)
	if a.down == what {
		return errDown
	}
	return nil
}

// TestAccountFigures tells an account's cash with and without a trading connection, and what
// it reads for it, the ledger before the booked fills (D-238, D-280, D-285).
func TestAccountFigures(t *testing.T) {
	t.Parallel()
	pln, err := kernel.ParseCurrency("PLN")
	if err != nil {
		t.Fatal(err)
	}
	today, err := kernel.NewDate(2026, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	money := func(n int64) kernel.Money { return kernel.NewMoney(kernel.NewDecimal(n, 0), pln) }
	deposit := func(id string, after int, n int64) ledger.Transaction {
		tx, bad := ledger.NewDeposit(ledger.TransactionHeader{
			Key: ledger.TransactionKey{Source: "test", ExternalID: id}, Account: "a", Date: today.AddDays(after),
		}, money(n))
		if bad != nil {
			t.Fatal(bad)
		}
		return tx
	}
	txs := []ledger.Transaction{deposit("yesterday", -1, 100), deposit("today", 0, 20), deposit("tomorrow", 1, 5)}
	fill := []execution.BookedFill{{ID: "fill-1", Changed: execution.Amounts{Cash: map[kernel.Currency]kernel.Decimal{pln: kernel.NewDecimal(-30, 0)}}}}
	tests := []figuresCase{
		{"by hand, the ledger alone, until today", false, nil, "", 120, 120, nil, []string{"traded", "ledger"}},
		{"connected, with the booked fills", true, fill, "", 90, 120, nil, []string{"ledger", "fills"}},
		{"booked fills without a connection", false, fill, "", 0, 0, app.ErrFillsUnconnected, []string{"traded"}},
		{"by hand, the fills unread", false, nil, "traded", 0, 0, errDown, []string{"traded"}},
		{"the ledger unread", true, fill, "ledger", 0, 0, errDown, []string{"ledger"}},
		{"the booked fills unread", true, fill, "fills", 0, 0, errDown, []string{"ledger", "fills"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tt.run(t, &oneAccount{txs: txs, booked: tt.booked, down: tt.down}, today, pln)
		})
	}
}

// figuresCase is one account and what is told of it.
type figuresCase struct {
	name      string
	connected bool
	booked    []execution.BookedFill
	down      string
	cash      int64 // what the account has
	besides   int64 // what its ledger has besides fills
	err       error
	asked     []string
}

// run checks the figures of the account of on the day today.
func (c *figuresCase) run(t *testing.T, of *oneAccount, today kernel.Date, pln kernel.Currency) {
	t.Helper()
	money := func(n int64) kernel.Money { return kernel.NewMoney(kernel.NewDecimal(n, 0), pln) }
	var connected []ledger.AccountID
	if c.connected {
		connected = []ledger.AccountID{"a"}
	}
	figures := app.NewAccountFigures(of, of, func() []ledger.AccountID { return connected }, func() kernel.Date { return today })
	got, err := figures.AccountCash(t.Context(), "a", pln)
	if !errors.Is(err, c.err) || (err == nil && !got.Equal(money(c.cash))) {
		t.Errorf("AccountCash = %v, %v; want %d, %v", got, err, c.cash, c.err)
	}
	if diff := cmp.Diff(c.asked, of.asked); diff != "" {
		t.Errorf("asked (-want +got):\n%s", diff)
	}
	if c.err == nil {
		wantBesides(t, figures, money(c.besides))
	}
}

// wantBesides checks what the account's ledger has besides fills.
func wantBesides(t *testing.T, figures *app.AccountFigures, want kernel.Money) {
	t.Helper()
	got, err := figures.BesidesFills(t.Context(), "a")
	if err != nil || !got.Cash[want.Currency()].Equal(want.Amount()) {
		t.Errorf("BesidesFills = %v, %v; want %v", got.Cash, err, want)
	}
}
