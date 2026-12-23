package fiefs

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Errors of the lease arithmetic (P-12, P-13; not decided). None quotes an
// amount (GR-12). A fill is never refused for its size or price: it is the
// broker's fact, booked with a Breach (fill.go). Only what the fief asks for, a
// reservation, a sale reservation or a lease change, is refused for the lease.
var (
	// ErrInvalidLease reports a lease that is not a positive amount.
	ErrInvalidLease = errors.New("invalid lease")
	// ErrInvalidAmount reports an amount the lease arithmetic cannot take: a
	// reservation that is not positive, a negative cost, fee or proceeds, a
	// fill of no units, or a sale of more lots' cost than the fief's holdings
	// carry. A sale of more units than the fief holds is booked, with
	// BreachPastHoldings.
	ErrInvalidAmount = errors.New("invalid amount")
	// ErrNotAvailable reports a reservation, a sale reservation or a lease
	// change that would put the fief's usage above its lease (GR-6).
	ErrNotAvailable = errors.New("not available within the lease")
	// ErrUnitsNotAvailable reports a sale reservation of more units than the
	// fief holds and has not already reserved for another sale.
	ErrUnitsNotAvailable = errors.New("units not available to sell")
	// ErrReservationExists reports a second reservation under one ID.
	ErrReservationExists = errors.New("reservation already exists")
	// ErrNoReservation reports a reservation that does not exist, or no
	// longer does.
	ErrNoReservation = errors.New("no such reservation")
	// ErrWrongReservation reports a fill booked to a reservation of the other
	// side, or a sale of another instrument than its reservation's.
	ErrWrongReservation = errors.New("the fill is not its reservation's")
	// ErrLotsMismatch reports a budget whose cost differs from the cost of the
	// fief's lots in the ledger.
	ErrLotsMismatch = errors.New("budget cost differs from the cost of the fief's lots")
)

// Lease is a fief's amount and currency: the limit GR-6 holds, which nothing
// the fief asks for takes its usage past (P-12, not decided).
type Lease struct {
	amount kernel.Money
}

// NewLease returns a lease of amount, which must be positive and have a
// currency.
func NewLease(amount kernel.Money) (Lease, error) {
	if amount.Currency().IsZero() || amount.Sign() <= 0 {
		return Lease{}, fmt.Errorf("%w: a lease is a positive amount in a currency", ErrInvalidLease)
	}
	return Lease{amount: amount}, nil
}

// Amount returns the lease's amount.
func (l Lease) Amount() kernel.Money { return l.amount }

// Currency returns the lease's currency, the currency of all its arithmetic.
func (l Lease) Currency() kernel.Currency { return l.amount.Currency() }

// ReservationID names one reservation: in practice the intent it is held for.
type ReservationID string

// Reservation is what the lease holds for one intent until it is filled,
// released or killed (P-13, not decided): notional for a buy, and for a sale
// its fee and the units it sells, so two sales never sell the same units.
type Reservation struct {
	ID ReservationID
	// Notional is what the reservation still holds of the lease: for a buy,
	// its units at the limit price and its fee allowance, less what its fills
	// cost; for a sale, what is left of its fee allowance.
	Notional kernel.Money
	// Sale says the reservation is for a sale, which also holds Units of
	// Instrument, each to bring at least Limit.
	Sale       bool
	Instrument ledger.Instrument
	Units      kernel.Quantity
	Limit      kernel.Money
	// FeePaid is, for a sale, the part of its fills' fees its reserved fee
	// covered that their gains have not won back yet. It stays with the
	// reservation, where the units still to sell at the limit pay for it, and
	// joins the shortfall when the reservation is released.
	FeePaid kernel.Money
}

