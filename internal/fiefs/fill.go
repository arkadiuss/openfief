package fiefs

import (
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Breach is why a booked fill breached the fief's lease. A fill is the
// broker's fact: it is booked whatever it is, and a breach suspends an active
// fief (P-24's lease breach; not decided).
type Breach string

// The breaches, a closed set.
const (
	// BreachPastLimit: the fill is priced past its intent's limit, a buy above
	// it or a sale below it. The execution context finds it.
	BreachPastLimit Breach = "past_limit"
	// BreachPastOrder: the fill is for more units than its order had left.
	// The execution context finds it.
	BreachPastOrder Breach = "past_order"
	// BreachPastReservation: a buy's cost and fee, or a sale's fee or units,
	// are more than its reservation still held.
	BreachPastReservation Breach = "past_reservation"
	// BreachPastLease: after the fill, the fief's usage passes its lease.
	BreachPastLease Breach = "past_lease"
)

// Breaches returns every breach.
func Breaches() []Breach {
	return []Breach{BreachPastLimit, BreachPastOrder, BreachPastReservation, BreachPastLease}
}

// Purchase is one fill of a buy: the units of the instrument it bought, their
// cost, which becomes the cost of their lot, and the fee.
type Purchase struct {
	Instrument ledger.Instrument
	Units      kernel.Quantity
	Cost       kernel.Money
	Fee        kernel.Money
	// Breaches are what the caller already found wrong with the fill, such
	// as BreachPastLimit or BreachPastOrder. They are booked with it.
	Breaches []Breach
}

// Sale is one fill of a sale: the units of the instrument it sold, the cost
// of the lots it consumed (FIFO, ledger.ConsumeFIFO), the gross proceeds and
// the fee.
type Sale struct {
	Instrument ledger.Instrument
	Units      kernel.Quantity
	LotsCost   kernel.Money
	Proceeds   kernel.Money
	Fee        kernel.Money
	// Breaches are what the caller already found wrong with the fill, as for
	// a Purchase.
	Breaches []Breach
}

// Booking is what booking one fill did besides changing the budget: what a
// sale swept to the offensive sleeve, and every breach it raised, the
// caller's first.
type Booking struct {
	Swept    kernel.Money
	Breaches []Breach
}

// Breached says whether the fill breached the lease.
func (b *Booking) Breached() bool { return len(b.Breaches) > 0 }

// Commit books one fill of the buy id reserved for (P-25): its cost and fee
// move from the reservation to the cost of the fief's holdings and to its
// shortfall, and its units join the holdings. What the reservation still
// holds stays reserved until Release. A fill whose cost and fee are more than
// the reservation still holds is booked all the same, its reservation emptied,
// with BreachPastReservation, and with BreachPastLease if the usage then
// passes the lease. It fails only for a fill it cannot book: an unknown or
// sale reservation, no units, a cost that is not positive, a negative fee or
// another currency.
func (b *Budget) Commit(id ReservationID, p *Purchase) (Budget, Booking, error) {
	i, err := b.reserved(id, false, ledger.Instrument{})
	if err != nil {
		return Budget{}, Booking{}, err
	}
	if err := b.positive(p.Cost); err != nil {
		return Budget{}, Booking{}, err
	}
	if err := b.nonNegative(p.Fee); err != nil {
		return Budget{}, Booking{}, err
	}
	if p.Units.Sign() <= 0 {
		return Budget{}, Booking{}, fmt.Errorf("%w: a fill of no units", ErrInvalidAmount)
	}
	booking := Booking{Swept: b.zero(), Breaches: slices.Clone(p.Breaches)}
	out := b.clone()
	r := &out.reservations[i]
	used := sum(p.Cost, p.Fee)
	if used.Amount().Cmp(r.Notional.Amount()) > 0 {
		booking.Breaches = append(booking.Breaches, BreachPastReservation)
	}
	r.Notional = difference(r.Notional, used)
	out.cost = sum(out.cost, p.Cost)
	out.shortfall = sum(out.shortfall, p.Fee)
	out.addUnits(p.Instrument, p.Units)
	out.checkLease(&booking)
	return out, booking, nil
}

// Sell books one fill of the sale id reserved for, following P-12: the cost
// of the lots it consumed leaves the holdings' cost, its units leave the
// holdings and the reservation, and its fee leaves the reservation. Its net
// proceeds, what it brought less the lots' cost and the fee, fill the
// shortfall first, and whatever passes the lease is swept to the offensive
// sleeve and returned; a net loss adds to the shortfall. So a gain never adds
// buying power above the lease. A fill of more units or fee than the
// reservation still held is booked with BreachPastReservation, and one that
// leaves the usage past the lease with BreachPastLease. It fails only for a
// sale it cannot book: an unknown, buy or other instrument's reservation, no
// units, more units or lots' cost than the holdings carry, a negative amount
// or another currency.
func (b *Budget) Sell(id ReservationID, s *Sale) (Budget, Booking, error) {
	i, err := b.reserved(id, true, s.Instrument)
	if err != nil {
		return Budget{}, Booking{}, err
	}
	if err := b.checkSale(s); err != nil {
		return Budget{}, Booking{}, err
	}
	booking := Booking{Breaches: slices.Clone(s.Breaches)}
	out := b.clone()
	r := &out.reservations[i]
	if s.Units.Cmp(r.Units) > 0 || s.Fee.Amount().Cmp(r.Notional.Amount()) > 0 {
		booking.Breaches = append(booking.Breaches, BreachPastReservation)
	}
	r.Units = fewer(r.Units, s.Units)
	r.Notional = difference(r.Notional, s.Fee)
	out.cost = difference(out.cost, s.LotsCost)
	out.addUnits(s.Instrument, s.Units.Neg())
	net := kernel.NewMoney(s.Proceeds.Amount().Sub(s.LotsCost.Amount()).Sub(s.Fee.Amount()), b.lease.Currency())
	if net.Sign() < 0 {
		out.shortfall = sum(out.shortfall, net.Neg())
	}
	booking.Swept = out.fill(net)
	out.checkLease(&booking)
	return out, booking, nil
}

// checkSale checks what Sell cannot book.
func (b *Budget) checkSale(s *Sale) error {
	if err := b.nonNegative(s.LotsCost, s.Proceeds, s.Fee); err != nil {
		return err
	}
	switch {
	case s.Units.Sign() <= 0:
		return fmt.Errorf("%w: a sale of no units", ErrInvalidAmount)
	case s.Units.Cmp(b.units[s.Instrument]) > 0:
		return fmt.Errorf("%w: a sale of more units than the holdings carry", ErrInvalidAmount)
	case s.LotsCost.Amount().Cmp(b.cost.Amount()) > 0:
		return fmt.Errorf("%w: a sale of more cost than the holdings carry", ErrInvalidAmount)
	}
	return nil
}

// reserved returns the index of reservation id, which must be a sale of in
// when sale is true and a buy otherwise.
func (b *Budget) reserved(id ReservationID, sale bool, in ledger.Instrument) (int, error) {
	i := b.find(id)
	if i < 0 {
		return -1, fmt.Errorf("%w: %s", ErrNoReservation, id)
	}
	r := &b.reservations[i]
	if r.Sale != sale || (sale && r.Instrument != in) {
		return -1, fmt.Errorf("%w: %s", ErrWrongReservation, id)
	}
	return i, nil
}

// addUnits adds n units of in to the holdings, n being negative for a sale,
// and forgets an instrument none of which is left.
func (b *Budget) addUnits(in ledger.Instrument, n kernel.Quantity) {
	if b.units == nil {
		b.units = map[ledger.Instrument]kernel.Quantity{}
	}
	left := b.units[in].Add(n)
	if left.Sign() <= 0 {
		delete(b.units, in)
		return
	}
	b.units[in] = left
}

// checkLease adds BreachPastLease to booking when the usage passes the lease.
func (b *Budget) checkLease(booking *Booking) {
	if b.over() {
		booking.Breaches = append(booking.Breaches, BreachPastLease)
	}
}

// fewer returns a less b, or zero if b is more.
func fewer(a, b kernel.Quantity) kernel.Quantity {
	if b.Cmp(a) >= 0 {
		return kernel.Quantity{}
	}
	return a.Sub(b)
}
