package execution_test

import (
	"slices"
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
	o := execution.HandOrder{
		Intent: id, Fief: "fief-1", Instrument: instrument(t), Side: execution.SideBuy, Quantity: units(10), Limit: money(t, 100, "PLN"), Sent: march(t, 2),
	}
	if placed > 0 {
		o.Placed, o.Marked = march(t, placed), time.Date(2026, time.March, placed, 12, 0, 0, 0, time.UTC)
	}
	return o
}

// handTrade is a purchase of 10 units on a day of March.
func handTrade(t *testing.T, id fiefs.FillID, day int) execution.ImportedTrade {
	t.Helper()
	return execution.ImportedTrade{ID: id, Instrument: instrument(t), Side: execution.SideBuy, Quantity: units(10), Total: money(t, 1000, "PLN"), Date: march(t, day)}
}

// lostFill is what the import lost of the intent z: all of its one fill.
func lostFill(t *testing.T, day int, n int64) execution.LostTrade {
	t.Helper()
	f := handPart(t, "old", day, n)
	return execution.LostTrade{Intent: "z", Trade: f, Fills: []execution.ImportedTrade{f}}
}

func TestMatchByHand(t *testing.T) {
	t.Parallel()
	pairs := func(ids ...string) []execution.HandMatch {
		var out []execution.HandMatch
		for i := 0; i < len(ids); i += 2 {
			out = append(out, execution.HandMatch{Intent: execution.IntentID(ids[i]), Trade: fiefs.FillID(ids[i+1])})
		}
		return out
	}
	fills := func(ids ...string) execution.HandMatches { return execution.HandMatches{Fills: pairs(ids...)} }
	symbol := instrument(t).Symbol
	held := func(why execution.HeldWhy, ids ...string) execution.HandMatches {
		var out execution.HandMatches
		for _, m := range pairs(ids...) {
			out.Held = append(out.Held, execution.HeldTrade{HandMatch: m, Why: why, Symbol: symbol, TradeSymbol: symbol})
		}
		return out
	}
	trade := func(change func(*execution.ImportedTrade)) []execution.ImportedTrade {
		x := handTrade(t, "t", 4)
		change(&x)
		return []execution.ImportedTrade{x}
	}
	order := func(id execution.IntentID, placed int, change func(*execution.HandOrder)) execution.HandOrder {
		o := handOrder(t, id, placed)
		change(&o)
		return o
	}
	one := trade(func(*execution.ImportedTrade) {})
	otherSymbol := func(x *execution.ImportedTrade) { x.Instrument.Symbol = "ELSE" }
	four := trade(func(x *execution.ImportedTrade) { x.Quantity, x.Total = units(4), money(t, 400, "PLN") })
	marked, waiting := []execution.HandOrder{handOrder(t, "a", 4)}, []execution.HandOrder{handOrder(t, "w", 0)}
	fief2 := func(o *execution.HandOrder) { o.Fief = "fief-2" }
	limit := func(n int64) func(*execution.HandOrder) {
		return func(o *execution.HandOrder) { o.Limit = money(t, n, "PLN") }
	}
	asked := func(o *execution.HandOrder) { o.Asked = []fiefs.FillID{"t"} }
	ended := func(o *execution.HandOrder) { asked(o); o.Ended = true }
	severalAnd := func(why execution.HeldWhy) execution.HandMatches {
		both := []execution.HeldTrade{held(execution.HeldSeveral, "a", "t").Held[0], held(why, "w", "t").Held[0]}
		if why == execution.HeldWaiting {
			slices.Reverse(both) // One that waits comes before those marked.
		}
		return execution.HandMatches{Held: both}
	}
	for name, tt := range map[string]struct {
		book execution.HandBook
		want execution.HandMatches
	}{
		"on the day it was placed": {execution.HandBook{Orders: marked, Trades: one}, fills("a", "t")},
		"on the fifth day after":   {execution.HandBook{Orders: marked, Trades: []execution.ImportedTrade{handTrade(t, "t", 9)}}, fills("a", "t")},
		"on the sixth day after":   {execution.HandBook{Orders: marked, Trades: []execution.ImportedTrade{handTrade(t, "t", 10)}}, held(execution.HeldOtherDay, "a", "t")},
		"on the day before":        {execution.HandBook{Orders: marked, Trades: []execution.ImportedTrade{handTrade(t, "t", 3)}}, held(execution.HeldOtherDay, "a", "t")},
		"before it was sent": {
			execution.HandBook{Orders: []execution.HandOrder{order("a", 6, func(o *execution.HandOrder) { o.Sent = march(t, 6) })}, Trades: one}, execution.HandMatches{},
		},
		"of more units": {execution.HandBook{Orders: marked, Trades: trade(func(x *execution.ImportedTrade) { x.Quantity = units(11) })}, held(execution.HeldMoreUnits, "a", "t")},
		"of more units, for a waiter": {
			execution.HandBook{Orders: waiting, Trades: trade(func(x *execution.ImportedTrade) { x.Quantity = units(11) })}, held(execution.HeldMoreUnits, "w", "t"),
		},
		"of the other side": {execution.HandBook{Orders: marked, Trades: trade(func(x *execution.ImportedTrade) { x.Side = execution.SideSell })}, execution.HandMatches{}},
		"in another currency": {
			execution.HandBook{Orders: marked, Trades: trade(func(x *execution.ImportedTrade) { x.Total = money(t, 1000, "EUR") })}, held(execution.HeldOtherCurrency, "a", "t"),
		},
		"in another, for a waiter": {
			execution.HandBook{Orders: waiting, Trades: trade(func(x *execution.ImportedTrade) { x.Total = money(t, 1000, "EUR") })}, held(execution.HeldOtherCurrency, "w", "t"),
		},
		"it may be a part of a waiter":    {execution.HandBook{Orders: waiting, Trades: four}, held(execution.HeldWaitingPart, "w", "t")},
		"a part before the waiter":        {execution.HandBook{Orders: []execution.HandOrder{order("w", 0, func(o *execution.HandOrder) { o.Sent = march(t, 6) })}, Trades: four}, execution.HandMatches{}},
		"it may be a part, on a late day": {execution.HandBook{Orders: []execution.HandOrder{order("a", 5, func(*execution.HandOrder) {})}, Trades: four}, held(execution.HeldPartOtherDay, "a", "t")},
		"a part past the limit":           {execution.HandBook{Orders: []execution.HandOrder{order("a", 4, limit(99))}, Trades: four}, held(execution.HeldPartPastLimit, "a", "t")},
		"it fits one and hardly others": {
			execution.HandBook{Orders: []execution.HandOrder{
				handOrder(t, "a", 4), order("b", 4, func(o *execution.HandOrder) { fief2(o); o.Quantity = units(4) }), order("w", 0, func(o *execution.HandOrder) { fief2(o); o.Quantity = units(20) }),
			}, Trades: one},
			fills("a", "t"),
		},
		"it was asked about as more than another fief's": {
			execution.HandBook{Orders: []execution.HandOrder{handOrder(t, "a", 4), order("w", 4, func(o *execution.HandOrder) { fief2(o); o.Quantity = units(4); asked(o) })}, Trades: one},
			severalAnd(execution.HeldMoreUnits),
		},
		"under another symbol": {execution.HandBook{Orders: marked, Trades: trade(otherSymbol)}, fills("a", "t")},
		"under another symbol, for a waiter": {
			execution.HandBook{Orders: waiting, Trades: trade(otherSymbol)},
			execution.HandMatches{Held: []execution.HeldTrade{{HandMatch: pairs("w", "t")[0], Why: execution.HeldWaiting, Symbol: symbol, TradeSymbol: "ELSE"}}},
		},
		"past the limit": {
			execution.HandBook{Orders: marked, Trades: trade(func(x *execution.ImportedTrade) { x.Total = money(t, 1001, "PLN") })}, held(execution.HeldPastLimit, "a", "t"),
		},
		"past the limit on another day": {
			execution.HandBook{Orders: marked, Trades: trade(func(x *execution.ImportedTrade) { x.Total, x.Date = money(t, 1001, "PLN"), march(t, 12) })}, held(execution.HeldPastLimit, "a", "t"),
		},
		"past the limit of one and not of the other": {
			execution.HandBook{Orders: []execution.HandOrder{order("a", 4, limit(99)), order("b", 4, func(o *execution.HandOrder) { fief2(o); limit(101)(o) })}, Trades: one}, fills("b", "t"),
		},
		"it fits the orders of two fiefs": {
			execution.HandBook{Orders: append([]execution.HandOrder{order("b", 4, fief2)}, marked...), Trades: one}, held(execution.HeldSeveral, "a", "t", "b", "t"),
		},
		"the owner said it isn't the other fief's": {
			execution.HandBook{Orders: append([]execution.HandOrder{order("b", 4, fief2)}, marked...), Trades: one, Denied: pairs("a", "t")}, fills("b", "t"),
		},
		"it may be a part": {execution.HandBook{Orders: marked, Trades: four}, held(execution.HeldPart, "a", "t")},
		"it fits one and may be a part of another": {
			execution.HandBook{Orders: append([]execution.HandOrder{order("b", 4, func(o *execution.HandOrder) { fief2(o); o.Quantity = units(4) })}, marked...), Trades: four},
			execution.HandMatches{Held: append(held(execution.HeldPart, "a", "t").Held, held(execution.HeldSeveral, "b", "t").Held...)},
		},
		"it may be the lost one": {
			execution.HandBook{Orders: marked, Trades: one, Lost: []execution.LostTrade{lostFill(t, 4, 10)}}, held(execution.HeldLost, "z", "t"),
		},
		"the lost one was five days later": {
			execution.HandBook{Orders: marked, Trades: one, Lost: []execution.LostTrade{lostFill(t, 9, 10)}}, held(execution.HeldLost, "z", "t"),
		},
		"the lost one was five days earlier": {
			execution.HandBook{Orders: []execution.HandOrder{handOrder(t, "a", 9)}, Trades: []execution.ImportedTrade{handTrade(t, "t", 9)}, Lost: []execution.LostTrade{lostFill(t, 4, 10)}},
			held(execution.HeldLost, "z", "t"),
		},
		"the lost one was six days later": {
			execution.HandBook{Orders: marked, Trades: one, Lost: []execution.LostTrade{lostFill(t, 10, 10)}}, fills("a", "t"),
		},
		"it may be a part of the lost one": {
			execution.HandBook{Orders: []execution.HandOrder{order("a", 4, func(o *execution.HandOrder) { o.Quantity = units(4) })}, Trades: four, Lost: []execution.LostTrade{lostFill(t, 4, 10)}},
			held(execution.HeldLost, "z", "t"),
		},
		"the lost one had fewer units": {
			execution.HandBook{Orders: marked, Trades: one, Lost: []execution.LostTrade{lostFill(t, 4, 4)}}, fills("a", "t"),
		},
		"the owner said it isn't the lost one": {
			execution.HandBook{Orders: marked, Trades: one, Lost: []execution.LostTrade{lostFill(t, 4, 10)}, Denied: pairs("z", "t")}, fills("a", "t"),
		},
		"the owner said it isn't":     {execution.HandBook{Orders: marked, Trades: one, Denied: pairs("a", "t")}, execution.HandMatches{}},
		"another intent's was denied": {execution.HandBook{Orders: marked, Trades: one, Denied: pairs("b", "t")}, fills("a", "t")},
		"the one marked first takes it": {
			execution.HandBook{Orders: []execution.HandOrder{handOrder(t, "a", 5), handOrder(t, "b", 4)}, Trades: []execution.ImportedTrade{handTrade(t, "t", 6)}}, fills("b", "t"),
		},
		"it takes the earliest": {execution.HandBook{Orders: marked, Trades: []execution.ImportedTrade{handTrade(t, "t", 6), handTrade(t, "u", 5)}}, fills("a", "u")},
		"two orders and two trades": {
			execution.HandBook{Orders: []execution.HandOrder{handOrder(t, "a", 4), handOrder(t, "b", 4)}, Trades: []execution.ImportedTrade{handTrade(t, "u", 6), handTrade(t, "t", 5)}},
			fills("a", "t", "b", "u"),
		},
		"it fits one that waits": {execution.HandBook{Orders: waiting, Trades: one}, held(execution.HeldWaiting, "w", "t")},
		"it fits two that wait": {
			execution.HandBook{Orders: append([]execution.HandOrder{handOrder(t, "v", 0)}, waiting...), Trades: one}, held(execution.HeldWaiting, "v", "t", "w", "t"),
		},
		"a marked one comes before one that waits": {execution.HandBook{Orders: append(waiting, marked...), Trades: one}, fills("a", "t")},
		"it was asked about for the waiter of another fief": {
			execution.HandBook{Orders: []execution.HandOrder{handOrder(t, "a", 4), order("w", 0, func(o *execution.HandOrder) { fief2(o); asked(o) })}, Trades: one}, severalAnd(execution.HeldWaiting),
		},
		"it was asked about for a waiter of the same fief": {
			execution.HandBook{Orders: []execution.HandOrder{handOrder(t, "a", 4), order("w", 0, asked)}, Trades: one}, fills("a", "t"),
		},
		"it was asked about for the ended intent of another fief": {
			execution.HandBook{Orders: []execution.HandOrder{handOrder(t, "a", 4), order("w", 0, func(o *execution.HandOrder) { fief2(o); ended(o) })}, Trades: one}, severalAnd(execution.HeldWaiting),
		},
		"it was asked about as past the limit of another fief's": {
			execution.HandBook{Orders: []execution.HandOrder{handOrder(t, "a", 4), order("w", 4, func(o *execution.HandOrder) { fief2(o); limit(99)(o); asked(o) })}, Trades: one}, severalAnd(execution.HeldPastLimit),
		},
		"the day before it was sent": {execution.HandBook{Orders: waiting, Trades: []execution.ImportedTrade{handTrade(t, "t", 1)}}, held(execution.HeldWaiting, "w", "t")},
		"long after it was sent":     {execution.HandBook{Orders: waiting, Trades: []execution.ImportedTrade{handTrade(t, "t", 30)}}, held(execution.HeldWaiting, "w", "t")},
		"before the waiter was sent": {
			execution.HandBook{Orders: []execution.HandOrder{order("w", 0, func(o *execution.HandOrder) { o.Sent = march(t, 6) })}, Trades: one}, execution.HandMatches{},
		},
		"the owner said it isn't the waiter": {execution.HandBook{Orders: waiting, Trades: one, Denied: pairs("w", "t")}, execution.HandMatches{}},
		"the intent ended after the question": {
			execution.HandBook{Orders: []execution.HandOrder{order("w", 0, ended)}, Trades: []execution.ImportedTrade{handTrade(t, "t", 4), handTrade(t, "u", 4)}},
			held(execution.HeldWaiting, "w", "t"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, tt.book.Match()); diff != "" {
				t.Errorf("matches (-want +got):\n%s", diff)
			}
		})
	}
}