// Uses returns how much of the lease r uses: a buy's notional, and the part of
// a sale's fee, what is left of its allowance and what its fills paid of it,
// that its units at the limit price would not bring, since a sale's proceeds
// pay its fee.
func (r *Reservation) Uses() kernel.Money {
	if !r.Sale {
		return r.Notional
	}
	return difference(sum(r.Notional, r.FeePaid), r.Limit.Mul(r.Units.Decimal()))
}

// Unfilled is what a confirmed cancel left unfilled of an order: its units
// and, for a buy, their notional at the limit price. Only that is released;
// what the broker confirms filled stays reserved until its fills are booked.
type Unfilled struct {
	Units    kernel.Quantity
	Notional kernel.Money
}

// Released is what ending a reservation, or releasing the unfilled part of
// one, did: the notional it returned to the available amount, a sale's units
// it returned to what can be sold, the fee a sale's fills paid that their
// gains did not win back, which joins the shortfall, and BreachPastLease when
// that takes the usage past the lease, since the units that were to pay for
// it are no longer sold.
type Released struct {
	Notional kernel.Money
	Units    kernel.Quantity
	FeePaid  kernel.Money
	Breaches []Breach
}

// Breached says whether the release breached the lease.
func (r *Released) Breached() bool { return len(r.Breaches) > 0 }

// SaleReservation is what a sale asks the lease for: the units of one
// instrument it sells, the limit price each brings at least, and the most
// its fills may charge in fees.
type SaleReservation struct {
	Instrument ledger.Instrument
	Units      kernel.Quantity
	Limit      kernel.Money
	Fee        kernel.Money
}

// Usage is how much of a lease a fief uses, following P-12 (not decided):
// what its reservations use, the cost of its holdings' lots, and its
// shortfall, the fees and realized losses not yet won back or topped up, one
// number with no order between them. Market value never counts, so a gain
// adds no buying power.
type Usage struct {
	Reserved  kernel.Money
	Cost      kernel.Money
	Shortfall kernel.Money
}

// Total returns the sum of the parts: what the lease must cover.
func (u *Usage) Total() kernel.Money { return sum(u.Reserved, u.Cost, u.Shortfall) }

// Budget is a fief's lease and what uses it: P-11 (c)'s budget ledger for one
// fief (P-12, P-13; not decided). It is a value: every operation returns a new
// Budget and leaves the old one as it was, and an operation that fails changes
// nothing. No part of its usage is negative; its usage passes the lease only by
// a fill, which is booked with a Breach.
type Budget struct {
	lease        Lease
	reservations []Reservation
	cost         kernel.Money
	shortfall    kernel.Money
	units        map[ledger.Instrument]kernel.Quantity
	booked       map[FillID]bool
}

// NewBudget returns the budget of a fief that has just opened its lease:
// nothing used, the whole lease available.
func NewBudget(lease Lease) Budget {
	zero := kernel.NewMoney(kernel.Decimal{}, lease.Currency())
	return Budget{lease: lease, cost: zero, shortfall: zero}
}

// Lease returns the budget's lease.
func (b *Budget) Lease() Lease { return b.lease }

// Reservations returns the reservations the budget holds, in the order they
// were made.
func (b *Budget) Reservations() []Reservation { return slices.Clone(b.reservations) }

// Reservation returns the reservation id, if the budget holds it.
func (b *Budget) Reservation(id ReservationID) (Reservation, bool) {
	i := b.find(id)
	if i < 0 {
		return Reservation{}, false
	}
	return b.reservations[i], true
}

// Units returns how many units of in the fief holds.
func (b *Budget) Units(in ledger.Instrument) kernel.Quantity { return b.units[in] }

// Holdings returns the units of every instrument the fief holds any of.
func (b *Budget) Holdings() map[ledger.Instrument]kernel.Quantity { return maps.Clone(b.units) }

// Usage returns how much of the lease the fief uses (P-12).
func (b *Budget) Usage() Usage {
	reserved := b.zero()
	for i := range b.reservations {
		reserved = sum(reserved, b.reservations[i].Uses())
	}
	return Usage{Reserved: reserved, Cost: b.cost, Shortfall: b.shortfall}
}

