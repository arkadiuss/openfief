package fiefs_test

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// valued returns a valuation in PLN.
func valued(t *testing.T, peak, value string) fiefs.Valuation {
	t.Helper()
	return fiefs.Valuation{Peak: pln(t, peak), Value: pln(t, value)}
}

// moved returns v once amount PLN moved in, or out when negative.
func moved(t *testing.T, v *fiefs.Valuation, amount string) fiefs.Valuation {
	t.Helper()
	next, err := v.Flow(pln(t, amount))
	if err != nil {
		t.Fatalf("Flow(%s): %v", amount, err)
	}
	return next
}

// revalued returns v once prices moved the value to value PLN.
func revalued(t *testing.T, v *fiefs.Valuation, value string) fiefs.Valuation {
	t.Helper()
	next, err := v.At(pln(t, value))
	if err != nil {
		t.Fatalf("At(%s): %v", value, err)
	}
	return next
}

// fallOf returns v's fall in percent.
func fallOf(t *testing.T, v *fiefs.Valuation) kernel.Decimal {
	t.Helper()
	fall, err := v.FallPercent()
	if err != nil {
		t.Fatal(err)
	}
	return fall
}

// TestFlowScalesThePeak checks that money in or out scales the peak by the
// value's own factor, so the fall in percent stays (P-78), with the peak rounded
// up at 12 places where the division isn't exact.
func TestFlowScalesThePeak(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, peak, value, flow, wantPeak, wantValue, wantFall string
	}{
		{"a sweep at the peak", "7000", "7000", "-2000", "5000", "5000", "0"},
		{"a sweep below the peak", "10000", "8000", "-3000", "6250", "5000", "20"},
		{"a top-up below the peak", "5000", "4000", "1000", "6250", "5000", "20"},
		{"a top-up at the peak", "5000", "5000", "45000", "50000", "50000", "0"},
		{"a value above the peak is the peak first", "5000", "6000", "-1000", "5000", "5000", "0"},
		{"nothing moved", "5000", "4000", "0", "5000", "4000", "20"},
		{"an inexact peak rounds up", "10", "3", "1", "13.333333333334", "4", "70.00000001"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			v := valued(t, tt.peak, tt.value)
			got := moved(t, &v, tt.flow)
			equalMoney(t, "peak", got.Peak, pln(t, tt.wantPeak))
			equalMoney(t, "value", got.Value, pln(t, tt.wantValue))
			if fall := fallOf(t, &got); !fall.Equal(decimalOf(t, tt.wantFall)) {
				t.Errorf("fall = %s; want %s", fall, tt.wantFall)
			}
		})
	}
}

// TestFlowsKeepWhatTheLimitAllows checks where a 20% drawdown limit suspends
// a fief whose money moved (P-78): a fief that gained and swept 10,000 over time is
// suspended after losing 1,000 of its 5,000, not 3,000, and one topped up from
// 5,000 to 50,000 after losing 10,000, not 1,000.
func TestFlowsKeepWhatTheLimitAllows(t *testing.T) {
	t.Parallel()
	swept := valued(t, "5000", "5000")
	for range 5 {
		swept = revalued(t, &swept, "7000")
		swept = moved(t, &swept, "-2000")
	}
	start := valued(t, "5000", "5000")
	topped := moved(t, &start, "45000")
	tests := []struct {
		name          string
		v             fiefs.Valuation
		above, limits string
	}{
		{"10,000 swept out", swept, "4000.01", "4000"},
		{"45,000 topped up", topped, "40000.01", "40000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := activeWith(t, &fiefs.Terms{DrawdownLimit: percent(20)})
			for value, want := range map[string]fiefs.State{tt.above: fiefs.StateActive, tt.limits: fiefs.StateSuspended} {
				now := revalued(t, &tt.v, value)
				got, _, err := f.CheckDrawdown(now.Peak, now.Value)
				if err != nil || got.State != want {
					t.Errorf("at %s: %s, %v; want %s", value, got.State, err, want)
				}
			}
		})
	}
}

// TestRepeatedFlowsDontDrift checks that 10,000 flows in and out whose
// divisions aren't exact leave the peak where it was or above, never below, by
// less than a millionth of the currency's unit.
func TestRepeatedFlowsDontDrift(t *testing.T) {
	t.Parallel()
	start := valued(t, "7000", "6100")
	v := start
	for range 5000 {
		v = moved(t, &v, "333.33")
		v = moved(t, &v, "-333.33")
	}
	equalMoney(t, "value", v.Value, start.Value)
	drift := v.Peak.Amount().Sub(start.Peak.Amount())
	if drift.Sign() < 0 || drift.Cmp(kernel.NewDecimal(1, -6)) >= 0 {
		t.Errorf("the peak drifted by %s; want from 0 to under 0.000001", drift)
	}
}

