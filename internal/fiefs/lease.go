package fiefs

import (
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Errors of the lease arithmetic (P-12, P-13; not decided). None quotes an
// amount (GR-12).
var (
	// ErrInvalidLease reports a lease that is not a positive amount.
	ErrInvalidLease = errors.New("invalid lease")
	// ErrInvalidAmount reports an amount the lease arithmetic cannot take: a
	// reservation that is not positive, a negative cost, fee or proceeds, or a
	// sale of more cost than the fief's holdings carry.
	ErrInvalidAmount = errors.New("invalid amount")
	// ErrNotAvailable reports a reservation, a sale or a lease change that
	// would put the fief's usage above its lease (GR-6).
	ErrNotAvailable = errors.New("not available within the lease")
	// ErrReservationExists reports a second reservation under one ID.
	ErrReservationExists = errors.New("reservation already exists")
	// ErrNoReservation reports a reservation that does not exist, or no
	// longer does.
	ErrNoReservation = errors.New("no such reservation")
	// ErrExceedsReservation reports a fill whose cost and fee are more than
	// what its reservation still holds.
	ErrExceedsReservation = errors.New("fill exceeds its reservation")
	// ErrLotsMismatch reports a budget whose cost differs from the cost of the
	// fief's lots in the ledger.
	ErrLotsMismatch = errors.New("budget cost differs from the cost of the fief's lots")
)

// Lease is a fief's amount and currency: the limit GR-6 holds, which the fief's
// usage never exceeds (P-12, not decided).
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

// Reservation is notional held against a lease for one intent until it is
// filled, released or killed (P-13, not decided). Notional is what it still
// holds: a fill takes its cost and fee from it.
type Reservation struct {
	ID       ReservationID
	Notional kernel.Money
}

// Usage is how much of a lease a fief uses, following P-12 (not decided):
// the notional its reservations hold, the cost of its holdings' lots, and the
// fees and realized losses not yet won back or topped up. Market value never
// counts, so a gain adds no buying power.
type Usage struct {
	Reserved kernel.Money
	Cost     kernel.Money
	Fees     kernel.Money
	Losses   kernel.Money
}

// Total returns the sum of the parts: what the lease must cover.
func (u *Usage) Total() kernel.Money {
	return sum(u.Reserved, u.Cost, u.Fees, u.Losses)
}

// Purchase is what one fill of a buy costs the fief: the cost of the units,
// which becomes the cost of their lot, and the fee.
type Purchase struct {
	Cost kernel.Money
	Fee  kernel.Money
}

// Sale is what one sale gives back: the cost of the lots it consumed (FIFO,
// ledger.ConsumeFIFO), the gross proceeds and the fee.
type Sale struct {
	LotsCost kernel.Money
	Proceeds kernel.Money
	Fee      kernel.Money
}

// Budget is a fief's lease and what uses it: P-11 (c)'s budget ledger for one
// fief (P-12, P-13; not decided). It is a value: every operation returns a new
// Budget and leaves the old one as it was, and an operation that fails changes
// nothing. Its invariant: no part of its usage is negative, and its usage
// never exceeds the lease.
type Budget struct {
	lease        Lease
	reservations []Reservation
	cost         kernel.Money
	fees         kernel.Money
	losses       kernel.Money
}

// NewBudget returns the budget of a fief that has just opened its lease: nothing
// used, the whole lease available.
func NewBudget(lease Lease) Budget {
	zero := kernel.NewMoney(kernel.Decimal{}, lease.Currency())
	return Budget{lease: lease, cost: zero, fees: zero, losses: zero}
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

// Usage returns how much of the lease the fief uses (P-12).
func (b *Budget) Usage() Usage {
	reserved := b.zero()
	for _, r := range b.reservations {
		reserved = sum(reserved, r.Notional)
	}
	return Usage{Reserved: reserved, Cost: b.cost, Fees: b.fees, Losses: b.losses}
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

// Reserve holds notional against the lease for one intent (P-13). It fails
// with ErrNotAvailable when notional is more than is available, so two
// intents can never both be funded past the lease.
func (b *Budget) Reserve(id ReservationID, notional kernel.Money) (Budget, error) {
	if err := b.positive(notional); err != nil {
		return Budget{}, err
	}
	if b.find(id) >= 0 {
		return Budget{}, fmt.Errorf("%w: %s", ErrReservationExists, id)
	}
	if notional.Amount().Cmp(b.Available().Amount()) > 0 {
		return Budget{}, fmt.Errorf("%w: reserving for %s", ErrNotAvailable, id)
	}
	out := b.clone()
	out.reservations = append(out.reservations, Reservation{ID: id, Notional: notional})
	return out, nil
}

// Commit books one fill of the intent id reserved for (P-25): its cost and fee
// move from the reservation to the cost of the fief's holdings and to its
// fees, so the usage does not change. What the reservation still holds stays
// reserved until Release, for the rest of the order or, after the final fill,
// to be released. A fill whose cost and fee are more than the reservation
// still holds fails with ErrExceedsReservation and books nothing.
func (b *Budget) Commit(id ReservationID, p Purchase) (Budget, error) {
	i := b.find(id)
	if i < 0 {
		return Budget{}, fmt.Errorf("%w: %s", ErrNoReservation, id)
	}
	if err := b.positive(p.Cost); err != nil {
		return Budget{}, err
	}
	if err := b.nonNegative(p.Fee); err != nil {
		return Budget{}, err
	}
	used := sum(p.Cost, p.Fee)
	if used.Amount().Cmp(b.reservations[i].Notional.Amount()) > 0 {
		return Budget{}, fmt.Errorf("%w: %s", ErrExceedsReservation, id)
	}
	out := b.clone()
	out.reservations[i].Notional = difference(out.reservations[i].Notional, used)
	out.cost = sum(out.cost, p.Cost)
	out.fees = sum(out.fees, p.Fee)
	return out, nil
}

// Release ends the reservation id and returns what it still held to the
// available amount (P-13, P-25): the unfilled remainder of a cancelled order,
// what a filled order's price left unused, or the whole of an intent that was
// denied, expired, killed or rejected by the broker. It returns the amount
// released.
func (b *Budget) Release(id ReservationID) (Budget, kernel.Money, error) {
	i := b.find(id)
	if i < 0 {
		return Budget{}, kernel.Money{}, fmt.Errorf("%w: %s", ErrNoReservation, id)
	}
	out := b.clone()
	released := out.reservations[i].Notional
	out.reservations = slices.Delete(out.reservations, i, i+1)
	return out, released, nil
}

// Sell books one sale of the fief's holdings, following P-12: the cost of the
// lots it consumed leaves the holdings' cost, and the fee adds to the fees. A
// loss adds to the losses, so it shrinks what the agent can redeploy. A gain
// wins back earlier losses and then fees, which returns the proceeds to the
// available amount up to the lease; the rest is swept to the offensive sleeve
// and returned. So a gain never adds buying power above the lease.
func (b *Budget) Sell(s *Sale) (Budget, kernel.Money, error) {
	if err := b.nonNegative(s.LotsCost, s.Proceeds, s.Fee); err != nil {
		return Budget{}, kernel.Money{}, err
	}
	if s.LotsCost.Amount().Cmp(b.cost.Amount()) > 0 {
		return Budget{}, kernel.Money{}, fmt.Errorf("%w: a sale of more cost than the holdings carry", ErrInvalidAmount)
	}
	out := b.clone()
	out.cost = difference(out.cost, s.LotsCost)
	out.fees = sum(out.fees, s.Fee)
	gain := kernel.NewMoney(s.Proceeds.Amount().Sub(s.LotsCost.Amount()), b.lease.Currency())
	if gain.Sign() < 0 {
		out.losses = sum(out.losses, gain.Neg())
	}
	swept := out.winBack(gain)
	if out.Used().Amount().Cmp(b.lease.amount.Amount()) > 0 {
		return Budget{}, kernel.Money{}, fmt.Errorf("%w: a sale whose fee is more than its proceeds and what is available", ErrNotAvailable)
	}
	return out, swept, nil
}

// TopUp books capital the offensive sleeve puts back into the fief after an
// approved top-up: it wins back losses and then fees, as a gain would, and
// returns what was more than they were, which stays in the sleeve. It never
// changes the lease; ChangeLease does.
func (b *Budget) TopUp(amount kernel.Money) (Budget, kernel.Money, error) {
	if err := b.positive(amount); err != nil {
		return Budget{}, kernel.Money{}, err
	}
	out := b.clone()
	rest := out.winBack(amount)
	return out, rest, nil
}

// ChangeLease replaces the lease with one in the same currency. It fails with
// ErrNotAvailable when the fief already uses more than the new amount.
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

// Settled says whether the fief holds nothing: no reservation and no cost of
// holdings. Only then can it close.
func (b *Budget) Settled() bool { return len(b.reservations) == 0 && b.cost.IsZero() }

// CheckLots compares the budget's cost with the cost of the fief's lots in the
// ledger (ledger.Lot.Cost, their fees being in the budget's fees), and fails with
// ErrLotsMismatch when they differ, which a reconciliation treats as a
// mismatch (P-15).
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

// winBack applies amount to the losses first and then the fees, and returns
// what is left of it: what goes to the offensive sleeve. A non-positive amount
// changes nothing and leaves nothing.
func (b *Budget) winBack(amount kernel.Money) kernel.Money {
	left := amount
	if left.Sign() <= 0 {
		return b.zero()
	}
	for _, part := range []*kernel.Money{&b.losses, &b.fees} {
		take := smaller(*part, left)
		*part = difference(*part, take)
		left = difference(left, take)
	}
	return left
}

// find returns the index of reservation id, or -1.
func (b *Budget) find(id ReservationID) int {
	return slices.IndexFunc(b.reservations, func(r Reservation) bool { return r.ID == id })
}

// clone returns a copy of b that shares nothing with it.
func (b *Budget) clone() Budget {
	out := *b
	out.reservations = slices.Clone(b.reservations)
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
// currency.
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

// smaller returns the smaller of a and b, of one currency.
func smaller(a, b kernel.Money) kernel.Money {
	if a.Amount().Cmp(b.Amount()) <= 0 {
		return a
	}
	return b
}