// Used returns the total of b's usage: what its lease must cover.
func (b *Budget) Used() kernel.Money {
	u := b.Usage()
	return u.Total()
}

// Available returns what the fief may still reserve: its lease less its
// usage, never negative.
func (b *Budget) Available() kernel.Money {
	return difference(b.lease.amount, b.Used())
}

// Reserve holds notional against the lease for one buy (P-13). It fails with
// ErrNotAvailable when notional is more than is available, so two intents can
// never both be funded past the lease.
func (b *Budget) Reserve(id ReservationID, notional kernel.Money) (Budget, error) {
	if err := b.positive(notional); err != nil {
		return Budget{}, err
	}
	return b.add(&Reservation{ID: id, Notional: notional})
}

// ReserveSale holds a sale's fee allowance and the units it sells (P-13). It
// fails with ErrUnitsNotAvailable when the fief does not hold the units or
// another sale already reserved them, and with ErrNotAvailable when the fee is
// more than the units bring at the limit price and what is available.
func (b *Budget) ReserveSale(id ReservationID, s *SaleReservation) (Budget, error) {
	if err := b.positive(s.Limit); err != nil {
		return Budget{}, err
	}
	if err := b.nonNegative(s.Fee); err != nil {
		return Budget{}, err
	}
	if s.Units.Sign() <= 0 {
		return Budget{}, fmt.Errorf("%w: a sale of no units", ErrInvalidAmount)
	}
	if s.Units.Cmp(b.freeUnits(s.Instrument)) > 0 {
		return Budget{}, fmt.Errorf("%w: reserving for %s", ErrUnitsNotAvailable, id)
	}
	return b.add(&Reservation{ID: id, Notional: s.Fee, Sale: true, Instrument: s.Instrument, Units: s.Units, Limit: s.Limit, FeePaid: b.zero()})
}

// Release ends the reservation id and returns what it still held to the
// available amount (P-13, P-25), and a sale's units to what can be sold: what
// a cancelled order left once its confirmed fills are booked, what a filled
// order's price left unused, or the whole of an intent that was denied,
// expired, killed or rejected by the broker. The fee a sale's fills paid that
// their gains did not win back joins the shortfall, with BreachPastLease if
// that takes the usage past the lease.
func (b *Budget) Release(id ReservationID) (Budget, Released, error) {
	i := b.find(id)
	if i < 0 {
		return Budget{}, Released{}, fmt.Errorf("%w: %s", ErrNoReservation, id)
	}
	out := b.clone()
	r := out.reservations[i]
	released := Released{Notional: r.Notional, Units: r.Units, FeePaid: b.zero()}
	if r.Sale {
		released.FeePaid = r.FeePaid
		out.shortfall = sum(out.shortfall, r.FeePaid)
	}
	out.reservations = slices.Delete(out.reservations, i, i+1)
	out.checkRelease(b, &released)
	return out, released, nil
}

// ReleaseUnfilled returns to the available amount what a confirmed cancel
// left unfilled of the order reservation id is held for (P-25): a buy's
// unfilled notional, at most what it still holds, and a sale's unfilled
// units, at most what it still holds. The rest stays reserved for the fills
// the broker confirmed and has not reported yet, and Release ends it once
// they are booked. A sale whose units no longer pay for the fee its fills
// paid can take the usage past the lease: that is BreachPastLease.
func (b *Budget) ReleaseUnfilled(id ReservationID, u *Unfilled) (Budget, Released, error) {
	i := b.find(id)
	if i < 0 {
		return Budget{}, Released{}, fmt.Errorf("%w: %s", ErrNoReservation, id)
	}
	if u.Units.Sign() < 0 {
		return Budget{}, Released{}, fmt.Errorf("%w: negative units", ErrInvalidAmount)
	}
	out := b.clone()
	r := &out.reservations[i]
	released := Released{Notional: b.zero(), FeePaid: b.zero()}
	if r.Sale {
		released.Units = smallerQuantity(r.Units, u.Units)
		r.Units = r.Units.Sub(released.Units)
	} else {
		if err := b.nonNegative(u.Notional); err != nil {
			return Budget{}, Released{}, err
		}
		released.Notional = smaller(r.Notional, u.Notional)
		r.Notional = difference(r.Notional, released.Notional)
	}
	out.checkRelease(b, &released)
	return out, released, nil
}

