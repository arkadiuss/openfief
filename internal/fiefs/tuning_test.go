package fiefs_test

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// sweeping is a sweep fief's settings with a drawdown limit of limit percent.
func sweeping(limit int64) fiefs.Settings {
	return fiefs.Settings{Gains: fiefs.GainsSweep, DrawdownLimit: percent(limit)}
}

// compounding is a compound fief's settings with a ceiling in PLN and a
// drawdown limit of limit percent.
func compounding(t *testing.T, ceiling string, limit int64) fiefs.Settings {
	t.Helper()
	return fiefs.Settings{Gains: fiefs.GainsCompound, Ceiling: pln(t, ceiling), DrawdownLimit: percent(limit)}
}

// equalSettings checks that got is want.
func equalSettings(t *testing.T, got, want fiefs.Settings) {
	t.Helper()
	if got.Gains != want.Gains || !got.Ceiling.Equal(want.Ceiling) || !got.DrawdownLimit.Equal(want.DrawdownLimit) {
		t.Errorf("Settings = %+v; want %+v", got, want)
	}
}

// TestChangeSettings checks every direction of a change of an active fief's
// settings (D-265): one that loosens any of them needs the owner's passkey
// approval, whatever it tightens besides, and one that only tightens, or
// changes nothing, doesn't.
func TestChangeSettings(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		from, to fiefs.Settings
		loosens  bool
	}{
		{"nothing changes", sweeping(20), sweeping(20), false},
		{"a wider drawdown limit", sweeping(20), sweeping(21), true},
		{"a drawdown limit of 100%", sweeping(20), sweeping(100), true},
		{"a narrower drawdown limit", sweeping(20), sweeping(19), false},
		{"sweep to compound", sweeping(20), compounding(t, "5000", 20), true},
		{"compound to sweep", compounding(t, "6000", 20), sweeping(20), false},
		{"a higher ceiling", compounding(t, "6000", 20), compounding(t, "6000.01", 20), true},
		{"a lower ceiling", compounding(t, "6000", 20), compounding(t, "5999.99", 20), false},
		{"a ceiling lowered to the lease", compounding(t, "6000", 20), compounding(t, "5000", 20), false},
		{"a higher ceiling, a narrower limit", compounding(t, "6000", 20), compounding(t, "7000", 10), true},
		{"a lower ceiling, a wider limit", compounding(t, "6000", 20), compounding(t, "5500", 30), true},
		{"compound to sweep, a wider limit", compounding(t, "6000", 20), sweeping(30), true},
		{"sweep to compound, a narrower limit", sweeping(20), compounding(t, "6000", 10), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			checkSettingsChange(t, tt.from, tt.to, tt.loosens)
		})
	}
}

// checkSettingsChange changes an active fief's settings, first from, to the
// settings to, with and without the owner's approval, needed if it loosens.
func checkSettingsChange(t *testing.T, from, to fiefs.Settings, loosens bool) {
	t.Helper()
	if got := from.Loosens(&to); got != loosens {
		t.Fatalf("Loosens = %t; want %t", got, loosens)
	}
	f := activeWith(t, &fiefs.Terms{Gains: from.Gains, Ceiling: from.Ceiling, DrawdownLimit: from.DrawdownLimit})
	now := &fiefs.Valuation{Peak: pln(t, "1000"), Value: pln(t, "1000")}
	_, _, err := f.ChangeSettings(&to, "", now)
	if errors.Is(err, fiefs.ErrApprovalNeeded) != loosens {
		t.Errorf("with no approval: err = %v; want one needed: %t", err, loosens)
	}
	got, check, err := f.ChangeSettings(&to, "passkey-1", now)
	if err != nil || got.State != fiefs.StateActive || check != (fiefs.DrawdownCheck{}) {
		t.Fatalf("ChangeSettings = %s, %+v, %v", got.State, check, err)
	}
	equalSettings(t, got.Settings(), to)
	equalMoney(t, "the lease, which no setting changes", got.Budget.Lease().Amount(), f.Budget.Lease().Amount())
}

// TestNarrowedDrawdownLimitSuspendsAtOnce checks that a drawdown limit narrowed
// past where the fief already is, at the limit included, suspends it in the
// same step and asks for the item offering a sell-all (D-265, D-246), and that
// narrowing needs the peak and the value while widening doesn't.
func TestNarrowedDrawdownLimitSuspendsAtOnce(t *testing.T) {
	t.Parallel()
	f := activeWith(t, &fiefs.Terms{DrawdownLimit: percent(20)})
	to := sweeping(10)
	for value, suspends := range map[string]bool{"900.01": false, "900": true, "850": true} {
		got, check, err := f.ChangeSettings(&to, "", &fiefs.Valuation{Peak: pln(t, "1000"), Value: pln(t, value)})
		if err != nil {
			t.Fatal(err)
		}
		if (got.State == fiefs.StateSuspended) != suspends || check.RaiseSellAll != suspends || !got.DrawdownLimit.Equal(percent(10)) {
			t.Errorf("at %s: %s, %+v, limit %s; want suspended: %t", value, got.State, check, got.DrawdownLimit, suspends)
		}
		if suspends && got.Suspension != fiefs.SuspensionDrawdownLimit {
			t.Errorf("at %s: cause %s", value, got.Suspension)
		}
	}
	if _, _, err := f.ChangeSettings(&to, "", nil); !errors.Is(err, fiefs.ErrInvalidAmount) {
		t.Errorf("narrowing with no valuation: err = %v; want ErrInvalidAmount", err)
	}
	wider := sweeping(30)
	if _, _, err := f.ChangeSettings(&wider, "passkey-1", nil); err != nil {
		t.Errorf("widening with no valuation: %v", err)
	}
}

