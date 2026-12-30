package fiefs

import (
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// Filled is one fill as its fee is judged: its units, the price of each and the fee the broker
// charged for it. ID is needed only where the order is settled (Fief.SettleFees).
type Filled struct {
	ID    FillID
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

// SettleFees judges the fees of an order that is over once more, against the units that
// filled: Earlier has every fill of it, in their order, and Units doesn't matter. As they were
// booked, the fee of the whole order could explain each, also of one whose rest was cancelled
// since, and none was judged while the schedule couldn't be read. What the schedule doesn't
// explain is BreachPastFeeSchedule, raised as the last fill's. An order of which a fill raised
// it before raises nothing: the owner knows that its fees are wrong. Nor does one of a fief
// that is over. A schedule that can't be read now says nothing of a fee, and raises nothing: a
// short outage would suspend every fief with an order that ends in it. Where the schedule is a rule
// the owner set, the breach is BreachPastFeeRule, and the fief stays as it is.
func (f *Fief) SettleFees(o *OrderFees, sale bool, fees FeeSchedule) (Fief, error) {
	over := !slices.Contains([]State{StateActive, StateSuspended, StateRevoked}, f.State) || !f.HandedOverAt.IsZero()
	if over || len(o.Earlier) == 0 || f.toldOfFees(o.Earlier) {
		return *f, nil
	}
	settled := OrderFees{Limit: o.Limit}
	for i := range o.Earlier {
		settled.Units = settled.Units.Add(o.Earlier[i].Units)
	}
	if beyond, err := f.Budget.excess(o.Earlier, &settled, sale, fees); err == nil && beyond.Sign() > 0 {
		return f.withBudget(&f.Budget, []Breach{unexplained(fees)}, o.Earlier[len(o.Earlier)-1].ID)
	}
	return *f, nil
}

// toldOfFees says whether one of fills raised BreachPastFeeSchedule or BreachPastFeeRule.
func (f *Fief) toldOfFees(fills []Filled) bool {
	return slices.ContainsFunc(f.Breaches, func(r BreachRecord) bool {
		return (r.Kind == BreachPastFeeSchedule || r.Kind == BreachPastFeeRule) && slices.ContainsFunc(fills, func(e Filled) bool { return e.ID == r.Fill })
	})
}

// judgment is two parts of what an order's fees came to, its last fill's included. beyond is the
// part of that fill's fee that no reading of the fee schedule explains, and explained what the
// schedule does explain of all of them.
type judgment struct{ beyond, explained kernel.Money }

// judged judges the fees of f's order o, this fill included. Beyond the schedule is what they come
// to beyond what it lets them (excess), less what they came to beyond it before, so that one charge
// is told of once.
func (b *Budget) judged(f *Filled, o *OrderFees, sale bool, fees FeeSchedule) (judgment, error) {
	before, err := b.excess(o.Earlier, o, sale, fees)
	if err != nil {
		return judgment{}, err
	}
	fills := append(slices.Clip(o.Earlier), *f)
	now, err := b.excess(fills, o, sale, fees)
	if err != nil {
		return judgment{}, err
	}
	return judgment{beyond: difference(now, before), explained: difference(b.charged(f, o), now)}, nil
}

// charged returns what the fees of f's order o came to, this fill's included.
func (b *Budget) charged(f *Filled, o *OrderFees) kernel.Money {
	out := sum(b.zero(), f.Fee)
	for i := range o.Earlier {
		out = sum(out, o.Earlier[i].Fee)
	}
	return out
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
