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

// SellAllRequest is the owner's own confirmation of a sell-all (glossary:
// Sell-all): a separate step from a kill, which freezes and sells nothing.
// Nothing triggers a sell-all on its own: a drawdown only asks for an
// attention item (D-130) that offers one (DrawdownCheck.RaiseSellAll; D-245,
// D-246).
type SellAllRequest struct {
	// ID names this sell-all; each sale's reservation is ID/ISIN, or
	// ID/ISIN/symbol for a further holding of the same ISIN under another
	// symbol.
	ID string
	// Approval is the owner's passkey approval of this sell-all alone.
	Approval Approval
	// BelowPercent is how far below its latest quote each order's limit price
	// is, in percent, above 0 and under 100 (SalePrice). The dialog starts at
	// DefaultSalePercent; zero is refused, not defaulted (D-266).
	BelowPercent kernel.Decimal
	// Quotes is the latest quote of each holding that has one.
	Quotes map[ledger.Instrument]Quote
	// Confirmed is, for a holding with no quote that prices it alone, the limit price the owner was shown and explicitly confirmed,
	// used as it is, with nothing taken off. It is never filled in for them.
	Confirmed map[ledger.Instrument]kernel.Money
}

// Exit is one sale a sell-all reserved: a complete exit of one holding,
// every unit no other sale reserved, at its limit price (D-266). The execution
// context makes a sale intent of it (execution.SellAll).
type Exit struct {
	Reservation ReservationID
	Instrument  ledger.Instrument
	Units       kernel.Quantity
	Limit       kernel.Money
}

// Unpriced is a holding a sell-all left unsold for want of a price, for the
// owner to price: its units no other sale reserved.
type Unpriced struct {
	Instrument ledger.Instrument
	Units      kernel.Quantity
}

// SellAll reserves, on the owner's confirmation r, a sale of every holding of
// a suspended or revoked fief, each priced r.BelowPercent below its latest
// quote, or at the price the owner confirmed for want of one: whole, the holding's complete exit of every
// unit no other sale reserved, each paying its fee from the holding's
// round-trip exit-fee reserve first and never refused for it
// (Budget.ReserveSale). It returns the exits, by ISIN, for the execution
// context to make sale intents of. A holding whose units are all reserved for
// another sale has none.
//
// A holding with neither a quote that prices it nor a price the owner confirmed
// doesn't hold back the rest: it is returned as unpriced, also by ISIN, with
// nothing reserved, for the owner to price in a sell-all of its own (D-271).
//
// It fails with ErrApprovalNeeded without the owner's approval, with
// ErrInvalidFief without an ID, with ErrNotActive in any other state or once
// a revoked fief handed its holdings over, and with ErrInvalidAmount for a
// percentage out of range or a confirmed price beside a quote; a refused sell-all reserves nothing. It is the one way a suspended or revoked fief sells, and
// it never runs on its own.
func (f *Fief) SellAll(r *SellAllRequest, fees FeeSchedule) (Fief, []Exit, []Unpriced, error) {
	if err := f.canSellAll(r); err != nil {
		return Fief{}, nil, nil, err
	}
	next := *f
	next.Budget = f.Budget.clone()
	var exits []Exit
	var unpriced []Unpriced
	for _, in := range f.Budget.instruments() {
		free := next.Budget.FreeUnits(in)
		if free.Sign() <= 0 {
			continue
		}
		limit, err := r.limitFor(in, f.Budget.Lease().Currency())
		if errors.Is(err, ErrNoQuote) {
			unpriced = append(unpriced, Unpriced{Instrument: in, Units: free})
			continue
		}
		if err != nil {
			return Fief{}, nil, nil, err
		}
		id := r.reservationFor(in, exits)
		budget, err := next.Budget.ReserveSale(id, &SaleReservation{Instrument: in, Units: free, Limit: limit, Fee: next.Budget.zero()}, fees)
		if err != nil {
			return Fief{}, nil, nil, err
		}
		next.Budget = budget
		exits = append(exits, Exit{Reservation: id, Instrument: in, Units: free, Limit: limit})
	}
	return next, exits, unpriced, nil
}

// instruments returns every instrument the fief holds any of, by ISIN and
// symbol.
func (b *Budget) instruments() []ledger.Instrument { return sortedInstruments(b.units) }

// sortedInstruments returns the instruments of units, by ISIN and symbol.
func sortedInstruments(units map[ledger.Instrument]kernel.Quantity) []ledger.Instrument {
	return slices.SortedFunc(maps.Keys(units), func(x, y ledger.Instrument) int {
		return cmp.Or(cmp.Compare(x.ISIN.String(), y.ISIN.String()), cmp.Compare(x.Symbol, y.Symbol))
	})
}

// reservationFor returns the ID of the reservation of in's sale, given the
// exits before it, in order: one ISIN held under two symbols is two holdings,
// and each sale needs an ID of its own.
func (r *SellAllRequest) reservationFor(in ledger.Instrument, before []Exit) ReservationID {
	id := r.ID + "/" + in.ISIN.String()
	if n := len(before); n > 0 && before[n-1].Instrument.ISIN.Equal(in.ISIN) {
		id += "/" + in.Symbol
	}
	return ReservationID(id)
}

// canSellAll fails unless r carries the owner's approval, an ID and a percentage a sale takes, and
// the fief can sell all (CanSellAll).
func (f *Fief) canSellAll(r *SellAllRequest) error {
	switch {
	case r.Approval == "":
		return fmt.Errorf("%w: a sell-all", ErrApprovalNeeded)
	case r.ID == "":
		return fmt.Errorf("%w: a sell-all needs an ID", ErrInvalidFief)
	}
	if err := f.CanSellAll(); err != nil {
		return err
	}
	return CheckSalePercent(r.BelowPercent)
}

// CanSellAll fails with ErrNotActive unless the fief is suspended, or revoked with its holdings
// not handed over.
func (f *Fief) CanSellAll() error {
	if (f.State != StateSuspended && f.State != StateRevoked) || !f.HandedOverAt.IsZero() {
		return fmt.Errorf("%w: a sell-all is for a suspended or revoked fief, not %s", ErrNotActive, f.State)
	}
	return nil
}
