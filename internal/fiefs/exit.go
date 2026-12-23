package fiefs

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrExitUncovered reports reactivating a fief while one of its holdings lacks
// its exit-fee reserve, and the reactivation neither restores it from what is
// available nor brings a top-up the owner approved (P-12, P-13; not decided).
var ErrExitUncovered = errors.New("a holding lacks its exit-fee reserve")

// ExitShortfall is what one holding's exit-fee reserve lacks, for the
// reactivation screen: the units the fief holds, the exit-fee reserve it holds
// for them, its own and what its sales claimed of it (Reserve), and what that
// lacks (Lacks). A holding lacks some once a sale's fills spent more of its
// claimed reserve on fees than the share of the units they sold, while some of
// the sale's units stay unsold: those units no longer have the reserve their
// buys gave them, estimated at the buys' limits.
type ExitShortfall struct {
	Instrument ledger.Instrument
	Units      kernel.Quantity
	Reserve    kernel.Money
	Lacks      kernel.Money
}

// ExitShortfalls returns every holding whose exit-fee reserve lacks some, by
// ISIN, and none when every holding's is whole: what released sales left it
// lacking, less the pro rata share of the units sold since, and what each sale
// still reserved has spent past its sold units' share so far. Nothing is
// estimated again: the reserve is the one each buy estimated at its limit.
//
// It is information only, for a fief's page while the fief is active: it never
// feeds a decision, and no gate or policy reads it.
func (b *Budget) ExitShortfalls() []ExitShortfall {
	var out []ExitShortfall
	for in, units := range b.units {
		s := ExitShortfall{Instrument: in, Units: units, Reserve: b.ExitReserve(in), Lacks: b.lacking(in)}
		for i := range b.reservations {
			if r := &b.reservations[i]; r.Sale && r.Instrument == in {
				s.Reserve = sum(s.Reserve, r.Exit)
				s.Lacks = sum(s.Lacks, r.lacks())
			}
		}
		if s.Lacks.Sign() > 0 {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(x, y ExitShortfall) int {
		return cmp.Compare(x.Instrument.ISIN.String(), y.Instrument.ISIN.String())
	})
	return out
}

// RestoreExitReserve gives every holding what its exit-fee reserve lacks
// (ExitShortfalls) from what is available, and returns what it gave. It
// restores settled books only: it fails with ErrNotSettled while a
// reservation is open, as a reactivation does (Fief.ReapproveWith), and with
// ErrNotAvailable when what the holdings lack is more than is available: it
// never takes the usage past the lease, and never tops up on its own. Only an
// explicit step calls it: a reactivation the owner approves with it.
func (b *Budget) RestoreExitReserve() (Budget, kernel.Money, error) {
	if len(b.reservations) > 0 {
		return Budget{}, kernel.Money{}, fmt.Errorf("%w: a reservation is still open", ErrNotSettled)
	}
	total := b.zero()
	for _, m := range b.lack {
		total = sum(total, m)
	}
	if total.Amount().Cmp(b.Available().Amount()) > 0 {
		return Budget{}, kernel.Money{}, fmt.Errorf("%w: restoring the exit-fee reserve", ErrNotAvailable)
	}
	out := b.clone()
	for in, m := range b.lack {
		out.setExit(in, sum(out.ExitReserve(in), m))
	}
	out.lack = nil
	return out, total, nil
}

// lacks returns what the sale r has spent of the exit-fee reserve it claimed
// past the share of the units it sold: the reserve its unsold units lack.
func (r *Reservation) lacks() kernel.Money {
	spent := difference(r.claimed, r.Exit)
	sold := fewer(r.claimedUnits, r.Units.Add(r.Unsold))
	due, err := share(r.claimed, sold, r.claimedUnits)
	if err != nil {
		// share divides only by the units claimed, never none here.
		return spent
	}
	return difference(spent, due)
}

// lacking returns what the holding of in lacks of its exit-fee reserve since
// released sales left it lacking.
func (b *Budget) lacking(in ledger.Instrument) kernel.Money {
	if m, ok := b.lack[in]; ok {
		return m
	}
	return b.zero()
}

// addLack records that the holding of in lacks m more of its exit-fee
// reserve, as the sale r it was claimed for is released with units unsold.
func (b *Budget) addLack(in ledger.Instrument, m kernel.Money) {
	if m.Sign() <= 0 || b.units[in].Sign() <= 0 {
		return
	}
	if b.lack == nil {
		b.lack = map[ledger.Instrument]kernel.Money{}
	}
	b.lack[in] = sum(b.lacking(in), m)
}

// cutLack takes the share of sold units, of the units of in the fief holds,
// from what the holding lacks, rounded once, down (shareRounding), so what
// its other units lack is never understated.
func (b *Budget) cutLack(in ledger.Instrument, sold kernel.Quantity) error {
	if b.lacking(in).IsZero() {
		return nil
	}
	cut, err := share(b.lacking(in), sold, b.units[in])
	if err != nil {
		return err
	}
	if left := difference(b.lacking(in), cut); !left.IsZero() {
		b.lack[in] = left
	} else {
		delete(b.lack, in)
	}
	return nil
}
