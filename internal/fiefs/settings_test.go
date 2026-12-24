package fiefs_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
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
	approved.Thesis = thesisText()
	if approved.Mode == "" {
		approved.Mode = fiefs.ModeApproveEach
	}
	if approved.Account == "" {
		approved.Account, approved.Connection = "account-1", accountFor(approved.Mode)
	}
	if approved.DrawdownLimit.IsZero() {
		approved.DrawdownLimit = percent(50)
	}
	f = *then(t)(f.Approve(&approved))
	return then(t)(f.Activate())
}

// accountFor returns the connection of an account a fief in mode can have: none
// for manual, a trading connection for any other.
func accountFor(mode fiefs.Mode) fiefs.Connection {
	if mode == fiefs.ModeManual {
		return fiefs.ConnectionNone
	}
	return fiefs.ConnectionTrading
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
		{"the suggested mode, sweeping by default", fiefs.Terms{Mode: fiefs.SuggestedMode}, fiefs.ModeApproveEach, fiefs.GainsSweep, nil},
		{"no mode", fiefs.Terms{}, "", "", fiefs.ErrInvalidFief},
		{"autotrade, compounding to a ceiling, with a drawdown limit", fiefs.Terms{Mode: fiefs.ModeAutotrade, Gains: fiefs.GainsCompound, Ceiling: pln(t, "6000"), DrawdownLimit: percent(20)}, fiefs.ModeAutotrade, fiefs.GainsCompound, nil},
		{"a ceiling equal to the lease", fiefs.Terms{Mode: fiefs.ModeDraftOnly, Gains: fiefs.GainsCompound, Ceiling: pln(t, "5000")}, fiefs.ModeDraftOnly, fiefs.GainsCompound, nil},
		{"a drawdown limit of 100", fiefs.Terms{Mode: fiefs.ModeManual, DrawdownLimit: percent(100)}, fiefs.ModeManual, fiefs.GainsSweep, nil},
		{"an unknown mode", fiefs.Terms{Mode: "yolo"}, "", "", fiefs.ErrInvalidFief},
		{"an unknown gains setting", fiefs.Terms{Mode: fiefs.ModeApproveEach, Gains: "reinvest"}, "", "", fiefs.ErrInvalidFief},
		{"a ceiling while sweeping", fiefs.Terms{Mode: fiefs.ModeApproveEach, Ceiling: pln(t, "6000")}, "", "", fiefs.ErrInvalidFief},
		{"compounding to a ceiling below the lease", fiefs.Terms{Mode: fiefs.ModeApproveEach, Gains: fiefs.GainsCompound, Ceiling: pln(t, "4999.99")}, "", "", fiefs.ErrInvalidFief},
		{"a negative drawdown limit", fiefs.Terms{Mode: fiefs.ModeApproveEach, DrawdownLimit: percent(-1)}, "", "", fiefs.ErrInvalidFief},
		{"a drawdown limit of less than nothing", fiefs.Terms{Mode: fiefs.ModeApproveEach, DrawdownLimit: kernel.NewDecimal(-1, -2)}, "", "", fiefs.ErrInvalidFief},
		{"a drawdown limit above 100", fiefs.Terms{Mode: fiefs.ModeApproveEach, DrawdownLimit: percent(101)}, "", "", fiefs.ErrInvalidFief},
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
	terms.Approval, terms.Thesis, terms.Account, terms.Connection = "passkey-0", thesisText(), "account-1", accountFor(terms.Mode)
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
	if _, err := fiefIn(t, fiefs.StateProposed).Approve(&fiefs.Terms{Approval: "passkey-0", Thesis: thesisText(), Account: "account-1", Connection: fiefs.ConnectionTrading, Mode: fiefs.ModeApproveEach}); !errors.Is(err, fiefs.ErrInvalidFief) {
		t.Errorf("a new fief with no drawdown limit: err = %v; want ErrInvalidFief (D-246)", err)
	}
	if _, err := fiefIn(t, fiefs.StateProposed).Approve(&fiefs.Terms{DrawdownLimit: percent(50)}); !errors.Is(err, fiefs.ErrApprovalNeeded) {
		t.Errorf("a new fief with no passkey approval: err = %v; want ErrApprovalNeeded", err)
	}
	if _, err := fiefIn(t, fiefs.StateProposed).Approve(&fiefs.Terms{Approval: "passkey-0", Thesis: thesisText(), Account: "account-1", Connection: fiefs.ConnectionTrading, Mode: fiefs.ModeApproveEach, Gains: fiefs.GainsCompound, Ceiling: usd, DrawdownLimit: percent(50)}); !isMismatch(err) {
		t.Errorf("a ceiling in USD: err = %v; want a currency mismatch", err)
	}
}

