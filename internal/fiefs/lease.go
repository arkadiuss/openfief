package fiefs

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Errors of the lease arithmetic (D-236, D-237, D-241). None quotes an
// amount (GR-12). A fill is never refused for its size or price: it is the
// broker's fact, booked with a Breach (fill.go). Only what the fief asks for, a
// reservation, a sale reservation or a lease change, is refused for the lease.
var (
	// ErrInvalidLease reports a lease that is not a positive amount.
	ErrInvalidLease = errors.New("invalid lease")
	// ErrInvalidAmount reports an amount the lease arithmetic cannot take: a
	// buy or a sale of no units or with no limit price, a negative cost, fee
	// or proceeds, a fill of no units, a fee schedule's fee that is negative,
	// or a sale of more lots' cost than the fief's holdings carry. A sale of
	// more units than the fief holds is booked, with BreachPastHoldings.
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
	// side, or of another instrument than its reservation's.
	ErrWrongReservation = errors.New("the fill is not its reservation's")
	// ErrLotsMismatch reports a budget whose cost differs from the cost of the
	// fief's lots in the ledger.
	ErrLotsMismatch = errors.New("budget cost differs from the cost of the fief's lots")
)

// Lease is a fief's amount and currency: the limit GR-6 holds, which nothing
// the fief asks for takes its usage past (D-236, D-237).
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

// FeeSchedule is the broker's fee table as the gateway knows it: the fee one
// execution of units at price is charged, in price's currency. The lease
// takes it from its caller on every operation that estimates a fee, and keeps
// none, so a schedule the gateway updates applies from its next call. It must
// be pure: the same units and price always cost the same fee. A fee the
// broker charges above it is booked, with BreachPastFeeSchedule: the table is
// stale (D-241).
//
// It takes no instrument: one table serves every instrument the fief trades.
// Per-instrument fees wait for M1's choice of broker, whose table says
// whether they are needed.
type FeeSchedule interface {
	Fee(units kernel.Quantity, price kernel.Money) (kernel.Money, error)
}

// OwnersRule is a FeeSchedule that the owner set themselves, for a fief on an account without a
// trading connection (D-291). A fee above it says more of the rule than of the broker, so it
// suspends nothing (BreachPastFeeRule).
type OwnersRule interface {
	FeeSchedule
	// SetByOwner says that the owner set it. A schedule that stands for one that can't be read
	// says so too.
	SetByOwner() bool
}

// ownersRule says whether the owner set fees.
func ownersRule(fees FeeSchedule) bool {
	rule, ok := fees.(OwnersRule)
	return ok && rule.SetByOwner()
}

// ReservationID names one reservation: in practice the intent it is held for.
type ReservationID string

// Reservation is what the lease holds for one intent until it is filled,
// released or killed (D-241). A buy's holds its notional with its
// estimated fee, and the exit-fee reserve of the units it buys; a sale's holds
// the units it sells, so two sales never sell the same units, the exit-fee
// reserve it claimed for them from the holding, and the part of its estimated
// fee that reserve does not cover.
type Reservation struct {
	ID ReservationID
	// Sale says the reservation is for a sale.
	Sale       bool
	Instrument ledger.Instrument
	// Units are the units still to buy, or still to sell.
	Units kernel.Quantity
	// Limit is the limit price: the most a buy's units cost, the least a
	// sale's bring.
	Limit kernel.Money
	// Notional is what the reservation itself still holds of the lease: for a
	// buy, its units at the limit price and its estimated fee, less what its
	// fills cost; for a sale, what is left of the part of its estimated fee
	// the exit-fee reserve does not cover, which is what the agent reserved
	// for an extra order.
	Notional kernel.Money
	// Exit is the exit-fee reserve the reservation holds: for a buy, the
	// estimated fee of selling the units it still buys, which each fill moves
	// to the holding pro rata; for a sale, the holding's exit-fee reserve it
	// claimed for the units it sells, which pays its fills' fees first.
	Exit kernel.Money
	// Unsold are a sale's units that a confirmed cancel gave back to the
	// holding (ReleaseUnfilled): Release returns what is left of the
	// exit-fee reserve it claimed to the holding for them.
	Unsold kernel.Quantity
	// claimed is the exit-fee reserve a sale claimed for claimedUnits, its
	// units, when it was reserved: what its unsold units lack once fees
	// spent more of it than its sold units' share is measured against them
	// (Reservation.lacks).
	claimed      kernel.Money
	claimedUnits kernel.Quantity
}

