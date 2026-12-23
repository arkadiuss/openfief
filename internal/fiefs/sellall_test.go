package fiefs_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// quote returns a quote of the session now open at price PLN, its tick not
// known.
func quote(t *testing.T, price string) fiefs.Quote {
	t.Helper()
	return fiefs.Quote{Price: pln(t, price), Basis: fiefs.QuoteSession}
}

// decimalOf parses s.
func decimalOf(t *testing.T, s string) kernel.Decimal {
	t.Helper()
	d, err := kernel.ParseDecimal(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// TestSalePrice checks a sell-all's price (D-266): the percentage below the
// quote, exact without a tick, and with one rounded up to it once, so never
// further below the quote than the percentage says; the percentage is above 0
// and under 100, and only a usable quote prices, a last close included.
func TestSalePrice(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name               string
		quote, tick, below string
		want               string
		err                error
	}{
		{"3% below, exact", "33.33", "0", "3", "32.3301", nil},
		{"rounded up to a grosz", "33.33", "0.01", "3", "32.34", nil},
		{"on a tick already", "100", "0.01", "3", "97", nil},
		{"rounded up to a nickel", "100.1", "0.05", "3", "97.1", nil},
		{"a tick wider than the percentage gives the quote", "10", "1", "3", "10", nil},
		{"a fraction of a percent", "100", "0", "0.01", "99.99", nil},
		{"just under 100%", "100", "0", "99.99", "0.01", nil},
		{"0%", "100", "0", "0", "", fiefs.ErrInvalidAmount},
		{"a negative percentage", "100", "0", "-3", "", fiefs.ErrInvalidAmount},
		{"100%", "100", "0", "100", "", fiefs.ErrInvalidAmount},
		{"a negative tick", "100", "-0.01", "3", "", fiefs.ErrInvalidAmount},
		{"a quote of zero", "0", "0", "3", "", fiefs.ErrNoQuote},
		{"a negative quote", "-1", "0", "3", "", fiefs.ErrNoQuote},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			q := quote(t, tt.quote)
			q.Tick = decimalOf(t, tt.tick)
			got, err := fiefs.SalePrice(&q, decimalOf(t, tt.below))
			if !errors.Is(err, tt.err) {
				t.Fatalf("err = %v; want %v", err, tt.err)
			}
			if tt.err == nil {
				equalMoney(t, "price", got, pln(t, tt.want))
			}
		})
	}
	if got := fiefs.DefaultSalePercent(); !got.Equal(percent(3)) {
		t.Errorf("DefaultSalePercent = %s; want 3", got)
	}
}

// TestQuoteUsable checks which quotes price an order (D-278): one from the open
// session, and the last close up to five trading days old, with a basis that fits
// its age; and that an older one is well formed and too old, not malformed.
func TestQuoteUsable(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		basis              fiefs.QuoteBasis
		age                int
		wellFormed, usable bool
	}{
		"from the open session":                      {fiefs.QuoteSession, 0, true, true},
		"from the open session, a day old":           {fiefs.QuoteSession, 1, false, false},
		"the latest session's close":                 {fiefs.QuoteLastClose, 0, true, true},
		"a close five trading days old":              {fiefs.QuoteLastClose, 5, true, true},
		"a close six trading days old":               {fiefs.QuoteLastClose, 6, true, false},
		"a close of a negative age":                  {fiefs.QuoteLastClose, -1, false, false},
		"the last close in a session":                {fiefs.QuoteLastCloseInSession, 1, true, true},
		"the last close in a session, five days old": {fiefs.QuoteLastCloseInSession, 5, true, true},
		"the last close in a session, six days old":  {fiefs.QuoteLastCloseInSession, 6, true, false},
		"a last close from the session itself":       {fiefs.QuoteLastCloseInSession, 0, false, false},
		"no basis":                                   {"", 0, false, false},
		"an unknown basis":                           {"yesterday", 0, false, false},
	} {
		q := fiefs.Quote{Price: pln(t, "100"), Basis: tt.basis, AgeTradingDays: tt.age}
		if q.WellFormed() != tt.wellFormed || q.Usable() != tt.usable {
			t.Errorf("%s: well formed %t, usable %t; want %t, %t", name, q.WellFormed(), q.Usable(), tt.wellFormed, tt.usable)
		}
		if _, err := fiefs.SalePrice(&q, fiefs.DefaultSalePercent()); (err == nil) != tt.usable || (err != nil && !errors.Is(err, fiefs.ErrNoQuote)) {
			t.Errorf("%s: SalePrice's err = %v; want ErrNoQuote unless usable", name, err)
		}
	}
	if got := fiefs.QuoteBases(); len(got) != 3 {
		t.Errorf("QuoteBases = %v; want three", got)
	}
}

