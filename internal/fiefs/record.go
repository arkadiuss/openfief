package fiefs

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrInvalidRecord reports a BudgetRecord that no budget has, as a damaged or
// hand-edited row would make: the fief it is of can't be worked on.
var ErrInvalidRecord = errors.New("invalid budget record")

// BudgetRecord is all of a budget, for a store to keep and RestoreBudget to
// read back (D-241). Every amount is in the lease's currency.
type BudgetRecord struct {
	Lease   kernel.Money
	Gains   Gains
	Ceiling kernel.Money
	// Cost and Shortfall are the parts of the usage kept as one number each;
	// the others are the reservations' and the holdings'.
	Cost      kernel.Money
	Shortfall kernel.Money
	// Reservations are the open ones, in the order they were made.
	Reservations []ReservationRecord
	// Holdings are by ISIN, then symbol.
	Holdings []HoldingRecord
	// Booked has the execution ID of every fill booked, sorted.
	Booked []FillID
}

// ReservationRecord is an open reservation, with the exit-fee reserve a sale
// claimed when it was made and the units it claimed it for, both zero for a
// buy.
type ReservationRecord struct {
	Reservation

	Claimed      kernel.Money
	ClaimedUnits kernel.Quantity
}

// HoldingRecord is what a budget keeps of one holding: its units, the exit-fee
// reserve of those no sale claimed, and what that reserve lacks
// (Budget.ExitShortfalls).
type HoldingRecord struct {
	Instrument ledger.Instrument
	Units      kernel.Quantity
	Exit       kernel.Money
	Lacks      kernel.Money
}

// Record returns all of b.
func (b *Budget) Record() BudgetRecord {
	out := BudgetRecord{
		Lease: b.lease.amount, Gains: b.gains, Ceiling: b.ceiling, Cost: b.cost, Shortfall: b.shortfall,
		Booked: slices.Sorted(maps.Keys(b.booked)),
	}
	for i := range b.reservations {
		r := ReservationRecord{Reservation: b.reservations[i], Claimed: b.zero(), ClaimedUnits: b.reservations[i].claimedUnits}
		if r.Sale {
			r.Claimed = b.reservations[i].claimed
		}
		out.Reservations = append(out.Reservations, r)
	}
	for in, units := range b.units {
		out.Holdings = append(out.Holdings, HoldingRecord{Instrument: in, Units: units, Exit: b.ExitReserve(in), Lacks: b.lacking(in)})
	}
	slices.SortFunc(out.Holdings, func(x, y HoldingRecord) int {
		return cmp.Compare(x.Instrument.String(), y.Instrument.String())
	})
	return out
}

// RestoreBudget returns the budget r is the Record of. It fails with
// ErrInvalidRecord, or a *kernel.CurrencyMismatchError, for a record no
// budget has: no lease, a negative amount, a holding of no units, or a
// reservation, a holding or a booked fill that is there twice.
func RestoreBudget(r *BudgetRecord) (Budget, error) {
	lease, err := NewLease(r.Lease)
	if err != nil {
		return Budget{}, fmt.Errorf("%w: %w", ErrInvalidRecord, err)
	}
	b := NewBudget(lease)
	if err := b.recorded(r.Cost, r.Shortfall); err != nil {
		return Budget{}, err
	}
	b.gains, b.ceiling, b.cost, b.shortfall = r.Gains, r.Ceiling, r.Cost, r.Shortfall
	for i := range r.Reservations {
		if err := b.restoreReservation(&r.Reservations[i]); err != nil {
			return Budget{}, err
		}
	}
	for i := range r.Holdings {
		if err := b.restoreHolding(&r.Holdings[i]); err != nil {
			return Budget{}, err
		}
	}
	for _, id := range r.Booked {
		if id == "" || b.booked[id] {
			return Budget{}, fmt.Errorf("%w: a booked fill with no ID or there twice", ErrInvalidRecord)
		}
		b.markBooked(id)
	}
	return b, nil
}

// restoreReservation adds the open reservation r to b.
func (b *Budget) restoreReservation(r *ReservationRecord) error {
	if r.ID == "" || b.find(r.ID) >= 0 {
		return fmt.Errorf("%w: a reservation with no ID or there twice", ErrInvalidRecord)
	}
	if err := b.recorded(r.Limit, r.Notional, r.Exit, r.Claimed); err != nil {
		return err
	}
	if r.Units.Sign() < 0 || r.Unsold.Sign() < 0 || r.ClaimedUnits.Sign() < 0 {
		return fmt.Errorf("%w: a reservation of negative units", ErrInvalidRecord)
	}
	res := r.Reservation
	if r.Sale {
		res.claimed, res.claimedUnits = r.Claimed, r.ClaimedUnits
	}
	b.reservations = append(b.reservations, res)
	return nil
}

// restoreHolding adds the holding h to b.
func (b *Budget) restoreHolding(h *HoldingRecord) error {
	if _, twice := b.units[h.Instrument]; twice || h.Units.Sign() <= 0 {
		return fmt.Errorf("%w: a holding of no units or there twice", ErrInvalidRecord)
	}
	if err := b.recorded(h.Exit, h.Lacks); err != nil {
		return err
	}
	b.addUnits(h.Instrument, h.Units)
	b.setExit(h.Instrument, h.Exit)
	b.addLack(h.Instrument, h.Lacks)
	return nil
}

// recorded checks that a record's amounts are ones a budget has.
func (b *Budget) recorded(amounts ...kernel.Money) error {
	if err := b.nonNegative(amounts...); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidRecord, err)
	}
	return nil
}
