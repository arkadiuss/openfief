package fiefs_test

import (
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// TestBudgetBook checks what a fief has once a buy is reserved and once it is filled:
// what is reserved is still its cash, and its cost and fee are gone from it (D-236).
func TestBudgetBook(t *testing.T) {
	t.Parallel()
	ok, fees := must(t), noFees()
	b := newBudget(t)
	b = ok(b.Reserve("buy-1", &fiefs.BuyReservation{Instrument: testa(t), Units: units(10), Limit: pln(t, "100"), Fee: pln(t, "5")}, fees))
	if got := b.Book(); !got.Cash.Equal(pln(t, "5000")) || len(got.Units) != 0 {
		t.Errorf("with a buy reserved the fief has %v, want its whole lease in cash", got)
	}
	b, _, err := b.Commit("buy-1", &fiefs.Purchase{
		ID: "exec-1", Instrument: testa(t), Units: units(10), Price: pln(t, "100"), Cost: pln(t, "1000"), Fee: pln(t, "5"),
	}, fees)
	if err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if got := b.Book(); !got.Cash.Equal(pln(t, "3995")) || !got.Units[testa(t)].Equal(units(10)) {
		t.Errorf("after the buy the fief has %v, want 3995 PLN and 10 units", got)
	}
}

// TestBookValue checks the value of 10 units and 1,000 PLN, and each reason it isn't
// known. Nothing is ever put in the place of a close.
func TestBookValue(t *testing.T) {
	t.Parallel()
	other := ledger.Instrument{ISIN: testa(t).ISIN, Symbol: "TESTA.PL"}
	euros := kernel.NewMoney(kernel.NewDecimal(90, 0), currency(t, "EUR"))
	tests := map[string]struct {
		cash   string
		closes map[ledger.Instrument]fiefs.Close
		// want is the value, or why it isn't known.
		want string
		why  fiefs.UnknownWhy
		// day is why the value at the end of the day isn't known, when it differs.
		day fiefs.UnknownWhy
		// held is why it isn't known while the fief still holds the units, when that differs.
		held fiefs.UnknownWhy
	}{
		"cash and units at their close":       {cash: "1000", closes: map[ledger.Instrument]fiefs.Close{testa(t): {Price: pln(t, "90.5")}}, want: "1905"},
		"a close five trading days old":       {cash: "1000", closes: map[ledger.Instrument]fiefs.Close{testa(t): {Price: pln(t, "90"), AgeTradingDays: 5}}, want: "1900"},
		"less than nothing is nothing":        {cash: "-2000", closes: map[ledger.Instrument]fiefs.Close{testa(t): {Price: pln(t, "90")}}, want: "0"},
		"no close":                            {cash: "1000", why: fiefs.UnknownNoPrice},
		"the close of another listing":        {cash: "1000", closes: map[ledger.Instrument]fiefs.Close{other: {Price: pln(t, "90")}}, why: fiefs.UnknownNoPrice},
		"a close of zero":                     {cash: "1000", closes: map[ledger.Instrument]fiefs.Close{testa(t): {Price: pln(t, "0")}}, why: fiefs.UnknownNoPrice},
		"a close six trading days old":        {cash: "1000", closes: map[ledger.Instrument]fiefs.Close{testa(t): {Price: pln(t, "90"), AgeTradingDays: 6}}, why: fiefs.UnknownPriceTooOld},
		"a close in another currency":         {cash: "1000", closes: map[ledger.Instrument]fiefs.Close{testa(t): {Price: euros}}, why: fiefs.UnknownOtherCurrency},
		"a disputed close":                    {cash: "1000", closes: map[ledger.Instrument]fiefs.Close{testa(t): {Price: pln(t, "90"), Unknown: fiefs.UnknownPriceDisputed}}, why: fiefs.UnknownPriceDisputed},
		"a market without a calendar":         {cash: "1000", closes: map[ledger.Instrument]fiefs.Close{testa(t): {Unknown: fiefs.UnknownNoCalendar}}, why: fiefs.UnknownNoCalendar},
		"a close that may be corrected":       {cash: "1000", closes: map[ledger.Instrument]fiefs.Close{testa(t): {Price: pln(t, "90"), Provisional: true}}, want: "1900", day: fiefs.UnknownCloseProvisional},
		"a disputed one that may be, too":     {cash: "1000", closes: map[ledger.Instrument]fiefs.Close{testa(t): {Price: pln(t, "90"), Unknown: fiefs.UnknownPriceDisputed, Provisional: true}}, why: fiefs.UnknownPriceDisputed},
		"one nothing will correct":            {cash: "1000", closes: map[ledger.Instrument]fiefs.Close{testa(t): {Price: pln(t, "90"), Provisional: true, Overdue: true}}, want: "1900", held: fiefs.UnknownCloseUnconfirmed},
		"the last session's close never came": {cash: "1000", closes: map[ledger.Instrument]fiefs.Close{testa(t): {Price: pln(t, "90"), AgeTradingDays: 1, Awaited: true, Overdue: true}}, want: "1900", day: fiefs.UnknownCloseMissing},
		"the last session's close is awaited": {cash: "1000", closes: map[ledger.Instrument]fiefs.Close{testa(t): {Price: pln(t, "90"), AgeTradingDays: 1, Awaited: true}}, want: "1900", day: fiefs.UnknownCloseAwaited},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := fiefs.Book{Cash: pln(t, tt.cash), Units: map[ledger.Instrument]kernel.Quantity{testa(t): units(10)}}
			got, err := b.Value(tt.closes)
			checkValue(t, got, err, tt.want, tt.why)
			got, err = b.DayValue(tt.closes, &fiefs.Book{Cash: b.Cash})
			if tt.day != "" {
				tt.want, tt.why = "", tt.day
			}
			checkValue(t, got, err, tt.want, tt.why)
			got, err = b.DayValue(tt.closes, &b)
			if tt.held != "" {
				tt.want, tt.why = "", tt.held
			}
			checkValue(t, got, err, tt.want, tt.why)
		})
	}
}

