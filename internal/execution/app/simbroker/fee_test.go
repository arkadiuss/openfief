package simbroker_test

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution/app/simbroker"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// TestFlatFee checks that the fee is the same for any order, and none in another currency.
func TestFlatFee(t *testing.T) {
	t.Parallel()
	money := func(units int64, code string) kernel.Money {
		c, err := kernel.ParseCurrency(code)
		if err != nil {
			t.Fatal(err)
		}
		return kernel.NewMoney(kernel.NewDecimal(units, 0), c)
	}
	fees := simbroker.FlatFee{Amount: money(5, "PLN")}
	for _, units := range []int64{1, 1000} {
		got, err := fees.Fee(kernel.NewQuantity(kernel.NewDecimal(units, 0)), money(100, "PLN"))
		if err != nil || !got.Equal(money(5, "PLN")) {
			t.Errorf("Fee of %d units = %v, %v; want 5 PLN", units, got, err)
		}
	}
	if _, err := fees.Fee(kernel.NewQuantity(kernel.NewDecimal(1, 0)), money(100, "EUR")); !errors.As(err, new(*kernel.CurrencyMismatchError)) {
		t.Errorf("Fee at a price in EUR: err = %v, want a currency mismatch", err)
	}
}
