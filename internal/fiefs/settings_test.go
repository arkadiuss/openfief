package fiefs_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// activeWith returns a fief with a 5,000 PLN lease the owner approved with
// terms and activated.
func activeWith(t *testing.T, terms *fiefs.Terms) *fiefs.Fief {
	t.Helper()
	f, err := fiefs.Propose("fief-1", lease(t, "5000"))
	if err != nil {
		t.Fatal(err)
	}
	approved := *terms
	if approved.Approval == "" {
		approved.Approval = "passkey-0"
	}
	if approved.DrawdownLimit.IsZero() {
		approved.DrawdownLimit = percent(50)
	}
	f = *then(t)(f.Approve(&approved))
	return then(t)(f.Activate())
}

// percent returns n percent, as a drawdown limit.
func percent(n int64) kernel.Decimal { return kernel.NewDecimal(n, 0) }

// TestApproveSetsTheTerms checks the terms the owner sets when approving a
// fief, which needs their passkey approval (D-244): an empty mode is approve_each and empty gains sweep, a compound
// fief's ceiling is at least its lease and in its currency, a sweep fief has
// none, and a drawdown limit is a percentage up to 100.
func TestApproveSetsTheTerms(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		terms     fiefs.Terms
		wantMode  fiefs.Mode
		wantGains fiefs.Gains
		wantErr   error
	}{
		{"no terms take the defaults", fiefs.Terms{}, fiefs.ModeApproveEach, fiefs.GainsSweep, nil},
		{"autotrade, compounding to a ceiling, with a drawdown limit", fiefs.Terms{Mode: fiefs.ModeAutotrade, Gains: fiefs.GainsCompound, Ceiling: pln(t, "6000"), DrawdownLimit: percent(20)}, fiefs.ModeAutotrade, fiefs.GainsCompound, nil},
		{"a ceiling equal to the lease", fiefs.Terms{Mode: fiefs.ModeDraftOnly, Gains: fiefs.GainsCompound, Ceiling: pln(t, "5000")}, fiefs.ModeDraftOnly, fiefs.GainsCompound, nil},
		{"a drawdown limit of 100", fiefs.Terms{Mode: fiefs.ModeManual, DrawdownLimit: percent(100)}, fiefs.ModeManual, fiefs.GainsSweep, nil},
		{"an unknown mode", fiefs.Terms{Mode: "yolo"}, "", "", fiefs.ErrInvalidFief},
		{"an unknown gains setting", fiefs.Terms{Gains: "reinvest"}, "", "", fiefs.ErrInvalidFief},
		{"a ceiling while sweeping", fiefs.Terms{Ceiling: pln(t, "6000")}, "", "", fiefs.ErrInvalidFief},
		{"compounding to a ceiling below the lease", fiefs.Terms{Gains: fiefs.GainsCompound, Ceiling: pln(t, "4999.99")}, "", "", fiefs.ErrInvalidFief},
		{"a negative drawdown limit", fiefs.Terms{DrawdownLimit: percent(-1)}, "", "", fiefs.ErrInvalidFief},
		{"a drawdown limit of less than nothing", fiefs.Terms{DrawdownLimit: kernel.NewDecimal(-1, -2)}, "", "", fiefs.ErrInvalidFief},
		{"a drawdown limit above 100", fiefs.Terms{DrawdownLimit: percent(101)}, "", "", fiefs.ErrInvalidFief},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			checkApprove(t, &tt.terms, tt.wantMode, tt.wantGains, tt.wantErr)
		})
	}
}

// checkApprove approves a proposed fief with terms, a passkey approval and,
// unless they set one, a drawdown limit of 50%, and checks what it set, or
// that it failed with wantErr.
func checkApprove(t *testing.T, given *fiefs.Terms, wantMode fiefs.Mode, wantGains fiefs.Gains, wantErr error) {
	t.Helper()
	terms := *given
	terms.Approval = "passkey-0"
	if terms.DrawdownLimit.IsZero() {
		terms.DrawdownLimit = percent(50)
	}
	got, err := fiefIn(t, fiefs.StateProposed).Approve(&terms)
	if wantErr != nil {
		if !errors.Is(err, wantErr) {
			t.Fatalf("err = %v; want %v", err, wantErr)
		}
		return
	}
	if err != nil || got.State != fiefs.StateApproved || got.Mode != wantMode || got.Budget.Gains() != wantGains || !got.DrawdownLimit.Equal(terms.DrawdownLimit) {
		t.Fatalf("Approve = %s, %s, %s, %s, %v", got.State, got.Mode, got.Budget.Gains(), got.DrawdownLimit, err)
	}
}