// TestFlowRefuses checks the flows a valuation refuses: money into a fief worth
// nothing, all of its value or more out, another currency and a valuation that
// can't be.
func TestFlowRefuses(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		v    fiefs.Valuation
		flow kernel.Money
		want error
	}{
		{"money into a fief worth nothing", valued(t, "5000", "0"), pln(t, "1000"), fiefs.ErrNoValue},
		{"money out of a fief worth nothing", valued(t, "5000", "0"), pln(t, "-1"), fiefs.ErrInvalidAmount},
		{"the whole value out", valued(t, "5000", "4000"), pln(t, "-4000"), fiefs.ErrInvalidAmount},
		{"more than the value out", valued(t, "5000", "4000"), pln(t, "-4000.01"), fiefs.ErrInvalidAmount},
		{"no peak", valued(t, "0", "4000"), pln(t, "1"), fiefs.ErrInvalidAmount},
		{"a negative value", valued(t, "5000", "-1"), pln(t, "1"), fiefs.ErrInvalidAmount},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := tt.v.Flow(tt.flow); !errors.Is(err, tt.want) {
				t.Errorf("err = %v; want %v", err, tt.want)
			}
		})
	}
	v, mismatch := valued(t, "5000", "4000"), (*kernel.CurrencyMismatchError)(nil)
	usd := kernel.NewMoney(kernel.NewDecimal(1, 0), currency(t, "USD"))
	if _, err := v.Flow(usd); !errors.As(err, &mismatch) {
		t.Errorf("a flow in USD: err = %v; want a currency mismatch", err)
	}
	if _, err := v.At(usd); !errors.As(err, &mismatch) {
		t.Errorf("a value in USD: err = %v; want a currency mismatch", err)
	}
}

// TestFallPercent checks the fall shown to the owner: in percent of the peak,
// rounded up at 8 places, and none at or above the peak.
func TestFallPercent(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]string{"900": "0", "950": "0", "720": "20", "600": "33.33333334", "0": "100"} {
		v := valued(t, "900", value)
		if fall := fallOf(t, &v); !fall.Equal(decimalOf(t, want)) {
			t.Errorf("at %s: %s; want %s", value, fall, want)
		}
	}
	none := valued(t, "0", "0")
	if _, err := none.FallPercent(); !errors.Is(err, fiefs.ErrInvalidAmount) {
		t.Errorf("no peak: err = %v; want ErrInvalidAmount", err)
	}
}

// TestLeaseChangeMovesThePeak checks that a lease change scales the peak by
// what it adds or takes out, and is refused without a valuation, and when it
// adds money to a fief worth nothing (P-78).
func TestLeaseChangeMovesThePeak(t *testing.T) {
	t.Parallel()
	f := activeWith(t, &fiefs.Terms{DrawdownLimit: percent(50)})
	now := valued(t, "5000", "4000")
	for to, want := range map[string]fiefs.Valuation{"6000": valued(t, "6250", "5000"), "3000": valued(t, "2500", "2000"), "5000": now} {
		_, got, err := f.ChangeLease(lease(t, to), "passkey-1", &now)
		if err != nil {
			t.Fatal(err)
		}
		equalMoney(t, "peak at "+to, got.Peak, want.Peak)
		equalMoney(t, "value at "+to, got.Value, want.Value)
	}
	if _, _, err := f.ChangeLease(lease(t, "6000"), "passkey-1", nil); !errors.Is(err, fiefs.ErrInvalidAmount) {
		t.Errorf("with no valuation: err = %v; want ErrInvalidAmount", err)
	}
	nothing := valued(t, "5000", "0")
	if _, _, err := f.ChangeLease(lease(t, "6000"), "passkey-1", &nothing); !errors.Is(err, fiefs.ErrNoValue) {
		t.Errorf("a larger lease for a fief worth nothing: err = %v; want ErrNoValue", err)
	}
}

// withShortfall returns an active fief with a 20% drawdown limit and a
// shortfall of 1,000 PLN from a sale at a loss.
func withShortfall(t *testing.T) *fiefs.Fief {
	t.Helper()
	f, _ := compoundSale(t, activeWith(t, &fiefs.Terms{DrawdownLimit: percent(20)}), "s-1", "0")
	equalMoney(t, "shortfall", f.Budget.Usage().Shortfall, pln(t, "1000"))
	return f
}