// TestTighteningASuspendedFief checks that a suspended fief's settings are
// tightened without an approval, keeping the state and the cause, even past its
// fall (D-270).
func TestTighteningASuspendedFief(t *testing.T) {
	t.Parallel()
	active := activeWith(t, &fiefs.Terms{Gains: fiefs.GainsCompound, Ceiling: pln(t, "6000"), DrawdownLimit: percent(20)})
	f := then(t)(active.Suspend(fiefs.SuspensionKill))
	now := &fiefs.Valuation{Peak: pln(t, "1000"), Value: pln(t, "850")}
	for name, to := range map[string]fiefs.Settings{"sweep": sweeping(20), "a lower ceiling": compounding(t, "5500", 20), "a narrower limit past the fall": compounding(t, "6000", 10)} {
		got, check, err := f.ChangeSettings(&to, "", now)
		if err != nil || got.State != fiefs.StateSuspended || got.Suspension != fiefs.SuspensionKill || check.RaiseSellAll || got.SuspendedAtLimit() {
			t.Errorf("%s: %s, %s, %+v, %v; want still suspended by the kill", name, got.State, got.Suspension, check, err)
		}
		equalSettings(t, got.Settings(), to)
	}
}

// TestLooseningASuspendedFief checks that a suspended fief's settings are never
// loosened outside its reactivation, approved or not, whatever else the change
// tightens (D-270).
func TestLooseningASuspendedFief(t *testing.T) {
	t.Parallel()
	active := activeWith(t, &fiefs.Terms{Gains: fiefs.GainsCompound, Ceiling: pln(t, "6000"), DrawdownLimit: percent(20)})
	f := then(t)(active.Suspend(fiefs.SuspensionKill))
	for name, to := range map[string]fiefs.Settings{"a higher ceiling": compounding(t, "6001", 20), "a wider limit and sweep": sweeping(21)} {
		for _, by := range []fiefs.Approval{"", "passkey-1"} {
			if _, _, err := f.ChangeSettings(&to, by, worth(t, "1000")); !errors.Is(err, fiefs.ErrNotActive) {
				t.Errorf("%s, approval %q: err = %v; want ErrNotActive", name, by, err)
			}
		}
	}
}

// TestChangeSettingsRefuses checks what a change of settings refuses, approved
// or not: settings a new fief couldn't have, a ceiling below the lease as it is
// now, gains it compounded included, loosening a suspended fief's (D-270), and a
// revoked fief.
func TestChangeSettingsRefuses(t *testing.T) {
	t.Parallel()
	f := activeWith(t, &fiefs.Terms{Gains: fiefs.GainsCompound, Ceiling: pln(t, "6000"), DrawdownLimit: percent(20)})
	grown, _ := compoundSale(t, f, "s-1", "1300")
	equalMoney(t, "the lease compounding raised", grown.Budget.Lease().Amount(), pln(t, "5300"))
	usd, err := kernel.ParseMoney("6000", currency(t, "USD"))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		fief *fiefs.Fief
		to   fiefs.Settings
		want error
	}{
		{"a ceiling below the raised lease", grown, compounding(t, "5299.99", 20), fiefs.ErrInvalidFief},
		{"a ceiling while sweeping", f, fiefs.Settings{Gains: fiefs.GainsSweep, Ceiling: pln(t, "6000"), DrawdownLimit: percent(20)}, fiefs.ErrInvalidFief},
		{"no gains setting", f, fiefs.Settings{DrawdownLimit: percent(20)}, fiefs.ErrInvalidFief},
		{"no drawdown limit", f, compounding(t, "6000", 0), fiefs.ErrInvalidFief},
		{"a drawdown limit above 100", f, compounding(t, "6000", 101), fiefs.ErrInvalidFief},
		{"loosening a suspended fief's", then(t)(f.Suspend(fiefs.SuspensionKill)), compounding(t, "6000", 21), fiefs.ErrNotActive},
		{"a revoked fief", then(t)(f.Revoke(owner(t))), compounding(t, "6000", 20), fiefs.ErrTransition},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, _, err := tt.fief.ChangeSettings(&tt.to, "passkey-1", nil); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v; want %v", err, tt.want)
			}
		})
	}
	to := fiefs.Settings{Gains: fiefs.GainsCompound, Ceiling: usd, DrawdownLimit: percent(20)}
	if _, _, err := f.ChangeSettings(&to, "passkey-1", nil); !isMismatch(err) {
		t.Errorf("a ceiling in USD: err = %v; want a currency mismatch", err)
	}
}