// TestSellAllAtAConfirmedPrice checks a holding whose only price is
// more than five trading days old: it is sold only at the price the owner confirmed for it, as it
// is, while the other is priced from its quote. A confirmed price beside a
// usable quote is refused.
func TestSellAllAtAConfirmedPrice(t *testing.T) {
	t.Parallel()
	f := then(t)(holdingTwo(t).Suspend(fiefs.SuspensionKill))
	stale := quote(t, "18")
	stale.Basis, stale.AgeTradingDays = fiefs.QuoteLastClose, 6
	r := fiefs.SellAllRequest{
		ID: "sa-1", Approval: "passkey-2", BelowPercent: fiefs.DefaultSalePercent(),
		Quotes: map[ledger.Instrument]fiefs.Quote{testa(t): quote(t, "10"), testb(t): stale},
	}
	r.Confirmed = map[ledger.Instrument]kernel.Money{testb(t): pln(t, "17")}
	_, exits, _, err := f.SellAll(&r, minFee())
	if err != nil || len(exits) != 2 {
		t.Fatalf("SellAll = %v, %v", exits, err)
	}
	equalMoney(t, "priced from its quote", exits[0].Limit, pln(t, "9.7"))
	equalMoney(t, "at the confirmed price", exits[1].Limit, pln(t, "17"))

	r.Confirmed = map[ledger.Instrument]kernel.Money{testb(t): pln(t, "0")}
	if _, _, _, err := f.SellAll(&r, minFee()); !errors.Is(err, fiefs.ErrInvalidAmount) {
		t.Errorf("a confirmed price of zero: err = %v; want ErrInvalidAmount", err)
	}
	r.Confirmed = map[ledger.Instrument]kernel.Money{testa(t): pln(t, "9"), testb(t): pln(t, "17")}
	if _, _, _, err := f.SellAll(&r, minFee()); !errors.Is(err, fiefs.ErrInvalidAmount) {
		t.Errorf("a confirmed price beside a quote: err = %v; want ErrInvalidAmount", err)
	}
}

// TestSellAllLeavesTheUnpriced checks that a holding with no price doesn't hold
// back the rest (D-271): the other is sold, and it comes back with its units, and
// nothing reserved, for the owner to price in a sell-all of its own. A quote
// that is missing, too old, zero, in another currency or with a
// negative tick prices nothing.
func TestSellAllLeavesTheUnpriced(t *testing.T) {
	t.Parallel()
	stale, offTick, usd := quote(t, "18"), quote(t, "18"), quote(t, "18")
	stale.Basis, stale.AgeTradingDays = fiefs.QuoteLastClose, 6
	offTick.Tick = decimalOf(t, "-0.01")
	usd.Price = kernel.NewMoney(usd.Price.Amount(), currency(t, "USD"))
	for name, q := range map[string]fiefs.Quote{"no quote": {}, "a stale quote": stale, "a quote of zero": quote(t, "0"), "a quote in USD": usd, "a negative tick": offTick} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkUnpriced(t, q)
		})
	}
}

// checkUnpriced sells all of two holdings of which q, that of TESTB, prices
// nothing, then again with the price the owner gave it.
func checkUnpriced(t *testing.T, q fiefs.Quote) {
	t.Helper()
	f := then(t)(holdingTwo(t).Suspend(fiefs.SuspensionKill))
	r := fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-2", BelowPercent: percent(3), Quotes: map[ledger.Instrument]fiefs.Quote{testa(t): quote(t, "10"), testb(t): q}}
	next, exits, unpriced, err := f.SellAll(&r, minFee())
	if err != nil || len(next.Budget.Reservations()) != 1 {
		t.Fatalf("SellAll: %d reservations, %v; want one", len(next.Budget.Reservations()), err)
	}
	soldOnly(t, exits, testa(t))
	if len(unpriced) != 1 || unpriced[0].Instrument != testb(t) || !unpriced[0].Units.Equal(units(10)) {
		t.Fatalf("unpriced = %v; want 10 units of TESTB", unpriced)
	}
	r.ID, r.Confirmed = "sa-2", map[ledger.Instrument]kernel.Money{testb(t): pln(t, "17")}
	_, exits, unpriced, err = next.SellAll(&r, minFee())
	if err != nil || len(unpriced) != 0 {
		t.Fatalf("once the owner priced it: unpriced %v, %v", unpriced, err)
	}
	soldOnly(t, exits, testb(t))
}