// TestApproveRefuses checks that a new fief needs the owner's passkey
// approval (D-244) and a drawdown limit (D-246), and a ceiling in its lease's
// currency.
func TestApproveRefuses(t *testing.T) {
	t.Parallel()
	usd, err := kernel.ParseMoney("6000", currency(t, "USD"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fiefIn(t, fiefs.StateProposed).Approve(&fiefs.Terms{Approval: "passkey-0"}); !errors.Is(err, fiefs.ErrInvalidFief) {
		t.Errorf("a new fief with no drawdown limit: err = %v; want ErrInvalidFief (D-246)", err)
	}
	if _, err := fiefIn(t, fiefs.StateProposed).Approve(&fiefs.Terms{DrawdownLimit: percent(50)}); !errors.Is(err, fiefs.ErrApprovalNeeded) {
		t.Errorf("a new fief with no passkey approval: err = %v; want ErrApprovalNeeded", err)
	}
	if _, err := fiefIn(t, fiefs.StateProposed).Approve(&fiefs.Terms{Approval: "passkey-0", Gains: fiefs.GainsCompound, Ceiling: usd, DrawdownLimit: percent(50)}); !isMismatch(err) {
		t.Errorf("a ceiling in USD: err = %v; want a currency mismatch", err)
	}
}

// TestChangeMode checks every change of mode between the four, with and
// without the owner's passkey approval: raising the agent's autonomy
// (draft_only < manual < approve_each < autotrade) needs it, lowering it or
// keeping it does not, and a refused change leaves the fief as it was
// (D-235, D-244).
func TestChangeMode(t *testing.T) {
	t.Parallel()
	for i, from := range fiefs.Modes() {
		for j, to := range fiefs.Modes() {
			for _, by := range []fiefs.Approval{"", "passkey-1"} {
				t.Run(fmt.Sprintf("%s to %s approved %t", from, to, by != ""), func(t *testing.T) {
					t.Parallel()
					checkModeChange(t, from, to, by, j > i)
				})
			}
		}
	}
}

// checkModeChange changes an active fief's mode, first from, to the mode to
// with the approval by, and checks it: refused without one when it raises the mode.
func checkModeChange(t *testing.T, from, to fiefs.Mode, by fiefs.Approval, raises bool) {
	t.Helper()
	f := activeWith(t, &fiefs.Terms{Mode: from})
	got, err := f.ChangeMode(to, by)
	if raises && by == "" {
		if !errors.Is(err, fiefs.ErrApprovalNeeded) || f.Mode != from {
			t.Fatalf("err = %v, mode %s; want ErrApprovalNeeded and %s", err, f.Mode, from)
		}
		return
	}
	if err != nil || got.Mode != to || got.State != fiefs.StateActive {
		t.Fatalf("ChangeMode = %s, %s, %v; want active in %s", got.State, got.Mode, err, to)
	}
}

// TestChangeModeRefuses checks that only an active fief's mode changes
// (D-239), and only to one of the four.
func TestChangeModeRefuses(t *testing.T) {
	t.Parallel()
	suspended := then(t)(activeWith(t, &fiefs.Terms{Mode: fiefs.ModeAutotrade}).Suspend(fiefs.SuspensionKill))
	if _, err := suspended.ChangeMode(fiefs.ModeDraftOnly, ""); !errors.Is(err, fiefs.ErrTransition) {
		t.Errorf("changing a suspended fief's mode: err = %v; want ErrTransition (D-239)", err)
	}
	if _, err := activeWith(t, &fiefs.Terms{}).ChangeMode("yolo", "passkey-1"); !errors.Is(err, fiefs.ErrInvalidFief) {
		t.Errorf("an unknown mode: err = %v; want ErrInvalidFief", err)
	}
}

// TestDraftOnlyReservesNothing checks that a fief in draft_only mode reserves
// nothing, for a buy or a sale, while one in manual mode reserves as an
// approve_each or autotrade fief does.
func TestDraftOnlyReservesNothing(t *testing.T) {
	t.Parallel()
	draft := activeWith(t, &fiefs.Terms{Mode: fiefs.ModeDraftOnly})
	if _, err := draft.Reserve("i-1", notional(t, "10"), noFees()); !errors.Is(err, fiefs.ErrDraftOnly) {
		t.Errorf("a buy: err = %v; want ErrDraftOnly", err)
	}
	draft.Budget = buy(t, &draft.Budget, 1, "100", "0")
	if _, err := draft.ReserveSale("s-1", saleReservation(t, 1, "100", "0"), noFees()); !errors.Is(err, fiefs.ErrDraftOnly) {
		t.Errorf("a sale: err = %v; want ErrDraftOnly", err)
	}
	manual := activeWith(t, &fiefs.Terms{Mode: fiefs.ModeManual})
	if _, err := manual.Reserve("i-1", notional(t, "10"), noFees()); err != nil {
		t.Errorf("a manual fief's buy: %v", err)
	}
}

// compoundSale buys 10 units of TESTA for 1,000 PLN with no fees, sells them
// for proceeds, and returns the fief and the sale's booking.
func compoundSale(t *testing.T, f *fiefs.Fief, id fiefs.ReservationID, proceeds string) (*fiefs.Fief, fiefs.Booking) {
	t.Helper()
	f.Budget = buy(t, &f.Budget, 10, "1000", "0")
	f = then(t)(f.ReserveSale(id, saleReservation(t, 10, "100", "0"), noFees()))
	next, booking, err := f.Sell(id, sale(t, 10, "1000", proceeds, "0"), noFees())
	if err != nil {
		t.Fatal(err)
	}
	return then(t)(next.Release(id)), booking
}

// TestCompoundingGains checks the gains setting: a sweep fief sweeps a sale's
// gain above its shortfall, as before, while a compound fief's gain raises
// its lease up to the ceiling the owner set, 5,500 PLN on a 5,000 PLN lease,
// and only what is above it is swept. Usage stays at cost: nothing is held
// once the units are sold. A lease change above the ceiling is refused.
func TestCompoundingGains(t *testing.T) {
	t.Parallel()
	sweep := activeWith(t, &fiefs.Terms{})
	sweep, booking := compoundSale(t, sweep, "s-1", "1300")
	equalMoney(t, "swept", booking.Swept, pln(t, "300"))
	equalMoney(t, "compounded", booking.Compounded, pln(t, "0"))
	equalMoney(t, "sweep lease", sweep.Budget.Lease().Amount(), pln(t, "5000"))

	f := activeWith(t, &fiefs.Terms{Gains: fiefs.GainsCompound, Ceiling: pln(t, "5500")})
	f, booking = compoundSale(t, f, "s-1", "1300")
	equalMoney(t, "first swept", booking.Swept, pln(t, "0"))
	equalMoney(t, "first compounded", booking.Compounded, pln(t, "300"))
	equalMoney(t, "lease after the first", f.Budget.Lease().Amount(), pln(t, "5300"))
	f, booking = compoundSale(t, f, "s-2", "1400")
	equalMoney(t, "second swept", booking.Swept, pln(t, "200"))
	equalMoney(t, "second compounded", booking.Compounded, pln(t, "200"))
	equalMoney(t, "lease at the ceiling", f.Budget.Lease().Amount(), pln(t, "5500"))
	equalMoney(t, "used", f.Budget.Used(), pln(t, "0"))

	if _, err := f.ChangeLease(lease(t, "5500.01"), "passkey-1"); !errors.Is(err, fiefs.ErrAboveCeiling) {
		t.Errorf("a lease above the ceiling: err = %v; want ErrAboveCeiling", err)
	}
	if got, err := f.ChangeLease(lease(t, "5200"), "passkey-1"); err != nil || !got.Budget.Lease().Amount().Equal(pln(t, "5200")) {
		t.Errorf("a lease below the ceiling: %s, %v", got.Budget.Lease().Amount(), err)
	}
	if ceiling, ok := f.Budget.Ceiling(); !ok || !ceiling.Equal(pln(t, "5500")) {
		t.Errorf("Ceiling = %s, %t; want 5500 PLN", ceiling, ok)
	}
	if _, ok := sweep.Budget.Ceiling(); ok {
		t.Error("a sweep fief has a ceiling")
	}
}

// TestCompoundingFillsTheShortfallFirst checks that a compound fief's gain
// fills its shortfall of fees and losses before it raises the lease.
func TestCompoundingFillsTheShortfallFirst(t *testing.T) {
	t.Parallel()
	f := activeWith(t, &fiefs.Terms{Gains: fiefs.GainsCompound, Ceiling: pln(t, "6000")})
	f.Budget = buy(t, &f.Budget, 10, "1000", "50")
	f = then(t)(f.ReserveSale("s-1", saleReservation(t, 10, "100", "0"), noFees()))
	got, booking, err := f.Sell("s-1", sale(t, 10, "1000", "1100", "0"), noFees())
	if err != nil {
		t.Fatal(err)
	}
	equalMoney(t, "compounded", booking.Compounded, pln(t, "50"))
	equalMoney(t, "swept", booking.Swept, pln(t, "0"))
	equalMoney(t, "lease", got.Budget.Lease().Amount(), pln(t, "5050"))
	equalMoney(t, "shortfall", got.Budget.Usage().Shortfall, pln(t, "0"))
}

// TestCheckDrawdown checks the drawdown limit: with a limit of 20% and a
// peak of 1,000 PLN, a value of 800 PLN or less suspends an active fief with
// cause drawdown_limit and asks for an attention item offering a sell-all,
// while 800.01
// PLN does nothing. Nothing is sold: the budget is as it was. A fief already
// suspended is left as it is, and one not yet approved has no limit to check.
func TestCheckDrawdown(t *testing.T) {
	t.Parallel()
	killed := then(t)(activeWith(t, &fiefs.Terms{DrawdownLimit: percent(20)}).Suspend(fiefs.SuspensionKill))
	tests := []struct {
		name          string
		fief          *fiefs.Fief
		value         string
		reached, item bool
		want          fiefs.State
		cause         fiefs.Suspension
	}{
		{"above the limit", activeWith(t, &fiefs.Terms{DrawdownLimit: percent(20)}), "800.01", false, false, fiefs.StateActive, ""},
		{"at the limit", activeWith(t, &fiefs.Terms{DrawdownLimit: percent(20)}), "800", true, true, fiefs.StateSuspended, fiefs.SuspensionDrawdownLimit},
		{"past the limit", activeWith(t, &fiefs.Terms{DrawdownLimit: percent(20)}), "0", true, true, fiefs.StateSuspended, fiefs.SuspensionDrawdownLimit},
		{"a killed fief", killed, "500", true, false, fiefs.StateSuspended, fiefs.SuspensionKill},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, check, err := tt.fief.CheckDrawdown(pln(t, "1000"), pln(t, tt.value))
			if err != nil {
				t.Fatal(err)
			}
			want := fiefs.DrawdownCheck{Reached: tt.reached, RaiseSellAll: tt.item}
			if check != want || got.State != tt.want || got.Suspension != tt.cause {
				t.Fatalf("CheckDrawdown = %+v, %s, %q; want %+v, %s, %q", check, got.State, got.Suspension, want, tt.want, tt.cause)
			}
			if !got.Budget.Used().Equal(tt.fief.Budget.Used()) || len(got.Budget.Reservations()) != 0 {
				t.Errorf("the check changed the budget")
			}
		})
	}
}