// checkValue fails the test unless the value is want, or unknown for why.
func checkValue(t *testing.T, got kernel.Money, err error, want string, why fiefs.UnknownWhy) {
	t.Helper()
	if why == "" {
		if err != nil || !got.Equal(pln(t, want)) {
			t.Errorf("the value is %v, %v; want %s", got, err, want)
		}
		return
	}
	unknown, ok := errors.AsType[*fiefs.ValueUnknownError](err)
	if !ok || unknown.Why != why || unknown.Instrument != testa(t) || !errors.Is(err, fiefs.ErrValueUnknown) {
		t.Errorf("the value is %v, %v; want it unknown for %s of TESTA", got, err, why)
	}
}

// TestBookOldestClose checks which close is the oldest that a value rests on: only those
// of what the fief holds count, and cash rests on none.
func TestBookOldestClose(t *testing.T) {
	t.Parallel()
	second := ledger.Instrument{ISIN: testa(t).ISIN, Symbol: "TESTB"}
	third := ledger.Instrument{ISIN: testa(t).ISIN, Symbol: "TESTC"}
	closes := map[ledger.Instrument]fiefs.Close{testa(t): {Day: march(t, 4)}, second: {Day: march(t, 3)}, third: {Day: march(t, 2)}}
	b := fiefs.Book{Cash: pln(t, "1000"), Units: map[ledger.Instrument]kernel.Quantity{testa(t): units(10), second: units(1)}}
	if got := b.OldestClose(closes); !got.Equal(march(t, 3)) {
		t.Errorf("the oldest close is of %s, want 3 March", got)
	}
	if got := (&fiefs.Book{Cash: pln(t, "1000")}).OldestClose(closes); !got.IsZero() {
		t.Errorf("cash rests on a close of %s, want none", got)
	}
}

// march returns that day of March 2026.
func march(t *testing.T, n int) kernel.Date {
	t.Helper()
	d, err := kernel.NewDate(2026, time.March, n)
	if err != nil {
		t.Fatal(err)
	}
	return d
}
