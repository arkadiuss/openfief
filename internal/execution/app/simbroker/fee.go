package simbroker

import (
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

var _ fiefs.FeeSchedule = FlatFee{}

// FlatFee is the simulated broker's fee table: the same amount for every order, whatever
// it trades. An order fills whole, so that is its one execution's fee too.
type FlatFee struct {
	Amount kernel.Money
}

// Fee returns the amount, for a price in its currency.
func (f FlatFee) Fee(_ kernel.Quantity, price kernel.Money) (kernel.Money, error) {
	if !price.Currency().Equal(f.Amount.Currency()) {
		return kernel.Money{}, &kernel.CurrencyMismatchError{Left: f.Amount.Currency(), Right: price.Currency()}
	}
	return f.Amount, nil
}