// TestTopUpDoesntLiftASuspension checks that a fief suspended at its drawdown
// limit stays suspended after a top-up with the same fall, so its old limit is
// still refused (P-78, D-267), and that a fief worth nothing takes no top-up.
func TestTopUpDoesntLiftASuspension(t *testing.T) {
	t.Parallel()
	now := valued(t, "5000", "4000")
	f, _, err := withShortfall(t).CheckDrawdown(now.Peak, now.Value)
	if err != nil || f.State != fiefs.StateSuspended {
		t.Fatalf("CheckDrawdown = %s, %v", f.State, err)
	}
	topped, did, err := f.TopUp(pln(t, "1500"), &now)
	if err != nil || topped.State != fiefs.StateSuspended || topped.Suspension != fiefs.SuspensionDrawdownLimit {
		t.Fatalf("TopUp = %s, %s, %v; want still suspended", topped.State, topped.Suspension, err)
	}
	equalMoney(t, "rest", did.Rest, pln(t, "500"))
	equalMoney(t, "value", did.Now.Value, pln(t, "5000"))
	equalMoney(t, "peak", did.Now.Peak, pln(t, "6250"))
	if fall := fallOf(t, &did.Now); !fall.Equal(percent(20)) {
		t.Errorf("fall = %s; want 20", fall)
	}
	if _, err := topped.Reapprove("passkey-2", fiefs.ConnectionTrading, &did.Now, nil); !errors.Is(err, fiefs.ErrLimitNotWider) {
		t.Errorf("reapproved at the old limit: err = %v; want ErrLimitNotWider", err)
	}
	nothing := valued(t, "5000", "0")
	if _, _, err := f.TopUp(pln(t, "1000"), &nothing); !errors.Is(err, fiefs.ErrNoValue) {
		t.Errorf("a top-up of a fief worth nothing: err = %v; want ErrNoValue", err)
	}
	if _, _, err := f.TopUp(pln(t, "1000"), nil); !errors.Is(err, fiefs.ErrInvalidAmount) {
		t.Errorf("a top-up with no valuation: err = %v; want ErrInvalidAmount", err)
	}
}

// TestReactivationNeedsAWiderLimit checks the drawdown limit a suspended fief
// is active again with (D-267): wider than its fall now, whatever suspended it,
// and after a drawdown suspension wider than the limit it had, even once the
// value recovered. The peak stays, so a further fall suspends it again.
func TestReactivationNeedsAWiderLimit(t *testing.T) {
	t.Parallel()
	const kill, drawdown = fiefs.SuspensionKill, fiefs.SuspensionDrawdownLimit
	tests := []struct {
		name    string
		cause   fiefs.Suspension
		value   string
		limit   int64
		topUp   string
		refused bool
	}{
		{"the old limit", drawdown, "800", 20, "", true},
		{"a narrower limit", drawdown, "800", 10, "", true},
		{"a wider limit", drawdown, "800", 21, "", false},
		{"a wider limit the fall reached", drawdown, "700", 30, "", true},
		{"a wider limit past the fall", drawdown, "700", 31, "", false},
		{"the old limit once recovered", drawdown, "1000", 20, "", true},
		{"a wider limit once recovered", drawdown, "1000", 21, "", false},
		{"switched off", drawdown, "700", 100, "", false},
		{"switched off, worth nothing", drawdown, "0", 100, "", true},
		{"the old limit with a top-up", drawdown, "800", 20, "1000", true},
		{"a kill, the old limit", kill, "900", 20, "", false},
		{"a kill, past the old limit", kill, "800", 20, "", true},
		{"a kill, a narrower limit past the fall", kill, "900", 11, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			now, settings := valued(t, "1000", tt.value), sweeping(tt.limit)
			r := fiefs.Reactivation{Approval: "passkey-2", Account: fiefs.ConnectionTrading, Settings: &settings, Now: &now}
			if tt.topUp != "" {
				r.TopUp = pln(t, tt.topUp)
			}
			f := then(t)(withShortfall(t).Suspend(tt.cause))
			got, did, err := f.ReapproveWith(&r, nil)
			if tt.refused {
				if !errors.Is(err, fiefs.ErrLimitNotWider) {
					t.Fatalf("err = %v; want ErrLimitNotWider", err)
				}
				return
			}
			if err != nil || got.State != fiefs.StateActive || !got.DrawdownLimit.Equal(percent(tt.limit)) {
				t.Fatalf("ReapproveWith = %s, limit %s, %v", got.State, got.DrawdownLimit, err)
			}
			equalMoney(t, "peak", did.Now.Peak, now.Peak)
		})
	}
}

