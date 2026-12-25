package execution_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// march is a day of March 2026.
func march(t *testing.T, day int) kernel.Date {
	t.Helper()
	d, err := kernel.NewDate(2026, time.March, day)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// handOrder is an order of 10 units sent on 2 March, marked on its placing's day, or waiting
// for day 0.
func handOrder(t *testing.T, id execution.IntentID, placed int) execution.HandOrder {
	t.Helper()
	o := execution.HandOrder{Intent: id, Instrument: instrument(t), Side: execution.SideBuy, Quantity: units(10), Sent: march(t, 2)}
	if placed > 0 {
		o.Placed, o.Marked = march(t, placed), time.Date(2026, time.March, placed, 12, 0, 0, 0, time.UTC)
	}
	return o
}

// handTrade is a purchase of 10 units on a day of March.
func handTrade(t *testing.T, id fiefs.FillID, day int) execution.ImportedTrade {
	t.Helper()
	return execution.ImportedTrade{ID: id, Instrument: instrument(t), Side: execution.SideBuy, Quantity: units(10), Date: march(t, day)}
}

func TestMatchByHand(t *testing.T) {
	t.Parallel()
	fill := func(intent execution.IntentID, trade fiefs.FillID) []execution.HandMatch {
		return []execution.HandMatch{{Intent: intent, Trade: trade}}
	}
	other := func(change func(*execution.ImportedTrade)) []execution.ImportedTrade {
		x := handTrade(t, "t", 4)
		change(&x)
		return []execution.ImportedTrade{x}
	}
	marked, waiting := []execution.HandOrder{handOrder(t, "a", 4)}, []execution.HandOrder{handOrder(t, "w", 0)}
	for name, tt := range map[string]struct {
		orders []execution.HandOrder
		trades []execution.ImportedTrade
		denied []execution.HandMatch
		want   execution.HandMatches
	}{
		"on the day it was placed":    {orders: marked, trades: []execution.ImportedTrade{handTrade(t, "t", 4)}, want: execution.HandMatches{Fills: fill("a", "t")}},
		"on the fifth day after":      {orders: marked, trades: []execution.ImportedTrade{handTrade(t, "t", 9)}, want: execution.HandMatches{Fills: fill("a", "t")}},
		"on the sixth day after":      {orders: marked, trades: []execution.ImportedTrade{handTrade(t, "t", 10)}},
		"on the day before":           {orders: marked, trades: []execution.ImportedTrade{handTrade(t, "t", 3)}},
		"of another quantity":         {orders: marked, trades: other(func(x *execution.ImportedTrade) { x.Quantity = units(4) })},
		"of the other side":           {orders: marked, trades: other(func(x *execution.ImportedTrade) { x.Side = execution.SideSell })},
		"of another instrument":       {orders: marked, trades: other(func(x *execution.ImportedTrade) { x.Instrument.Symbol = "ELSE" })},
		"the owner said it isn't":     {orders: marked, trades: other(func(*execution.ImportedTrade) {}), denied: fill("a", "t")},
		"another intent's was denied": {orders: marked, trades: other(func(*execution.ImportedTrade) {}), denied: fill("b", "t"), want: execution.HandMatches{Fills: fill("a", "t")}},
		"the one marked first takes it": {
			orders: []execution.HandOrder{handOrder(t, "a", 5), handOrder(t, "b", 4)}, trades: []execution.ImportedTrade{handTrade(t, "t", 6)},
			want: execution.HandMatches{Fills: fill("b", "t")},
		},
		"it takes the earliest": {
			orders: marked, trades: []execution.ImportedTrade{handTrade(t, "t", 6), handTrade(t, "u", 5)}, want: execution.HandMatches{Fills: fill("a", "u")},
		},
		"two orders and two trades": {
			orders: []execution.HandOrder{handOrder(t, "a", 4), handOrder(t, "b", 4)},
			trades: []execution.ImportedTrade{handTrade(t, "u", 6), handTrade(t, "t", 5)},
			want:   execution.HandMatches{Fills: append(fill("a", "t"), fill("b", "u")...)},
		},
		"it fits one that waits": {orders: waiting, trades: other(func(*execution.ImportedTrade) {}), want: execution.HandMatches{Held: fill("w", "t")}},
		"it fits two that wait": {
			orders: append([]execution.HandOrder{handOrder(t, "v", 0)}, waiting...), trades: other(func(*execution.ImportedTrade) {}),
			want: execution.HandMatches{Held: append(fill("v", "t"), fill("w", "t")...)},
		},
		"a marked one comes before one that waits": {
			orders: append(waiting, marked...), trades: other(func(*execution.ImportedTrade) {}), want: execution.HandMatches{Fills: fill("a", "t")},
		},
		"the day before it was sent":         {orders: waiting, trades: []execution.ImportedTrade{handTrade(t, "t", 1)}, want: execution.HandMatches{Held: fill("w", "t")}},
		"long after it was sent":             {orders: waiting, trades: []execution.ImportedTrade{handTrade(t, "t", 30)}, want: execution.HandMatches{Held: fill("w", "t")}},
		"before it was sent":                 {orders: []execution.HandOrder{func() execution.HandOrder { o := handOrder(t, "w", 0); o.Sent = march(t, 6); return o }()}, trades: []execution.ImportedTrade{handTrade(t, "t", 4)}},
		"the owner said it isn't the waiter": {orders: waiting, trades: other(func(*execution.ImportedTrade) {}), denied: fill("w", "t")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, execution.MatchByHand(tt.orders, tt.trades, tt.denied)); diff != "" {
				t.Errorf("matches (-want +got):\n%s", diff)
			}
		})
	}
}

