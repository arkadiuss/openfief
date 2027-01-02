package fiefs_test

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// TestBacksLeases checks that an offensive sleeve alone backs a lease (GR-6).
func TestBacksLeases(t *testing.T) {
	t.Parallel()
	for role, want := range map[fiefs.SleeveRole]bool{fiefs.SleeveOffensive: true, "defensive": false, "": false, "Offensive": false} {
		if got := role.BacksLeases(); got != want {
			t.Errorf("a sleeve of role %q backs leases: %t, want %t", role, got, want)
		}
	}
}

// TestSleeveCash checks that a sleeve's cash is its accounts' cash with what their fiefs
// spent on holdings (D-238).
func TestSleeveCash(t *testing.T) {
	t.Parallel()
	pln, err := kernel.ParseCurrency("PLN")
	if err != nil {
		t.Fatal(err)
	}
	money := func(n int64) kernel.Money { return kernel.NewMoney(kernel.NewDecimal(n, 0), pln) }
	tests := []struct {
		name     string
		accounts []kernel.Money
		spent    int64
		want     int64
	}{
		{"no account", nil, 0, 0},
		{"one account, nothing spent", []kernel.Money{money(100)}, 0, 100},
		{"what was spent counts as cash", []kernel.Money{money(100)}, 40, 140},
		{"several accounts", []kernel.Money{money(100), money(25)}, 5, 130},
		{"an account below zero takes from the others", []kernel.Money{money(100), money(-30)}, 0, 70},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := fiefs.SleeveCash(pln, tt.accounts, money(tt.spent)); !got.Equal(money(tt.want)) {
				t.Errorf("SleeveCash = %v, want %v", got, money(tt.want))
			}
		})
	}
}
