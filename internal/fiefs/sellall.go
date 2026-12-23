package fiefs

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// SellAllRequest is the owner's own confirmation of a sell-all (glossary:
// Sell-all): a separate step from a kill, which freezes and sells nothing.
// Nothing triggers a sell-all on its own: a drawdown only asks for an
// attention item (D-130) that offers one (DrawdownCheck.RaiseSellAll; D-245,
// D-246).
type SellAllRequest struct {
	// ID names this sell-all; each sale's reservation is ID/ISIN.
	ID string
	// Approval is the owner's passkey approval of this sell-all alone.
	Approval Approval
	// Limits is the limit price of each holding's sale, which the caller
	// sets: every order is a limit order (D-242). A holding without one
	// is refused.
	Limits map[ledger.Instrument]kernel.Money
}

// Exit is one sale a sell-all reserved: a complete exit of one holding,
// every unit no other sale reserved, at its limit price. The execution
// context makes a sale intent of it (execution.SellAll).
type Exit struct {
	Reservation ReservationID
	Instrument  ledger.Instrument
	Units       kernel.Quantity
	Limit       kernel.Money
}

// SellAll reserves, on the owner's confirmation r, a sale of every holding of
// a suspended or revoked fief: whole, the holding's complete exit of every
// unit no other sale reserved, each paying its fee from the holding's
// round-trip exit-fee reserve first and never refused for it
// (Budget.ReserveSale). It returns the exits, by ISIN, for the execution
// context to make sale intents of. A holding whose units are all reserved for
// another sale has none.
//
// It fails with ErrApprovalNeeded without the owner's approval, with
// ErrInvalidFief without an ID, with ErrNotActive in any other state or once
// a revoked fief handed its holdings over, and with
// ErrInvalidAmount for a holding with no limit price; a refused sell-all
// reserves nothing. It is the one way a suspended or revoked fief sells, and
// it never runs on its own.
func (f *Fief) SellAll(r *SellAllRequest, fees FeeSchedule) (Fief, []Exit, error) {
	if err := f.canSellAll(r); err != nil {
		return Fief{}, nil, err
	}
	held := make([]ledger.Instrument, 0, len(f.Budget.units))
	for in := range f.Budget.units {
		held = append(held, in)
	}
	slices.SortFunc(held, func(x, y ledger.Instrument) int { return cmp.Compare(x.ISIN.String(), y.ISIN.String()) })
	next := *f
	next.Budget = f.Budget.clone()
	exits := make([]Exit, 0, len(held))
	for _, in := range held {
		free := next.Budget.freeUnits(in)
		if free.Sign() <= 0 {
			continue
		}
		limit, ok := r.Limits[in]
		if !ok {
			return Fief{}, nil, fmt.Errorf("%w: a holding has no limit price", ErrInvalidAmount)
		}
		id := ReservationID(r.ID + "/" + in.ISIN.String())
		budget, err := next.Budget.ReserveSale(id, &SaleReservation{Instrument: in, Units: free, Limit: limit, Fee: next.Budget.zero()}, fees)
		if err != nil {
			return Fief{}, nil, err
		}
		next.Budget = budget
		exits = append(exits, Exit{Reservation: id, Instrument: in, Units: free, Limit: limit})
	}
	return next, exits, nil
}

// canSellAll fails unless r carries the owner's approval and an ID, and the
// fief is suspended, or revoked with its holdings not handed over.
func (f *Fief) canSellAll(r *SellAllRequest) error {
	switch {
	case r.Approval == "":
		return fmt.Errorf("%w: a sell-all", ErrApprovalNeeded)
	case r.ID == "":
		return fmt.Errorf("%w: a sell-all needs an ID", ErrInvalidFief)
	case (f.State != StateSuspended && f.State != StateRevoked) || !f.HandedOverAt.IsZero():
		return fmt.Errorf("%w: a sell-all is for a suspended or revoked fief, not %s", ErrNotActive, f.State)
	}
	return nil
}
