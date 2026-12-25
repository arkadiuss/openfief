package fiefs

import (
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// Filled is one fill as its fee is judged: its units, the price of each and the fee the broker
// charged for it.
type Filled struct {
	Units kernel.Quantity
	Price kernel.Money
	Fee   kernel.Money
}

// OrderFees is what judging a fill's fee takes of the fill's order: its whole quantity, its
// limit price, and the fills booked before with their fees. A broker may charge the fee of the
// whole order with the first fill, or a fee for each. The zero value is an order nothing is
// known of, whose fill is judged alone.
type OrderFees struct {
	Units   kernel.Quantity
	Limit   kernel.Money
	Earlier []Filled
}

// pastSchedule returns the part of f's fee that no reading of the fee schedule explains: what
// the fees of its order o come to beyond what the schedule lets them (allowed), this fill
// included, less what they came to beyond it before, so that one charge is told of once.
func (b *Budget) pastSchedule(f *Filled, o *OrderFees, sale bool, fees FeeSchedule) (kernel.Money, error) {
	before, err := b.excess(o.Earlier, o, sale, fees)
	if err != nil {
		return kernel.Money{}, err
	}
	now, err := b.excess(append(slices.Clip(o.Earlier), *f), o, sale, fees)
	if err != nil {
		return kernel.Money{}, err
	}
	return difference(now, before), nil
}

// excess returns what the fees of fills, of the order o, are beyond the larger of the
// schedule's fee for the whole order and the sum of its fees for each of them. The whole order
// is priced at its limit, and a sale at its best fill's price when that is higher, so that a
// better price is no breach.
func (b *Budget) excess(fills []Filled, o *OrderFees, sale bool, fees FeeSchedule) (kernel.Money, error) {
	charged, each, price := b.zero(), b.zero(), o.Limit
	for i := range fills {
		f := &fills[i]
		fee, err := b.scheduled(fees, f.Units, f.Price)
		if err != nil {
			return kernel.Money{}, err
		}
		charged, each = sum(charged, f.Fee), sum(each, fee)
		if sale {
			price = larger(price, f.Price)
		}
	}
	if len(fills) == 0 || o.Units.Sign() <= 0 || price.Sign() <= 0 {
		return difference(charged, each), nil
	}
	whole, err := b.scheduled(fees, o.Units, price)
	if err != nil {
		return kernel.Money{}, err
	}
	return difference(charged, larger(whole, each)), nil
}

// roundedUp returns a fee, which isn't negative, as a broker can charge it: rounded up to its currency's smallest unit.
func roundedUp(fee kernel.Money) (kernel.Money, error) {
	places := fee.Currency().Places()
	out, err := fee.Round(places, kernel.RoundDown)
	if err != nil {
		return kernel.Money{}, fmt.Errorf("rounding a fee: %w", err)
	}
	if out.Equal(fee) {
		return fee, nil
	}
	return sum(out, kernel.NewMoney(kernel.NewDecimal(1, -places), fee.Currency())), nil
}