// Uses returns how much of the lease r uses: its notional and its exit-fee
// reserve, in full. Nothing is offset by what a sale is expected to bring.
func (r *Reservation) Uses() kernel.Money { return sum(r.Notional, r.Exit) }

// OrderFee returns the fee r reserved for its order, before any fill of it: for a buy, what
// it holds beyond its units at the limit price, and for a sale, the exit-fee reserve it
// claimed and what it reserved besides. It is the larger of what the agent expects and the
// fee schedule's fee, but for a sale that claimed more than that, or that exits a whole
// holding with less available (Budget.ReserveSale). The broker may charge another.
func (r *Reservation) OrderFee() kernel.Money {
	if r.Sale {
		return r.Uses()
	}
	return difference(r.Notional, r.Limit.Mul(r.Units.Decimal()))
}

// BuyReservation is what a buy asks the lease for: the units of one
// instrument it buys, the limit price each costs at most, and the fee the
// agent expects its fills to charge. The lease reserves the larger of that
// and the fee schedule's fee for the units at the limit, and adds the
// exit-fee reserve, the fee schedule's fee for selling those units at the
// limit.
type BuyReservation struct {
	Instrument ledger.Instrument
	Units      kernel.Quantity
	Limit      kernel.Money
	Fee        kernel.Money
}

// SaleReservation is what a sale asks the lease for: the units of one
// instrument it sells, the limit price each brings at least, and the fee the
// agent expects its fills to charge. Its estimated fee is the larger of that
// and the fee schedule's fee for its units at the limit.
type SaleReservation struct {
	Instrument ledger.Instrument
	Units      kernel.Quantity
	Limit      kernel.Money
	Fee        kernel.Money
}

// Unfilled is what a confirmed cancel left unfilled of an order: its units
// and, for a buy, their notional at the limit price. Only that is released;
// what the broker confirms filled stays reserved until its fills are booked.
type Unfilled struct {
	Units    kernel.Quantity
	Notional kernel.Money
}

// Released is what ending a reservation, or releasing the unfilled part of
// one, did: the notional it released (for a sale, the fee it reserved for
// itself), the exit-fee reserve it released, the exit-fee reserve a sale gave
// back to the holding of the units it no longer sells (Returned, still
// usage), and a reservation's units it gave back. A release never raises the
// usage, so it never breaches the lease: breaches are judged on fills alone.
type Released struct {
	Notional kernel.Money
	Exit     kernel.Money
	Returned kernel.Money
	Units    kernel.Quantity
}

// Usage is how much of a lease a fief uses, following D-236, D-237 and
// D-241: what its reservations use, the cost of its holdings' lots, their
// exit-fee reserve, and its shortfall, the fees and realized losses not yet
// won back or topped up, one number with no order between them. Market value
// never counts, so a gain adds no buying power.
type Usage struct {
	Reserved    kernel.Money
	Cost        kernel.Money
	ExitReserve kernel.Money
	Shortfall   kernel.Money
}

// Total returns the sum of the parts: what the lease must cover.
func (u *Usage) Total() kernel.Money { return sum(u.Reserved, u.Cost, u.ExitReserve, u.Shortfall) }

// Budget is a fief's lease and what uses it: D-241's budget ledger for one
// fief (D-236, D-237, D-241). It is a value: every operation returns a new
// Budget and leaves the old one as it was, and an operation that fails changes
// nothing. No part of its usage is negative; its usage passes the lease only by
// a fill, which is booked with a Breach.
//
// The exit-fee reserve is held per holding: for each instrument, the fee of
// selling its units that no sale has claimed yet. A buy's fill adds its
// units' share of the buy's reserve; a sale reservation claims its units'
// share; a holding sold to none releases what is left of it.
type Budget struct {
	lease        Lease
	reservations []Reservation
	cost         kernel.Money
	shortfall    kernel.Money
	units        map[ledger.Instrument]kernel.Quantity
	exit         map[ledger.Instrument]kernel.Money
	// lack is, per holding, what its exit-fee reserve lacks since released
	// sales spent more of it on fees than their sold units' share
	// (ExitShortfalls).
	lack   map[ledger.Instrument]kernel.Money
	booked map[FillID]bool
	// gains is what a sale's gain above the shortfall does, and ceiling the
	// most a lease whose gains compound grows to (Fief.Approve). An empty
	// gains setting sweeps.
	gains   Gains
	ceiling kernel.Money
}