// TestModesOfAnAccount checks which modes a fief can have on an account with a
// trading connection and without one (D-269), at approval and in a change of
// mode: manual only without, approve_each and autotrade only with, and
// draft_only on both. No mode at all is refused on either.
func TestModesOfAnAccount(t *testing.T) {
	t.Parallel()
	const trading, none = fiefs.ConnectionTrading, fiefs.ConnectionNone
	tests := []struct {
		mode    fiefs.Mode
		account fiefs.Connection
		want    error
	}{
		{fiefs.ModeDraftOnly, trading, nil},
		{fiefs.ModeDraftOnly, none, nil},
		{fiefs.ModeManual, trading, fiefs.ErrModeConnection},
		{fiefs.ModeManual, none, nil},
		{fiefs.ModeApproveEach, trading, nil},
		{fiefs.ModeApproveEach, none, fiefs.ErrModeConnection},
		{fiefs.ModeAutotrade, trading, nil},
		{fiefs.ModeAutotrade, none, fiefs.ErrModeConnection},
		{"", trading, fiefs.ErrInvalidFief},
		{"", none, fiefs.ErrInvalidFief},
		{fiefs.ModeDraftOnly, "", fiefs.ErrUnknownConnection},
		{fiefs.ModeApproveEach, "", fiefs.ErrUnknownConnection},
	}
	for _, tt := range tests {
		t.Run(string(tt.mode)+" "+string(tt.account), func(t *testing.T) {
			t.Parallel()
			terms := fiefs.Terms{Approval: "passkey-0", Thesis: thesisText(), Mode: tt.mode, Account: "account-1", Connection: tt.account, DrawdownLimit: percent(20)}
			if _, err := fiefIn(t, fiefs.StateProposed).Approve(&terms); !errors.Is(err, tt.want) {
				t.Errorf("Approve: err = %v; want %v", err, tt.want)
			}
			want := tt.want
			if tt.mode == fiefs.ModeDraftOnly {
				// Every account allows it, so the change doesn't ask which one it is.
				want = nil
			}
			if _, _, err := fiefIn(t, fiefs.StateActive).ChangeMode(tt.mode, tt.account, "passkey-1"); !errors.Is(err, want) {
				t.Errorf("ChangeMode: err = %v; want %v", err, want)
			}
		})
	}
}

// effects is what each lowering of the mode does to the agent's intents not
// yet routed, written out; every pair missing is a raise or no change.
func effects() map[[2]fiefs.Mode]fiefs.PendingEffect {
	return map[[2]fiefs.Mode]fiefs.PendingEffect{
		{fiefs.ModeAutotrade, fiefs.ModeApproveEach}: fiefs.PendingAwaits,
		{fiefs.ModeAutotrade, fiefs.ModeManual}:      fiefs.PendingAwaits,
		{fiefs.ModeAutotrade, fiefs.ModeDraftOnly}:   fiefs.PendingReleased,
		{fiefs.ModeApproveEach, fiefs.ModeManual}:    fiefs.PendingAwaits,
		{fiefs.ModeApproveEach, fiefs.ModeDraftOnly}: fiefs.PendingReleased,
		{fiefs.ModeManual, fiefs.ModeDraftOnly}:      fiefs.PendingReleased,
	}
}