// TestTotalAtTheLimit checks that what an institution charges in whole grosze isn't past a
// limit that comes to less, that more is, and that the fill costs what the import says.
func TestTotalAtTheLimit(t *testing.T) {
	t.Parallel()
	pln := func(n int64, places int32) kernel.Money { return money(t, 1, "PLN").Mul(kernel.NewDecimal(n, -places)) }
	for name, tt := range map[string]struct {
		side  execution.Side
		total kernel.Money
		past  bool
	}{
		"a purchase rounded up":       {execution.SideBuy, pln(30100, 2), false},
		"a purchase a grosz over it":  {execution.SideBuy, pln(30101, 2), true},
		"a sale rounded down":         {execution.SideSell, pln(30099, 2), false},
		"a sale a grosz less than it": {execution.SideSell, pln(30098, 2), true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Three units at 100.332 are 300.996.
			trade := execution.ImportedTrade{ID: "t", Instrument: instrument(t), Side: tt.side, Quantity: units(3), Total: tt.total, Fee: pln(0, 0), Date: march(t, 4)}
			f := trade.Fill()
			if !f.Cost().Equal(tt.total) {
				t.Errorf("the fill is %s, want %s", f.Cost(), tt.total)
			}
			o := execution.Order{Side: tt.side, Quantity: units(3), Limit: pln(100332, 3), State: execution.OrderWorking}
			_, booking, err := o.Fill(&f)
			if err != nil {
				t.Fatal(err)
			}
			if past := slices.Contains(booking.Breaches, fiefs.BreachPastLimit); past != tt.past {
				t.Errorf("past the limit: %t, want %t", past, tt.past)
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
		"a purchase":                 {made(ledger.NewBuy(h, instrument(t), units(10), pln(1000), pln(1).Mul(oneAndAHalf))), "buy 10 PLTEST000010 for 1000 PLN, fee 1.5 PLN, 2026-03-04"},
		"a purchase with no fee":     {made(ledger.NewBuy(h, instrument(t), units(10), pln(1000), kernel.Money{})), "buy 10 PLTEST000010 for 1000 PLN, fee 0 PLN, 2026-03-04"},
		"a price with no end":        {made(ledger.NewBuy(h, instrument(t), units(3), pln(200), kernel.Money{})), "buy 3 PLTEST000010 for 200 PLN, fee 0 PLN, 2026-03-04"},
		"a sale":                     {made(ledger.NewSell(h, instrument(t), units(4), pln(400), pln(1))), "sell 4 PLTEST000010 for 400 PLN, fee 1 PLN, 2026-03-04"},
		"a fee in another currency":  {made(ledger.NewBuy(h, instrument(t), units(10), pln(1000), money(t, 1, "EUR"))), "buy 10 PLTEST000010 for 1000 PLN, fee 1 EUR, 2026-03-04"},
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
