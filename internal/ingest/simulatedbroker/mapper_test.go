package simulatedbroker_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/simulatedbroker"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

const (
	aBuy  = `{"id":"x1","day":"2026-03-02","isin":"PLTEST000010","symbol":"TESTA","side":"buy","quantity":"2","amount":"200.5","currency":"PLN","fee":"5"}`
	aSale = `{"id":"x2","day":"2026-03-04","isin":"PLTEST000010","symbol":"TESTA","side":"sell","quantity":"2","amount":"220","currency":"PLN","fee":"5"}`
)

// TestMap maps a buy and a sale: each is one transaction under its execution ID, with its fee.
func TestMap(t *testing.T) {
	t.Parallel()
	m, err := simulatedbroker.Mapper{Account: "demo-1"}.Map(strings.NewReader(`{"fills":[`+aBuy+`,`+aSale+`]}`), ingest.ModeTransactions)
	if err != nil {
		t.Fatalf("Map: %v", err)
	}
	got := make([]string, 0, len(m.Transactions))
	for i := range m.Transactions {
		tx := &m.Transactions[i]
		got = append(got, tx.Key.Source+" "+tx.Key.ExternalID+" "+string(tx.Account)+" "+tx.Kind.String()+" "+tx.Date.String()+cashAndUnits(tx))
	}
	want := []string{
		"simulated-broker:demo-1 x1 demo-1 buy 2026-03-02 units 2 cash -205.5",
		"simulated-broker:demo-1 x2 demo-1 sell 2026-03-04 units -2 cash 215",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("transactions (-want +got):\n%s", diff)
	}
}

// cashAndUnits writes what the transaction changes.
func cashAndUnits(tx *ledger.Transaction) string {
	out := ""
	var cash kernel.Decimal
	for i := range tx.Postings {
		switch p := &tx.Postings[i]; p.Book.Kind { //nolint:exhaustive // the rest is no cash and no units
		case ledger.BookHolding:
			out += " units " + p.Quantity.String()
		case ledger.BookCash:
			cash = cash.Add(p.Amount.Amount())
		}
	}
	return out + " cash " + cash.String()
}

// TestMapFails checks that a statement with a fault anywhere maps nothing.
func TestMapFails(t *testing.T) {
	t.Parallel()
	with := func(old, changed string) string {
		return `{"fills":[` + aSale + `,` + strings.Replace(aBuy, old, changed, 1) + `]}`
	}
	tests := map[string]struct {
		statement string
		mode      ingest.Mode
		want      error
	}{
		"opening mode":         {`{"fills":[]}`, ingest.ModeOpening, simulatedbroker.ErrMode},
		"no JSON":              {`fills`, ingest.ModeTransactions, simulatedbroker.ErrStatement},
		"cut short":            {`{"fills":[` + aBuy, ingest.ModeTransactions, simulatedbroker.ErrStatement},
		"no execution ID":      {with(`"x1"`, `""`), ingest.ModeTransactions, simulatedbroker.ErrStatement},
		"no day":               {with(`2026-03-02`, ``), ingest.ModeTransactions, simulatedbroker.ErrStatement},
		"no ISIN":              {with(`PLTEST000010`, ``), ingest.ModeTransactions, simulatedbroker.ErrStatement},
		"an unknown side":      {with(`"buy"`, `"swap"`), ingest.ModeTransactions, simulatedbroker.ErrStatement},
		"no units":             {with(`"2"`, `"0"`), ingest.ModeTransactions, simulatedbroker.ErrStatement},
		"units that aren't":    {with(`"2"`, `"two"`), ingest.ModeTransactions, simulatedbroker.ErrStatement},
		"an amount below 0":    {with(`200.5`, `-200.5`), ingest.ModeTransactions, simulatedbroker.ErrStatement},
		"no currency":          {with(`PLN`, ``), ingest.ModeTransactions, simulatedbroker.ErrStatement},
		"a fee that is no fee": {with(`"5"`, `"free"`), ingest.ModeTransactions, simulatedbroker.ErrStatement},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m, err := simulatedbroker.Mapper{Account: "demo-1"}.Map(strings.NewReader(tt.statement), tt.mode)
			if !errors.Is(err, tt.want) || len(m.Transactions) != 0 {
				t.Errorf("Map = %d transactions, %v; want none and %v", len(m.Transactions), err, tt.want)
			}
		})
	}
}