// NewBudget returns the budget of a fief that has just opened its lease:
// nothing used, the whole lease available.
func NewBudget(lease Lease) Budget {
	zero := kernel.NewMoney(kernel.Decimal{}, lease.Currency())
	return Budget{lease: lease, cost: zero, shortfall: zero}
}

// Lease returns the budget's lease.
func (b *Budget) Lease() Lease { return b.lease }

// Gains returns the budget's gains setting: sweep, unless the owner chose
// compound when approving the fief.
func (b *Budget) Gains() Gains {
	if b.gains == "" {
		return GainsSweep
	}
	return b.gains
}

// Ceiling returns the most the lease grows to when gains compound, and
// false when they are swept.
func (b *Budget) Ceiling() (kernel.Money, bool) {
	return b.ceiling, b.Gains() == GainsCompound
}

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

// ExitReserve returns the exit-fee reserve the holding of in holds for the
// units no sale has claimed.
func (b *Budget) ExitReserve(in ledger.Instrument) kernel.Money {
	if m, ok := b.exit[in]; ok {
		return m
	}
	return b.zero()
}

// Usage returns how much of the lease the fief uses (D-236, D-237).
func (b *Budget) Usage() Usage {
	reserved, exit := b.zero(), b.zero()
	for i := range b.reservations {
		reserved = sum(reserved, b.reservations[i].Uses())
	}
	for _, m := range b.exit {
		exit = sum(exit, m)
	}
	return Usage{Reserved: reserved, Cost: b.cost, ExitReserve: exit, Shortfall: b.shortfall}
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

// FreeUnits returns the units of in the fief holds that no sale reserved.
func (b *Budget) FreeUnits(in ledger.Instrument) kernel.Quantity {
	free := b.units[in]
	for i := range b.reservations {
		if r := &b.reservations[i]; r.Sale && r.Instrument == in {
			free = free.Sub(r.Units)
		}
	}
	return free
}

// Reserve holds a buy's notional, its units at the limit price and its fee,
// and the exit-fee reserve of its units, the fee schedule's fee for selling
// them at the limit (D-241). Its fee is the larger of the agent's estimate and
// the fee schedule's fee for buying its units at the limit: the agent's
// estimate is a label, and a label never lowers a control. It fails with
// ErrNotAvailable when the two together are more than is available, so two
// intents can never both be funded past the lease, and a fief never uses its
// whole lease without the exit of what it holds covered.
//
// What the units cost at the limit is reserved up to the next whole minor unit, such as a
// grosz, since that is what an institution can charge for them.
func (b *Budget) Reserve(id ReservationID, r *BuyReservation, fees FeeSchedule) (Budget, error) {
	if err := b.positive(r.Limit); err != nil {
		return Budget{}, err
	}
	if err := b.nonNegative(r.Fee); err != nil {
		return Budget{}, err
	}
	if r.Units.Sign() <= 0 {
		return Budget{}, fmt.Errorf("%w: a buy of no units", ErrInvalidAmount)
	}
	// One execution's fee, buying the units or selling them, at the limit.
	scheduled, err := b.scheduled(fees, r.Units, r.Limit)
	if err != nil {
		return Budget{}, err
	}
	fee := larger(r.Fee, scheduled)
	res := Reservation{ID: id, Instrument: r.Instrument, Units: r.Units, Limit: r.Limit, Notional: sum(r.Limit.Mul(r.Units.Decimal()).MinorUp(), fee), Exit: scheduled}
	return b.add(&res, res.Uses())
}

// ReserveSale holds a sale's units and its estimated fee (D-241): the larger
// of the fee the agent expects and the fee schedule's fee for the units at
// the limit. It claims the units' share of the holding's exit-fee reserve,
// pro rata to the units no other sale reserved and rounded up as a broker
// charges a fee (claimed), which moves from the holding
// to the reservation and leaves the usage as it was, and reserves of the
// lease only what the estimated fee is more than that share: nothing is
// offset by what the units are expected to bring.
//
// It fails with ErrUnitsNotAvailable when the fief does not hold the units or
// another sale already reserved them, and with ErrNotAvailable when what it
// reserves of the lease is more than is available: an agent may split an
// exit, but each extra order's fee beyond the exit-fee reserve must fit. A
// sale of every unit no other sale reserved, the holding's one complete exit,
// is never refused for its fee: it reserves of the lease at most what is
// available.
func (b *Budget) ReserveSale(id ReservationID, s *SaleReservation, fees FeeSchedule) (Budget, error) {
	if err := b.positive(s.Limit); err != nil {
		return Budget{}, err
	}
	if err := b.nonNegative(s.Fee); err != nil {
		return Budget{}, err
	}
	if s.Units.Sign() <= 0 {
		return Budget{}, fmt.Errorf("%w: a sale of no units", ErrInvalidAmount)
	}
	free := b.FreeUnits(s.Instrument)
	if s.Units.Cmp(free) > 0 {
		return Budget{}, fmt.Errorf("%w: reserving for %s", ErrUnitsNotAvailable, id)
	}
	scheduled, err := b.scheduled(fees, s.Units, s.Limit)
	if err != nil {
		return Budget{}, err
	}
	claim, err := claimed(b.ExitReserve(s.Instrument), s.Units, free)
	if err != nil {
		return Budget{}, err
	}
	own := difference(larger(s.Fee, scheduled), claim)
	if s.Units.Equal(free) {
		own = smaller(own, b.Available())
	}
	res := Reservation{ID: id, Sale: true, Instrument: s.Instrument, Units: s.Units, Limit: s.Limit, Notional: own, Exit: claim, claimed: claim, claimedUnits: s.Units}
	out, err := b.add(&res, own)
	if err != nil {
		return Budget{}, err
	}
	out.setExit(s.Instrument, difference(out.ExitReserve(s.Instrument), claim))
	return out, nil
}

// Release ends the reservation id (D-241, D-249): what a cancelled order left
// once its confirmed fills are booked, what a filled order's price left
// unused, or the whole of an intent that was denied, expired, killed or
// rejected by the broker. It releases what the reservation itself still held,
// and a buy's exit-fee reserve of units it did not buy. A sale gives its units
// back to what can be sold; the exit-fee reserve it claimed and did not spend
// on fees goes back to the holding, whole, while any of its units are unsold
// or a confirmed cancel gave some back (Reservation.Unsold), and is released
// once all of them are sold, as the exit it was reserved for is done; what it
// spent past its sold units' share is what the holding then lacks
// (ExitShortfalls). A release only ever lowers the usage, or leaves it, and
// raises no breach.
func (b *Budget) Release(id ReservationID) (Budget, Released, error) {
	i := b.find(id)
	if i < 0 {
		return Budget{}, Released{}, fmt.Errorf("%w: %s", ErrNoReservation, id)
	}
	out := b.clone()
	r := out.reservations[i]
	released := Released{Notional: r.Notional, Exit: r.Exit, Returned: b.zero(), Units: r.Units}
	if r.Sale && (r.Units.Sign() > 0 || r.Unsold.Sign() > 0) {
		out.addLack(r.Instrument, r.lacks())
		out.returnExit(r.Instrument, r.Exit, &released)
	}
	out.reservations = slices.Delete(out.reservations, i, i+1)
	return out, released, nil
}

// ReleaseUnfilled releases what a confirmed cancel left unfilled of the order
// reservation id is held for (D-249); the rest stays reserved for the fills the
// broker confirmed and has not reported yet, and Release ends it once they are
// booked. For a buy, it releases the unfilled notional, at most what the
// reservation still holds, and the exit-fee reserve of the unfilled units, pro
// rata (shareRounding). For a sale, it gives back the unfilled units, at most
// what it still holds, to the holding (Reservation.Unsold).
//
// Either way it keeps the order's whole reserved fee: a buy's estimated fee,
// in its notional, and a sale's claimed exit-fee reserve and own fee, the
// agent's estimate where it was higher than the schedule's. Nothing is
// recomputed down mid-flight, not even to the fee schedule's fee for the
// units still to be reported, since a minimum fee is not linear: each late
// fill may carry a whole one. Release gives back the rest once every
// confirmed fill is booked. It never raises the usage and raises no breach.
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
	n := smallerQuantity(r.Units, u.Units)
	if r.Sale {
		r.Units = r.Units.Sub(n)
		r.Unsold = r.Unsold.Add(n)
		return out, Released{Notional: b.zero(), Exit: b.zero(), Returned: b.zero(), Units: n}, nil
	}
	if err := b.nonNegative(u.Notional); err != nil {
		return Budget{}, Released{}, err
	}
	exit, err := share(r.Exit, n, r.Units)
	if err != nil {
		return Budget{}, Released{}, err
	}
	released := Released{Notional: smaller(r.Notional, u.Notional), Exit: exit, Returned: b.zero(), Units: n}
	r.Notional = difference(r.Notional, released.Notional)
	r.Exit = difference(r.Exit, exit)
	r.Units = r.Units.Sub(n)
	return out, released, nil
}