func TestHandOrderDays(t *testing.T) {
	t.Parallel()
	o, today := handOrder(t, "a", 0), march(t, 6)
	for day, want := range map[int]bool{1: true, 2: true, 6: true, 7: true, 8: false} {
		if got := o.CanBePlacedOn(march(t, day), today); got != want {
			t.Errorf("placed on %d March: %t, want %t", day, got, want)
		}
	}
	if o.CanBePlacedOn(march(t, 1).AddDays(-1), today) {
		t.Error("it may be placed two days before it was sent")
	}
	if o.Missing(march(t, 30)) {
		t.Error("the trade of an order that isn't marked is missing")
	}
	o = handOrder(t, "a", 4)
	if o.Missing(kernel.Date{}) || o.Missing(march(t, 8)) || !o.Missing(march(t, 9)) {
		t.Error("the trade isn't missing from just the fifth day on that the import reaches")
	}
}

// money is an amount in a currency.
func money(t *testing.T, n int64, currency string) kernel.Money {
	t.Helper()
	c, err := kernel.ParseCurrency(currency)
	if err != nil {
		t.Fatal(err)
	}
	return kernel.NewMoney(kernel.NewDecimal(n, 0), c)
}

func TestImportedTradeOf(t *testing.T) {
	t.Parallel()
	pln, oneAndAHalf := func(n int64) kernel.Money { return money(t, n, "PLN") }, kernel.NewDecimal(15, -1)
	made := func(tx ledger.Transaction, err error) *ledger.Transaction {
		if err != nil {
			t.Fatal(err)
		}
		return &tx
	}
	h := ledger.TransactionHeader{Key: ledger.TransactionKey{Source: "xtb/12345", ExternalID: "7"}, Account: "account-1", Date: march(t, 4)}
	for name, tt := range map[string]struct {
		tx   *ledger.Transaction
		want string
	}{
		"a purchase":                 {made(ledger.NewBuy(h, instrument(t), units(10), pln(1000), pln(1).Mul(oneAndAHalf))), "buy 10 PLTEST000010 at 100 PLN, fee 1.5 PLN, 2026-03-04"},
		"a purchase with no fee":     {made(ledger.NewBuy(h, instrument(t), units(10), pln(1000), kernel.Money{})), "buy 10 PLTEST000010 at 100 PLN, fee 0 PLN, 2026-03-04"},
		"a price with no end":        {made(ledger.NewBuy(h, instrument(t), units(3), pln(200), kernel.Money{})), "buy 3 PLTEST000010 at 66.666666666666 PLN, fee 0 PLN, 2026-03-04"},
		"a sale":                     {made(ledger.NewSell(h, instrument(t), units(4), pln(400), pln(1))), "sell 4 PLTEST000010 at 100 PLN, fee 1 PLN, 2026-03-04"},
		"a fee in another currency":  {made(ledger.NewBuy(h, instrument(t), units(10), pln(1000), money(t, 1, "EUR"))), "buy 10 PLTEST000010 at 100 PLN, fee 1 EUR, 2026-03-04"},
		"a purchase of nothing":      {&ledger.Transaction{Key: h.Key, Kind: ledger.KindBuy, Date: h.Date}, ""},
		"a redemption by the issuer": {made(ledger.NewRedemption(h, instrument(t), units(10), pln(1000), kernel.Money{})), ""},
		"a dividend":                 {made(ledger.NewDividend(h, instrument(t), pln(10), kernel.Money{})), ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, ok := execution.ImportedTradeOf(tt.tx)
			if ok != (tt.want != "") || (ok && got.Says() != tt.want) {
				t.Errorf("the trade is %q, %t, want %q", got.Says(), ok, tt.want)
			}
			if f := got.Fill(); ok && (f.ID != execution.TradeID(h.Key) || f.At != time.Date(2026, time.March, 4, 0, 0, 0, 0, time.UTC)) {
				t.Errorf("the fill is %s at %s, want the transaction's own on its day", f.ID, f.At)
			}
		})
	}
}

// TestTradeIDNamesOneTransaction checks that no two keys share an ID, and that it doesn't say
// the key, which may have an account's number.
func TestTradeIDNamesOneTransaction(t *testing.T) {
	t.Parallel()
	key := ledger.TransactionKey{Source: "xtb/12345", ExternalID: "7"}
	if id := execution.TradeID(key); id == execution.TradeID(ledger.TransactionKey{Source: "xtb/1234", ExternalID: "57"}) || len(id) != len("import-")+32 {
		t.Errorf("the ID %s is another transaction's too, or says its key", id)
	}
}