// soldOnly checks that exits sell in and nothing else.
func soldOnly(t *testing.T, exits []fiefs.Exit, in ledger.Instrument) {
	t.Helper()
	if len(exits) != 1 || exits[0].Instrument != in {
		t.Fatalf("exits = %v; want only %s", exits, in.Symbol)
	}
}

// TestSellAllWithNoPrices checks that a sell-all with no price for any holding
// returns every one, and sells nothing (D-271).
func TestSellAllWithNoPrices(t *testing.T) {
	t.Parallel()
	f := then(t)(holdingTwo(t).Suspend(fiefs.SuspensionKill))
	if _, exits, unpriced, err := f.SellAll(&fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-2", BelowPercent: percent(3)}, minFee()); err != nil || len(exits) != 0 || len(unpriced) != 2 {
		t.Errorf("with no quotes: %v, %v, %v; want both back", exits, unpriced, err)
	}
}

// testb is a second synthetic instrument.
func testb(t *testing.T) ledger.Instrument {
	t.Helper()
	isin, err := ledger.ParseISIN("PLTEST000028")
	if err != nil {
		t.Fatal(err)
	}
	return ledger.Instrument{ISIN: isin, Symbol: "TESTB"}
}

// holdingTwo returns an active fief holding 996 units of TESTA, its lease
// bought with their exit-fee reserve under minFee, and 10 units of TESTB
// bought with none, on a lease of 5,200 PLN.
func holdingTwo(t *testing.T) *fiefs.Fief {
	t.Helper()
	f := activeWith(t, &fiefs.Terms{Mode: fiefs.ModeAutotrade})
	f = then(t)(f.ChangeLease(lease(t, "5200"), "passkey-1", worth(t, "5000")))
	r := &fiefs.BuyReservation{Instrument: testb(t), Units: units(10), Limit: pln(t, "10"), Fee: pln(t, "0")}
	f = then(t)(f.Reserve("b-1", r, noFees()))
	p := &fiefs.Purchase{ID: fillID(), Instrument: testb(t), Units: units(10), Price: pln(t, "10"), Cost: pln(t, "100"), Fee: pln(t, "0")}
	f = booked(t)(f.Commit("b-1", p, noFees()))
	f = then(t)(f.Release("b-1"))
	f.Budget = buyWith(t, &f.Budget, 996, "4980", "10", minFee())
	return f
}

// fullyUsed returns holdingTwo's fief with 6 of its TESTA units reserved for
// a sale, its lease lowered to what it uses, brought to state, suspended by a
// kill or revoked.
func fullyUsed(t *testing.T, state fiefs.State) *fiefs.Fief {
	t.Helper()
	f := holdingTwo(t)
	f = then(t)(f.ReserveSale("s-1", saleReservation(t, 6, "5", "0"), minFee()))
	full, err := fiefs.NewLease(f.Budget.Used())
	if err != nil {
		t.Fatal(err)
	}
	f = then(t)(f.ChangeLease(full, "passkey-1", worth(t, "5200")))
	if state == fiefs.StateSuspended {
		return then(t)(f.Suspend(fiefs.SuspensionKill))
	}
	return then(t)(f.Revoke(owner(t)))
}