// TestChangeMode checks every change of mode between the four, of an active
// and of a suspended fief, with and without the owner's passkey approval:
// raising the agent's autonomy (draft_only < manual < approve_each <
// autotrade) needs it, and is refused in suspended even with it; lowering it
// or keeping it needs none in either state; the change says what it does to
// intents not yet routed; and a refused change leaves the fief as it was
// (D-235, D-239, D-244).
func TestChangeMode(t *testing.T) {
	t.Parallel()
	for i, from := range fiefs.Modes() {
		for j, to := range fiefs.Modes() {
			for _, by := range []fiefs.Approval{"", "passkey-1"} {
				var inActive, inSuspended error
				if j > i {
					inSuspended = fiefs.ErrNotActive
				}
				if j > i && by == "" {
					inActive = fiefs.ErrApprovalNeeded
				}
				t.Run(fmt.Sprintf("%s to %s approved %t", from, to, by != ""), func(t *testing.T) {
					t.Parallel()
					active := activeWith(t, &fiefs.Terms{Mode: from})
					checkModeChange(t, active, to, by, inActive)
					checkModeChange(t, then(t)(active.Suspend(fiefs.SuspensionKill)), to, by, inSuspended)
				})
			}
		}
	}
}

// checkModeChange changes the mode of f to the mode to with the approval by,
// and checks that it fails with refused, or changes the mode alone and says
// what it does to intents not yet routed.
func checkModeChange(t *testing.T, f *fiefs.Fief, to fiefs.Mode, by fiefs.Approval, refused error) {
	t.Helper()
	from := f.Mode
	got, effect, err := f.ChangeMode(to, accountFor(to), by)
	if refused != nil {
		if !errors.Is(err, refused) || f.Mode != from {
			t.Fatalf("%s: err = %v, mode %s; want %v and %s", f.State, err, f.Mode, refused, from)
		}
		return
	}
	want, lowers := effects()[[2]fiefs.Mode{from, to}]
	if !lowers {
		want = fiefs.PendingUnchanged
	}
	if err != nil || got.Mode != to || got.State != f.State || got.Suspension != f.Suspension || effect != want {
		t.Fatalf("ChangeMode = %s, %s, %s, %s, %v; want %s in %s, %s", got.State, got.Suspension, got.Mode, effect, err, f.State, to, want)
	}
}

// TestChangeModeRefusesUnknownModes checks that a mode changes only to one of
// the four.
func TestChangeModeRefusesUnknownModes(t *testing.T) {
	t.Parallel()
	for _, state := range []fiefs.State{fiefs.StateActive, fiefs.StateSuspended} {
		for _, to := range []fiefs.Mode{"", "yolo"} {
			if _, _, err := fiefIn(t, state).ChangeMode(to, fiefs.ConnectionTrading, "passkey-1"); !errors.Is(err, fiefs.ErrInvalidFief) {
				t.Errorf("%s to %q: err = %v; want ErrInvalidFief", state, to, err)
			}
		}
	}
}

// TestReapprovalSetsTheMode checks that a suspended fief's reactivation needs
// the owner's passkey approval and may set any mode, higher or lower than the
// one it was suspended in, or keep it; without the approval, or for an unknown
// mode, it is refused.
func TestReapprovalSetsTheMode(t *testing.T) {
	t.Parallel()
	for _, from := range fiefs.Modes() {
		t.Run(string(from), func(t *testing.T) {
			t.Parallel()
			checkReapproval(t, from)
		})
	}
}

