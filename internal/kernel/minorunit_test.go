package kernel_test

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/kernel"
)

func TestMinorUnit(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct{ amount, currency, down, up string }{
		"grosze and less":      {"300.996", "PLN", "300.99", "301"},
		"the least over":       {"300.990000000001", "PLN", "300.99", "301"},
		"whole grosze":         {"300.99", "PLN", "300.99", "300.99"},
		"below zero":           {"-300.996", "EUR", "-300.99", "-301"},
		"nothing":              {"0", "PLN", "0", "0"},
		"no minor unit at all": {"1000.4", "JPY", "1000", "1001"},
		"three places":         {"1.2341", "KWD", "1.234", "1.235"},
		"the Iraqi dinar":      {"1.2341", "IQD", "1.234", "1.235"},
		"the Libyan dinar":     {"1.2341", "LYD", "1.234", "1.235"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, err := kernel.ParseCurrency(tt.currency)
			if err != nil {
				t.Fatal(err)
			}
			d, err := kernel.ParseDecimal(tt.amount)
			if err != nil {
				t.Fatal(err)
			}
			m := kernel.NewMoney(d, c)
			if down, up := m.MinorDown().Amount().String(), m.MinorUp().Amount().String(); down != tt.down || up != tt.up {
				t.Errorf("%s is %s and %s, want %s and %s", tt.amount, down, up, tt.down, tt.up)
			}
		})
	}
}

// TestMinorPlacesAgrees checks over every code there can be that an amount is paid with as many
// decimal places as its currency's smallest unit has.
func TestMinorPlacesAgrees(t *testing.T) {
	t.Parallel()
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	for _, a := range letters {
		for _, b := range letters {
			for _, d := range letters {
				c, err := kernel.ParseCurrency(string([]rune{a, b, d}))
				if err != nil {
					t.Fatal(err)
				}
				if c.MinorPlaces() != c.Places() {
					t.Errorf("%s: MinorPlaces() = %d, Places() = %d", c, c.MinorPlaces(), c.Places())
				}
			}
		}
	}
}