// TestCheckDrawdownRefuses checks what a drawdown check cannot take: no
// peak, a negative value, another currency, or a fief with no limit yet.
func TestCheckDrawdownRefuses(t *testing.T) {
	t.Parallel()
	f := activeWith(t, &fiefs.Terms{DrawdownLimit: percent(20)})
	usd, err := kernel.ParseMoney("1", currency(t, "USD"))
	if err != nil {
		t.Fatal(err)
	}
	for name, pv := range map[string][2]kernel.Money{
		"no peak":          {pln(t, "0"), pln(t, "0")},
		"a negative value": {pln(t, "1000"), pln(t, "-1")},
	} {
		if _, _, err := f.CheckDrawdown(pv[0], pv[1]); !errors.Is(err, fiefs.ErrInvalidAmount) {
			t.Errorf("%s: err = %v; want ErrInvalidAmount", name, err)
		}
	}
	if _, _, err := fiefIn(t, fiefs.StateProposed).CheckDrawdown(pln(t, "1000"), pln(t, "0")); !errors.Is(err, fiefs.ErrInvalidFief) {
		t.Errorf("a proposed fief: err = %v; want ErrInvalidFief", err)
	}
	if _, _, err := f.CheckDrawdown(usd, pln(t, "1")); !isMismatch(err) {
		t.Errorf("a peak in USD: err = %v; want a currency mismatch", err)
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
	f = then(t)(f.ChangeLease(lease(t, "5200"), "passkey-1"))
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
	f = then(t)(f.ChangeLease(full, "passkey-1"))
	if state == fiefs.StateSuspended {
		return then(t)(f.Suspend(fiefs.SuspensionKill))
	}
	return then(t)(f.Revoke())
}

// TestSellAll checks the owner's sell-all of a suspended or revoked fief:
// one complete exit of every holding, all its units no other sale reserved,
// at the limit the owner's step sets, each paying its fee from the round-trip
// exit-fee reserve, so a lease used to the last grosz takes them, TESTB's
// whose buy reserved none included: a complete exit is never refused for its
// fee. It changes the usage by nothing, and a second sell-all finds nothing
// left to sell.
func TestSellAll(t *testing.T) {
	t.Parallel()
	limits := map[ledger.Instrument]kernel.Money{testa(t): pln(t, "5"), testb(t): pln(t, "9")}
	for _, state := range []fiefs.State{fiefs.StateSuspended, fiefs.StateRevoked} {
		t.Run(string(state), func(t *testing.T) {
			t.Parallel()
			f := fullyUsed(t, state)
			used := f.Budget.Used()
			got, exits, err := f.SellAll(&fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-2", Limits: limits}, minFee())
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
			again, more, err := got.SellAll(&fiefs.SellAllRequest{ID: "sa-2", Approval: "passkey-3", Limits: limits}, minFee())
			if err != nil || len(more) != 0 || len(again.Budget.Reservations()) != 3 {
				t.Errorf("a second sell-all: %v, %v", more, err)
			}
		})
	}
}

// TestSellAllRefuses checks what a sell-all needs: the owner's own approval,
// an ID, a suspended or revoked fief whose holdings are not handed over, and
// a limit price for every holding. A refused sell-all reserves nothing. A
// kill sells nothing: only a sell-all does.
func TestSellAllRefuses(t *testing.T) {
	t.Parallel()
	limits := map[ledger.Instrument]kernel.Money{testa(t): pln(t, "5"), testb(t): pln(t, "9")}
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
		{"no approval", suspended, fiefs.SellAllRequest{ID: "sa-1", Limits: limits}, fiefs.ErrApprovalNeeded},
		{"no ID", suspended, fiefs.SellAllRequest{Approval: "passkey-1", Limits: limits}, fiefs.ErrInvalidFief},
		{"an active fief", holdingTwo(t), fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-1", Limits: limits}, fiefs.ErrNotActive},
		{"a handed-over fief", handed, fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-1", Limits: limits}, fiefs.ErrNotActive},
		{"a holding with no limit", suspended, fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-1", Limits: map[ledger.Instrument]kernel.Money{testa(t): pln(t, "5")}}, fiefs.ErrInvalidAmount},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, _, err := tt.fief.SellAll(&tt.req, minFee()); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v; want %v", err, tt.want)
			}
			if len(tt.fief.Budget.Reservations()) != 0 {
				t.Errorf("a refused sell-all reserved")
			}
		})
	}
}