// TopUp books capital the offensive sleeve puts back into the fief after an
// approved top-up: it fills the shortfall and returns what was more than the
// shortfall, which stays in the sleeve. It never changes the lease: a lease
// change is D-239's own edge, ChangeLease.
func (b *Budget) TopUp(amount kernel.Money) (Budget, kernel.Money, error) {
	if err := b.positive(amount); err != nil {
		return Budget{}, kernel.Money{}, err
	}
	out := b.clone()
	rest := out.fill(amount)
	return out, rest, nil
}

// ChangeLease replaces the lease with one in the same currency. It fails with
// ErrNotAvailable when the fief already uses more than the new amount, and
// with ErrAboveCeiling when the fief's gains compound and the new amount is
// above their ceiling, the hard number.
//
// Both of the first refusals are decided: a fief has one currency (D-236),
// and a lease is never lowered below what the fief already uses (D-238).
func (b *Budget) ChangeLease(l Lease) (Budget, error) {
	if !l.Currency().Equal(b.lease.Currency()) {
		return Budget{}, &kernel.CurrencyMismatchError{Left: b.lease.Currency(), Right: l.Currency()}
	}
	if b.Used().Amount().Cmp(l.amount.Amount()) > 0 {
		return Budget{}, fmt.Errorf("%w: the fief uses more than the new lease", ErrNotAvailable)
	}
	if ceiling, ok := b.Ceiling(); ok && l.amount.Amount().Cmp(ceiling.Amount()) > 0 {
		return Budget{}, ErrAboveCeiling
	}
	out := b.clone()
	out.lease = l
	return out, nil
}