// TopUp books capital the offensive sleeve puts back into the fief after an
// approved top-up: it fills the shortfall and returns what was more than the
// shortfall, which stays in the sleeve. It never changes the lease: a lease
// change is P-24's own edge, ChangeLease.
func (b *Budget) TopUp(amount kernel.Money) (Budget, kernel.Money, error) {
	if err := b.positive(amount); err != nil {
		return Budget{}, kernel.Money{}, err
	}
	out := b.clone()
	rest := out.fill(amount)
	return out, rest, nil
}

// ChangeLease replaces the lease with one in the same currency. It fails with
// ErrNotAvailable when the fief already uses more than the new amount.
//
// Both refusals are open questions to the author: whether a lease may change
// currency (Q21), and whether a lease may be lowered below what the fief
// already uses (Q22). Until they are answered, both are refused.
func (b *Budget) ChangeLease(l Lease) (Budget, error) {
	if !l.Currency().Equal(b.lease.Currency()) {
		return Budget{}, &kernel.CurrencyMismatchError{Left: b.lease.Currency(), Right: l.Currency()}
	}
	if b.Used().Amount().Cmp(l.amount.Amount()) > 0 {
		return Budget{}, fmt.Errorf("%w: the fief uses more than the new lease", ErrNotAvailable)
	}
	out := b.clone()
	out.lease = l
	return out, nil
}

// Settled says whether the fief holds nothing: no reservation, no cost of
// holdings and no units. Only then can it close.
func (b *Budget) Settled() bool {
	return len(b.reservations) == 0 && b.cost.IsZero() && len(b.units) == 0
}

// CheckLots compares the budget's cost with the cost of the fief's lots in the
// ledger (ledger.Lot.Cost, their fees being in the budget's shortfall), and
// fails with ErrLotsMismatch when they differ, which a reconciliation treats
// as a mismatch (P-15).
func (b *Budget) CheckLots(lots []ledger.Lot) error {
	cost, err := LotsCost(lots, b.lease.Currency())
	if err != nil {
		return err
	}
	if !cost.Equal(b.cost) {
		return ErrLotsMismatch
	}
	return nil
}

// LotsCost returns the cost of lots in currency c: the sum of their costs.
// A lot in another currency fails with a *kernel.CurrencyMismatchError.
func LotsCost(lots []ledger.Lot, c kernel.Currency) (kernel.Money, error) {
	total := kernel.NewMoney(kernel.Decimal{}, c)
	for i := range lots {
		next, err := total.Add(lots[i].Cost)
		if err != nil {
			return kernel.Money{}, fmt.Errorf("lot %s: %w", lots[i].Origin, err)
		}
		total = next
	}
	return total, nil
}

// add holds r, unless its ID is taken or what it uses is more than is
// available.
func (b *Budget) add(r *Reservation) (Budget, error) {
	if b.find(r.ID) >= 0 {
		return Budget{}, fmt.Errorf("%w: %s", ErrReservationExists, r.ID)
	}
	if r.Uses().Amount().Cmp(b.Available().Amount()) > 0 {
		return Budget{}, fmt.Errorf("%w: reserving for %s", ErrNotAvailable, r.ID)
	}
	out := b.clone()
	out.reservations = append(out.reservations, *r)
	return out, nil
}