// TestReactivationComparesWithTheSuspendingLimit checks that the limit a
// reactivation must exceed is the one that suspended the fief, whatever it was
// tightened to since (P-75): suspended at 20% and tightened to 10%, 15% and 20%
// are refused and 21% isn't. A limit narrowed past the fall is itself the
// suspending one (D-265), and the fief forgets it once active again.
func TestReactivationComparesWithTheSuspendingLimit(t *testing.T) {
	t.Parallel()
	peak, fallen := valued(t, "1000", "1000"), valued(t, "1000", "800")
	active := activeWith(t, &fiefs.Terms{DrawdownLimit: percent(20)})
	atLimit, _, err := active.CheckDrawdown(fallen.Peak, fallen.Value)
	if err != nil {
		t.Fatal(err)
	}
	narrow := sweeping(10)
	tightened, _, err := atLimit.ChangeSettings(&narrow, "", &fallen)
	if err != nil {
		t.Fatal(err)
	}
	narrowed, _, err := active.ChangeSettings(&narrow, "", &fallen)
	if err != nil {
		t.Fatal(err)
	}
	killed := then(t)(active.Suspend(fiefs.SuspensionKill))
	tests := []struct {
		name       string
		fief       *fiefs.Fief
		suspending int64
		limit      int64
		want       error
	}{
		{"tightened since, between the two", &tightened, 20, 15, fiefs.ErrLimitNotWider},
		{"tightened since, the suspending limit", &tightened, 20, 20, fiefs.ErrLimitNotWider},
		{"tightened since, wider than it", &tightened, 20, 21, nil},
		{"suspended by the narrowing", &narrowed, 10, 10, fiefs.ErrLimitNotWider},
		{"suspended by the narrowing, wider than it", &narrowed, 10, 11, nil},
		{"killed", killed, 0, 5, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if !tt.fief.SuspendingLimit.Equal(percent(tt.suspending)) {
				t.Errorf("SuspendingLimit = %s; want %d", tt.fief.SuspendingLimit, tt.suspending)
			}
			to := sweeping(tt.limit)
			got, _, err := tt.fief.ReapproveWith(&fiefs.Reactivation{Approval: "passkey-2", Account: fiefs.ConnectionTrading, Settings: &to, Now: &peak}, nil)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v; want %v", err, tt.want)
			}
			if !got.SuspendingLimit.IsZero() {
				t.Errorf("SuspendingLimit = %s once active; want none", got.SuspendingLimit)
			}
		})
	}
}

// TestReactivationCarriesModeAndSettings checks that one approval sets a
// suspended fief's mode and settings, looser ones too (P-75), and that it is
// refused without the approval, a valuation, settings a new fief could have or
// a mode the account allows, a kept one too.
func TestReactivationCarriesModeAndSettings(t *testing.T) {
	t.Parallel()
	active := activeWith(t, &fiefs.Terms{Mode: fiefs.ModeManual, DrawdownLimit: percent(20)})
	f := then(t)(active.Suspend(fiefs.SuspensionKill))
	to, low := compounding(t, "6000", 30), compounding(t, "4999", 30)
	full := fiefs.Reactivation{Approval: "passkey-2", Account: fiefs.ConnectionTrading, Mode: fiefs.ModeAutotrade, Settings: &to, Now: worth(t, "5000")}
	got, _, err := f.ReapproveWith(&full, nil)
	if err != nil || got.State != fiefs.StateActive || got.Mode != fiefs.ModeAutotrade {
		t.Fatalf("ReapproveWith = %s, %s, %v", got.State, got.Mode, err)
	}
	equalSettings(t, got.Settings(), to)
	equalSettings(t, f.Settings(), sweeping(20))
	tests := []struct {
		name   string
		change func(r *fiefs.Reactivation)
		want   error
	}{
		{"no approval", func(r *fiefs.Reactivation) { r.Approval = "" }, fiefs.ErrApprovalNeeded},
		{"no valuation", func(r *fiefs.Reactivation) { r.Now = nil }, fiefs.ErrInvalidAmount},
		{"a ceiling below the lease", func(r *fiefs.Reactivation) { r.Settings = &low }, fiefs.ErrInvalidFief},
		{"a mode the account doesn't allow", func(r *fiefs.Reactivation) { r.Account = fiefs.ConnectionNone }, fiefs.ErrModeConnection},
		{"a kept mode the account no longer allows", func(r *fiefs.Reactivation) { r.Mode = "" }, fiefs.ErrModeConnection},
		{"an unknown connection", func(r *fiefs.Reactivation) { r.Account = "" }, fiefs.ErrUnknownConnection},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := full
			tt.change(&r)
			if _, _, err := f.ReapproveWith(&r, nil); !errors.Is(err, tt.want) {
				t.Errorf("err = %v; want %v", err, tt.want)
			}
		})
	}
}