// checkReapproval reapproves a fief suspended in the mode from, keeping it and
// setting each mode, with and without the owner's approval.
func checkReapproval(t *testing.T, from fiefs.Mode) {
	t.Helper()
	suspended := then(t)(activeWith(t, &fiefs.Terms{Mode: from}).Suspend(fiefs.SuspensionKill))
	if got, err := suspended.Reapprove("passkey-2", accountFor(from), worth(t, "5000"), nil); err != nil || got.State != fiefs.StateActive || got.Mode != from {
		t.Errorf("reapproving in %s: %s, %s, %v; want the mode kept", from, got.State, got.Mode, err)
	}
	if _, err := suspended.Reapprove("", accountFor(from), worth(t, "5000"), nil); !errors.Is(err, fiefs.ErrApprovalNeeded) {
		t.Errorf("reapproving with no passkey approval: err = %v; want ErrApprovalNeeded", err)
	}
	for _, to := range fiefs.Modes() {
		if got, _, err := suspended.ReapproveWith(&fiefs.Reactivation{Approval: "passkey-2", Mode: to, Account: accountFor(to), Now: worth(t, "5000")}, nil); err != nil || got.State != fiefs.StateActive || got.Mode != to {
			t.Errorf("reapproving from %s to %s: %s, %s, %v", from, to, got.State, got.Mode, err)
		}
		if _, _, err := suspended.ReapproveWith(&fiefs.Reactivation{Mode: to, Account: accountFor(to), Now: worth(t, "5000")}, nil); !errors.Is(err, fiefs.ErrApprovalNeeded) {
			t.Errorf("reapproving to %s with no passkey approval: err = %v; want ErrApprovalNeeded", to, err)
		}
	}
}

// TestReapprovalRefusesUnknownModes checks that a reactivation sets only one of
// the four modes.
func TestReapprovalRefusesUnknownModes(t *testing.T) {
	t.Parallel()
	if _, _, err := fiefIn(t, fiefs.StateSuspended).ReapproveWith(&fiefs.Reactivation{Approval: "passkey-2", Mode: "yolo", Account: fiefs.ConnectionTrading, Now: worth(t, "5000")}, nil); !errors.Is(err, fiefs.ErrInvalidFief) {
		t.Errorf("err = %v; want ErrInvalidFief", err)
	}
}

// TestSuggestedDrawdownLimit checks that the approval form's 20% is a limit a
// fief can be approved with, and only a suggestion: terms without a limit are
// refused, not defaulted to it (TestApproveRefuses).
func TestSuggestedDrawdownLimit(t *testing.T) {
	t.Parallel()
	limit := fiefs.SuggestedDrawdownLimit()
	if f := activeWith(t, &fiefs.Terms{DrawdownLimit: limit}); !limit.Equal(percent(20)) || !f.DrawdownLimit.Equal(limit) {
		t.Errorf("SuggestedDrawdownLimit = %s, set as %s; want 20", limit, f.DrawdownLimit)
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

	if _, _, err := f.ChangeLease(lease(t, "5500.01"), "passkey-1", worth(t, "5000")); !errors.Is(err, fiefs.ErrAboveCeiling) {
		t.Errorf("a lease above the ceiling: err = %v; want ErrAboveCeiling", err)
	}
	if got, _, err := f.ChangeLease(lease(t, "5200"), "passkey-1", worth(t, "5000")); err != nil || !got.Budget.Lease().Amount().Equal(pln(t, "5200")) {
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
// PLN does nothing. A limit of 100% suspends only a fief that has lost
// everything. Nothing is sold: the budget is as it was. A fief already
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
		{"at 100%, with nothing left", activeWith(t, &fiefs.Terms{DrawdownLimit: percent(100)}), "0", true, true, fiefs.StateSuspended, fiefs.SuspensionDrawdownLimit},
		{"at 100%, with a grosz left", activeWith(t, &fiefs.Terms{DrawdownLimit: percent(100)}), "0.01", false, false, fiefs.StateActive, ""},
		{"at 99.99%", activeWith(t, &fiefs.Terms{DrawdownLimit: kernel.NewDecimal(9999, -2)}), "0.1", true, true, fiefs.StateSuspended, fiefs.SuspensionDrawdownLimit},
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