// freeUnits returns the units of in the fief holds that no sale reserved.
func (b *Budget) freeUnits(in ledger.Instrument) kernel.Quantity {
	free := b.units[in]
	for i := range b.reservations {
		if r := &b.reservations[i]; r.Sale && r.Instrument == in {
			free = free.Sub(r.Units)
		}
	}
	return free
}

// over says whether the usage is above the lease, as only a booked fill, or
// the release of a sale whose fills paid a fee its units were to pay for, can
// make it.
func (b *Budget) over() bool { return b.Used().Amount().Cmp(b.lease.amount.Amount()) > 0 }

// checkRelease adds BreachPastLease to released when releasing raised the
// usage from what it was before and left it past the lease.
func (b *Budget) checkRelease(before *Budget, released *Released) {
	if b.over() && b.Used().Amount().Cmp(before.Used().Amount()) > 0 {
		released.Breaches = append(released.Breaches, BreachPastLease)
	}
}

// fill applies amount to the shortfall and returns what is left of it: what
// goes to the offensive sleeve. A non-positive amount changes nothing and
// leaves nothing.
func (b *Budget) fill(amount kernel.Money) kernel.Money {
	if amount.Sign() <= 0 {
		return b.zero()
	}
	take := smaller(b.shortfall, amount)
	b.shortfall = difference(b.shortfall, take)
	return difference(amount, take)
}

// find returns the index of reservation id, or -1.
func (b *Budget) find(id ReservationID) int {
	return slices.IndexFunc(b.reservations, func(r Reservation) bool { return r.ID == id })
}

// clone returns a copy of b that shares nothing with it.
func (b *Budget) clone() Budget {
	out := *b
	out.reservations = slices.Clone(b.reservations)
	out.units = maps.Clone(b.units)
	out.booked = maps.Clone(b.booked)
	return out
}

// zero returns nothing in the lease's currency.
func (b *Budget) zero() kernel.Money { return kernel.NewMoney(kernel.Decimal{}, b.lease.Currency()) }

// positive checks that m is above zero and in the lease's currency.
func (b *Budget) positive(m kernel.Money) error {
	if err := b.nonNegative(m); err != nil {
		return err
	}
	if m.Sign() == 0 {
		return fmt.Errorf("%w: zero", ErrInvalidAmount)
	}
	return nil
}

// nonNegative checks that every amount is zero or more and in the lease's
// currency. A budget never converts: another currency is refused (Q21).
func (b *Budget) nonNegative(amounts ...kernel.Money) error {
	for _, m := range amounts {
		if !m.Currency().Equal(b.lease.Currency()) {
			return &kernel.CurrencyMismatchError{Left: b.lease.Currency(), Right: m.Currency()}
		}
		if m.Sign() < 0 {
			return fmt.Errorf("%w: negative", ErrInvalidAmount)
		}
	}
	return nil
}

// sum adds amounts of one currency, which the callers have checked.
func sum(first kernel.Money, rest ...kernel.Money) kernel.Money {
	total := first.Amount()
	for _, m := range rest {
		total = total.Add(m.Amount())
	}
	return kernel.NewMoney(total, first.Currency())
}

// difference returns a less b, or zero if b is more, in a's currency.
func difference(a, b kernel.Money) kernel.Money {
	d := a.Amount().Sub(b.Amount())
	if d.Sign() < 0 {
		return kernel.NewMoney(kernel.Decimal{}, a.Currency())
	}
	return kernel.NewMoney(d, a.Currency())
}

// smallerQuantity returns the smaller of a and b.
func smallerQuantity(a, b kernel.Quantity) kernel.Quantity {
	if a.Cmp(b) <= 0 {
		return a
	}
	return b
}

// smaller returns the smaller of a and b, of one currency.
func smaller(a, b kernel.Money) kernel.Money {
	if a.Amount().Cmp(b.Amount()) <= 0 {
		return a
	}
	return b
}