// Settled says whether the fief holds nothing: no reservation, no cost of
// holdings, no units and no exit-fee reserve. Only then can it close.
func (b *Budget) Settled() bool {
	return len(b.reservations) == 0 && b.cost.IsZero() && len(b.units) == 0 && len(b.exit) == 0
}

// CheckLots compares the budget's cost with the cost of the fief's lots in the
// ledger (ledger.Lot.Cost, their fees being in the budget's shortfall), and
// fails with ErrLotsMismatch when they differ, which a reconciliation treats
// as a mismatch (D-247).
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

// add holds r, unless its ID is taken or what it adds to the usage, uses, is
// more than is available.
func (b *Budget) add(r *Reservation, uses kernel.Money) (Budget, error) {
	if b.find(r.ID) >= 0 {
		return Budget{}, fmt.Errorf("%w: %s", ErrReservationExists, r.ID)
	}
	if uses.Amount().Cmp(b.Available().Amount()) > 0 {
		return Budget{}, fmt.Errorf("%w: reserving for %s", ErrNotAvailable, r.ID)
	}
	out := b.clone()
	out.reservations = append(out.reservations, *r)
	return out, nil
}

// scheduled returns the fee schedule's fee for units at price, rounded up to its
// currency's smallest unit, as a broker charges it. It must be in the lease's
// currency and not negative.
func (b *Budget) scheduled(fees FeeSchedule, units kernel.Quantity, price kernel.Money) (kernel.Money, error) {
	fee, err := fees.Fee(units, price)
	if err != nil {
		return kernel.Money{}, fmt.Errorf("estimating a fee: %w", err)
	}
	if err := b.nonNegative(fee); err != nil {
		return kernel.Money{}, fmt.Errorf("estimating a fee: %w", err)
	}
	return roundedUp(fee)
}

