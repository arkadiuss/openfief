package execution_test

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// importHeader is the header of a transaction from the source.
func importHeader(t *testing.T, source, id, day string) ledger.TransactionHeader {
	t.Helper()
	return ledger.TransactionHeader{Key: ledger.TransactionKey{Source: source, ExternalID: id}, Account: "account-1", Date: dayOf(t, day)}
}

// dayOf returns the day.
func dayOf(t *testing.T, day string) kernel.Date {
	t.Helper()
	d, err := kernel.ParseDate(day)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// made returns what unwraps a constructor's transaction.
func made(t *testing.T) func(ledger.Transaction, error) ledger.Transaction {
	t.Helper()
	return func(tx ledger.Transaction, err error) ledger.Transaction {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return tx
	}
}

// TestBesidesFills adds the booked fills to what the ledger has besides them: each fill counts
// once, whether an import brought it or not, or the question fails.
func TestBesidesFills(t *testing.T) {
	t.Parallel()
	const today, tomorrow = "2026-03-02", "2026-03-03"
	buy := func(source, id, day string, n int64, cost, fee string) ledger.Transaction {
		return made(t)(ledger.NewBuy(importHeader(t, source, id, day), instrument(t), units(n), pln(t, cost), pln(t, fee)))
	}
	sale := func(id string, n int64, proceeds, fee string) ledger.Transaction {
		return made(t)(ledger.NewSell(importHeader(t, "import", id, today), instrument(t), units(n), pln(t, proceeds), pln(t, fee)))
	}
	fee := func(id, amount string) ledger.Transaction {
		return made(t)(ledger.NewFee(importHeader(t, "import", id, today), pln(t, amount)))
	}
	deposit := made(t)(ledger.NewDeposit(importHeader(t, "import", "in", today), pln(t, "1000")))
	booked := func(id fiefs.FillID, n int64, cash string) execution.BookedFill {
		return execution.BookedFill{ID: id, Changed: amounts(t, n, cash)}
	}
	tests := map[string]struct {
		txs    []ledger.Transaction
		booked []execution.BookedFill
		units  int64
		cash   string
		want   error
	}{
		"nothing imported":                 {nil, []execution.BookedFill{booked("x1", 2, "-201")}, 2, "799", nil},
		"nothing booked":                   {nil, nil, 0, "1000", nil},
		"a buy that is imported":           {[]ledger.Transaction{buy("import", "x1", today, 2, "200", "1")}, []execution.BookedFill{booked("x1", 2, "-201")}, 2, "799", nil},
		"one of two imported":              {[]ledger.Transaction{buy("import", "x1", today, 2, "200", "1")}, []execution.BookedFill{booked("x1", 2, "-201"), booked("x2", 3, "-301")}, 5, "498", nil},
		"a buy and its sale":               {[]ledger.Transaction{buy("import", "x1", today, 2, "200", "1"), sale("x2", 2, "220", "1")}, []execution.BookedFill{booked("x1", 2, "-201"), booked("x2", -2, "219")}, 0, "1018", nil},
		"the fee is apart":                 {[]ledger.Transaction{buy("import", "x1", today, 2, "200", "0"), fee("f1", "1")}, []execution.BookedFill{booked("x1", 2, "-201")}, 2, "799", nil},
		"one fee for two fills":            {[]ledger.Transaction{buy("import", "x1", today, 2, "200", "0"), buy("import", "x2", today, 1, "100", "0"), fee("f1", "2")}, []execution.BookedFill{booked("x1", 2, "-201"), booked("x2", 1, "-101")}, 3, "698", nil},
		"an amount rounded otherwise":      {[]ledger.Transaction{buy("import", "x1", today, 2, "200.01", "1")}, []execution.BookedFill{booked("x1", 2, "-201.005")}, 2, "798.99", nil},
		"dated tomorrow, booked today":     {[]ledger.Transaction{buy("import", "x1", tomorrow, 2, "200", "1")}, []execution.BookedFill{booked("x1", 2, "-201")}, 2, "799", nil},
		"dated tomorrow, not booked":       {[]ledger.Transaction{buy("import", "x1", tomorrow, 2, "200", "1")}, nil, 0, "1000", nil},
		"imported before it is booked":     {[]ledger.Transaction{buy("import", "x1", today, 2, "200", "1")}, nil, 0, "", execution.ErrTradeNotBooked},
		"imported under another ID":        {[]ledger.Transaction{buy("import", "t-9", today, 2, "200", "1")}, []execution.BookedFill{booked("x1", 2, "-201")}, 0, "", execution.ErrTradeNotBooked},
		"imported twice, from two sources": {[]ledger.Transaction{buy("import", "x1", today, 2, "200", "1"), buy("other", "x1", today, 2, "200", "1")}, []execution.BookedFill{booked("x1", 2, "-201")}, 0, "", execution.ErrTradeDiffers},
		"two fills imported as one":        {[]ledger.Transaction{buy("import", "x1", today, 5, "500", "2")}, []execution.BookedFill{booked("x1", 2, "-201"), booked("x2", 3, "-301")}, 0, "", execution.ErrTradeDiffers},
		"a sale booked as a buy":           {[]ledger.Transaction{sale("x1", 2, "200", "1")}, []execution.BookedFill{booked("x1", 2, "-201")}, 0, "", execution.ErrTradeDiffers},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := execution.BesidesFills(append([]ledger.Transaction{deposit}, tt.txs...), tt.booked, dayOf(t, today))
			if !errors.Is(err, tt.want) {
				t.Fatalf("BesidesFills = %v, want %v", err, tt.want)
			}
			if err != nil {
				return
			}
			for i := range tt.booked {
				got.Add(&tt.booked[i].Changed)
			}
			want := pln(t, tt.cash)
			if u, c := got.Units[instrument(t)], got.Cash[want.Currency()]; !u.Equal(units(tt.units)) || !c.Equal(want.Amount()) {
				t.Errorf("with the booked fills the account has %s units and %s PLN, want %d and %s", u, c, tt.units, tt.cash)
			}
		})
	}
}