// TestSellAll checks the owner's sell-all of a suspended or revoked fief:
// one complete exit of every holding, all its units no other sale reserved,
// at half its latest quote, the owner's percentage, each paying its fee from the round-trip
// exit-fee reserve, so a lease used to the last grosz takes them, TESTB's
// whose buy reserved none included: a complete exit is never refused for its
// fee. It changes the usage by nothing, and a second sell-all finds nothing
// left to sell.
func TestSellAll(t *testing.T) {
	t.Parallel()
	quotes := map[ledger.Instrument]fiefs.Quote{testa(t): quote(t, "10"), testb(t): quote(t, "18")}
	for _, state := range []fiefs.State{fiefs.StateSuspended, fiefs.StateRevoked} {
		t.Run(string(state), func(t *testing.T) {
			t.Parallel()
			f := fullyUsed(t, state)
			used := f.Budget.Used()
			got, exits, _, err := f.SellAll(&fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-2", BelowPercent: percent(50), Quotes: quotes}, minFee())
			if err != nil {
				t.Fatal(err)
			}
			want := []fiefs.Exit{
				{Reservation: "sa-1/PLTEST000010", Instrument: testa(t), Units: units(990), Limit: pln(t, "5")},
				{Reservation: "sa-1/PLTEST000028", Instrument: testb(t), Units: units(10), Limit: pln(t, "9")},
			}
			if fmt.Sprint(exits) != fmt.Sprint(want) {
				t.Fatalf("exits = %v; want %v", exits, want)
			}
			equalMoney(t, "used", got.Budget.Used(), used)
			if got.State != state || len(got.Budget.Reservations()) != 3 {
				t.Errorf("after the sell-all: %s with %d reservations", got.State, len(got.Budget.Reservations()))
			}
			again, more, _, err := got.SellAll(&fiefs.SellAllRequest{ID: "sa-2", Approval: "passkey-3", BelowPercent: percent(50), Quotes: quotes}, minFee())
			if err != nil || len(more) != 0 || len(again.Budget.Reservations()) != 3 {
				t.Errorf("a second sell-all: %v, %v", more, err)
			}
		})
	}
}

// TestSellAllOfOneISINUnderTwoSymbols checks that a fief holding one ISIN under
// two venue symbols, two holdings of the ledger, still sells both: each exit
// has a reservation of its own, always the same one.
func TestSellAllOfOneISINUnderTwoSymbols(t *testing.T) {
	t.Parallel()
	renamed := testa(t)
	renamed.Symbol = "TESTANEW"
	f := holdingTwo(t)
	f = then(t)(f.Reserve("b-2", &fiefs.BuyReservation{Instrument: renamed, Units: units(1), Limit: pln(t, "10"), Fee: pln(t, "0")}, noFees()))
	p := &fiefs.Purchase{ID: fillID(), Instrument: renamed, Units: units(1), Price: pln(t, "10"), Cost: pln(t, "10"), Fee: pln(t, "0")}
	f = booked(t)(f.Commit("b-2", p, noFees()))
	f = then(t)(f.Suspend(fiefs.SuspensionKill))
	quotes := map[ledger.Instrument]fiefs.Quote{testa(t): quote(t, "10"), testb(t): quote(t, "18"), renamed: quote(t, "10")}
	_, exits, _, err := f.SellAll(&fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-2", BelowPercent: percent(50), Quotes: quotes}, noFees())
	if err != nil {
		t.Fatal(err)
	}
	want := []fiefs.ReservationID{"sa-1/PLTEST000010", "sa-1/PLTEST000010/TESTANEW", "sa-1/PLTEST000028"}
	got := make([]fiefs.ReservationID, 0, len(exits))
	for _, e := range exits {
		got = append(got, e.Reservation)
	}
	if !slices.Equal(got, want) {
		t.Errorf("reservations = %v; want %v", got, want)
	}
}

// TestSellAllRefuses checks what a sell-all needs: the owner's own approval,
// an ID, a suspended or revoked fief whose holdings are not handed over, a
// percentage in range. A refused sell-all reserves nothing. A
// kill sells nothing: only a sell-all does.
func TestSellAllRefuses(t *testing.T) {
	t.Parallel()
	quotes := map[ledger.Instrument]fiefs.Quote{testa(t): quote(t, "10"), testb(t): quote(t, "18")}
	suspended := then(t)(holdingTwo(t).Suspend(fiefs.SuspensionKill))
	if len(suspended.Budget.Reservations()) != 0 {
		t.Fatalf("a kill reserved a sale: %v", suspended.Budget.Reservations())
	}
	handed := then(t)(fiefIn(t, fiefs.StateRevoked).HandOver(handOverAt(), nil))
	tests := []struct {
		name string
		fief *fiefs.Fief
		req  fiefs.SellAllRequest
		want error
	}{
		{"no approval", suspended, fiefs.SellAllRequest{ID: "sa-1", BelowPercent: percent(50), Quotes: quotes}, fiefs.ErrApprovalNeeded},
		{"no ID", suspended, fiefs.SellAllRequest{Approval: "passkey-1", BelowPercent: percent(50), Quotes: quotes}, fiefs.ErrInvalidFief},
		{"an active fief", holdingTwo(t), fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-1", BelowPercent: percent(50), Quotes: quotes}, fiefs.ErrNotActive},
		{"a handed-over fief", handed, fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-1", BelowPercent: percent(50), Quotes: quotes}, fiefs.ErrNotActive},
		{"no percentage", suspended, fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-1", Quotes: quotes}, fiefs.ErrInvalidAmount},
		{"100 percent below", suspended, fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-1", BelowPercent: percent(100), Quotes: quotes}, fiefs.ErrInvalidAmount},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, _, _, err := tt.fief.SellAll(&tt.req, minFee()); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v; want %v", err, tt.want)
			}
			if len(tt.fief.Budget.Reservations()) != 0 {
				t.Errorf("a refused sell-all reserved")
			}
		})
	}
}