// setExit sets the exit-fee reserve of the holding of in, forgetting one of
// nothing.
func (b *Budget) setExit(in ledger.Instrument, m kernel.Money) {
	if m.IsZero() {
		delete(b.exit, in)
		return
	}
	if b.exit == nil {
		b.exit = map[ledger.Instrument]kernel.Money{}
	}
	b.exit[in] = m
}

// returnExit gives m of exit-fee reserve back to the holding of in and sets
// what it gave back and what it released instead in released: all of it is
// released when the fief holds none of in, as no exit is left to pay for.
func (b *Budget) returnExit(in ledger.Instrument, m kernel.Money, released *Released) {
	if b.units[in].Sign() <= 0 {
		released.Returned, released.Exit = b.zero(), m
		return
	}
	b.setExit(in, sum(b.ExitReserve(in), m))
	released.Returned, released.Exit = m, b.zero()
}

// fill applies amount to the shortfall and returns what is left of it: what
// goes to the offensive sleeve, or for a sale's gain what compound may grow
// the lease by first (gain). A non-positive amount changes nothing and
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
	out.exit = maps.Clone(b.exit)
	out.lack = maps.Clone(b.lack)
	out.booked = maps.Clone(b.booked)
	return out
}

// gain applies a sale's gain: it fills the shortfall first, then, when the
// fief's gains compound, raises the lease by what is left, up to the
// ceiling, and sets in booking what it swept, above the ceiling or all of
// what is left when gains are swept, and what it raised the lease by. Usage
// stays at cost: a gain raises the lease only, never the cost of the
// holdings (D-236, D-237).
func (b *Budget) gain(amount kernel.Money, booking *Booking) {
	rest := b.fill(amount)
	booking.Swept, booking.Compounded = rest, b.zero()
	ceiling, ok := b.Ceiling()
	if !ok || rest.Sign() <= 0 {
		return
	}
	booking.Compounded = smaller(rest, difference(ceiling, b.lease.amount))
	b.lease = Lease{amount: sum(b.lease.amount, booking.Compounded)}
	booking.Swept = difference(rest, booking.Compounded)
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
// currency. A budget never converts: a fief has one currency, and another is
// refused (D-236).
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

// The rounding of a pro rata share of an exit-fee reserve, the one place it
// is rounded (REQ-kernel-decimal-quotient): to sharePlaces decimal places,
// with shareRounding, down toward zero. Only the share is rounded; what is
// left is the reserve less the share, exactly, so the reserve never leaks and
// never goes negative, and what a holding keeps for its other units is never
// less than their share, but for what a sale's is rounded up by (claimed).
const (
	sharePlaces   = 8
	shareRounding = kernel.RoundDown
)

// share returns part's share of total, which is held for whole units: total
// times part over whole, computed exactly and rounded once at the end
// (sharePlaces, shareRounding). No part has no share, and a part of the whole
// or more has all of it, exactly.
func share(total kernel.Money, part, whole kernel.Quantity) (kernel.Money, error) {
	switch {
	case part.Sign() <= 0:
		return kernel.NewMoney(kernel.Decimal{}, total.Currency()), nil
	case part.Cmp(whole) >= 0:
		return total, nil
	}
	d, err := total.Amount().Mul(part.Decimal()).Quo(whole.Decimal(), sharePlaces, shareRounding)
	if err != nil {
		return kernel.Money{}, fmt.Errorf("sharing an exit-fee reserve: %w", err)
	}
	return kernel.NewMoney(d, total.Currency()), nil
}

// claimed returns what a sale of part of the whole units claims of their exit-fee reserve
// total: its share, rounded up to the currency's smallest unit as the fee it pays for is
// (scheduled), and never more than there is. So a sale isn't refused for a fraction of that
// unit, and the last one gets what the others left.
func claimed(total kernel.Money, part, whole kernel.Quantity) (kernel.Money, error) {
	exact, err := share(total, part, whole)
	if err != nil {
		return kernel.Money{}, err
	}
	up, err := roundedUp(exact)
	if err != nil {
		return kernel.Money{}, err
	}
	return smaller(up, total), nil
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

// larger returns the larger of a and b, of one currency.
func larger(a, b kernel.Money) kernel.Money {
	if a.Amount().Cmp(b.Amount()) >= 0 {
		return a
	}
	return b
}
