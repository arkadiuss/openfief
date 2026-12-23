package fiefs

import (
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Breach is why a booked fill breached the fief's lease or disagreed with
// what the fief and its order recorded. A fill is the broker's fact: it is
// booked whatever it is, and a breach suspends an active fief for the cause
// Breach.Cause names (P-24; not decided). Breaches are judged on fills, and on
// a cancel's confirmation of more units than its order had; a release never
// raises one.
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
	// BreachPastHoldings: a sale's fill is for more units than the fief
	// holds. The fief gives up only what it held; it never holds fewer than
	// none (no shorts, P-11 (d)).
	BreachPastHoldings Breach = "past_holdings"
)

// Breaches returns every breach.
func Breaches() []Breach {
	return []Breach{BreachPastLimit, BreachPastOrder, BreachPastReservation, BreachPastLease, BreachPastHoldings}
}

// Cause returns the cause of the suspension the breach calls for: a lease
// breach for past_lease and past_reservation, which the fief's own budget
// finds, and a reconciliation mismatch for past_limit, past_order and
// past_holdings, where the broker's report disagrees with the intent, the
// order or the fief's holdings.
func (b Breach) Cause() Suspension {
	switch b {
	case BreachPastLease, BreachPastReservation:
		return SuspensionLeaseBreach
	case BreachPastLimit, BreachPastOrder, BreachPastHoldings:
		return SuspensionReconciliation
	}
	return SuspensionReconciliation
}

// SuspensionFor returns the cause of the suspension that breaches, raised
// together by one booking, call for, and false when there is none. When they
// call for both causes, the reconciliation mismatch takes precedence over the
// lease breach: it says the fief's own records disagree with the broker's, so
// its usage cannot be trusted until the reconciler has looked, and it must not
// read as a breach the owner can clear with a top-up. The lease breaches stay
// in the booking's Breaches.
func SuspensionFor(breaches []Breach) (Suspension, bool) {
	if len(breaches) == 0 {
		return "", false
	}
	for _, b := range breaches {
		if b.Cause() == SuspensionReconciliation {
			return SuspensionReconciliation, true
		}
	}
	return SuspensionLeaseBreach, true
}

// ErrInvalidFill reports a fill without the broker's execution ID, which is
// what makes booking it twice impossible.
var ErrInvalidFill = errors.New("invalid fill")

// FillID is the broker's execution ID of one fill. A fill is booked once: a
// fill whose ID is already booked changes nothing.
type FillID string

// Purchase is one fill of a buy: the units of the instrument it bought, their
// cost, which becomes the cost of their lot, and the fee.
type Purchase struct {
	// ID is the broker's execution ID.
	ID         FillID
	Instrument ledger.Instrument
	Units      kernel.Quantity
	Cost       kernel.Money
	Fee        kernel.Money
	// Breaches are what the caller already found wrong with the fill, such
	// as BreachPastLimit or BreachPastOrder. They are booked with it.
	Breaches []Breach
}

// Sale is one fill of a sale: the units of the instrument it sold, the cost
// of the lots it consumed (FIFO, ledger.ConsumeFIFO, which consumes no more
// than the fief's lots hold), the gross proceeds and the fee. A fill is one
// record, booked at once: its fee and its proceeds are never two steps.
type Sale struct {
	// ID is the broker's execution ID.
	ID         FillID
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
// sale swept to the offensive sleeve, what of a sale past the fief's holdings
// is not the fief's (Unattributed), and every breach it raised, the caller's
// first. Repeated says the fill's ID was already booked, so nothing changed
// and nothing was raised.
type Booking struct {
	Swept        kernel.Money
	Unattributed Unattributed
	Breaches     []Breach
	Repeated     bool
}

// Unattributed is what of a sale's fill is not the fief's when it sold more
// units than the fief held (BreachPastHoldings): the units past its holdings
// and the proceeds the fief's share leaves, exactly the broker's proceeds less
// the fief's share, so the share and Proceeds add up to the broker's fill to
// the last digit. The fill's whole fee stays with the fief. Both are zero for
// any other fill.
type Unattributed struct {
	Units    kernel.Quantity
	Proceeds kernel.Money
}

// Breached says whether the fill breached the lease.
func (b *Booking) Breached() bool { return len(b.Breaches) > 0 }

// Commit books one fill of the buy id reserved for (P-25): its cost and fee
// move from the reservation to the cost of the fief's holdings and to its
// shortfall, and its units join the holdings. What the reservation still
// holds stays reserved until Release. A fill whose cost and fee are more than
// the reservation still holds is booked all the same, its reservation emptied,
// with BreachPastReservation, and with BreachPastLease if the usage then
// passes the lease. A fill whose ID is already booked changes nothing and
// comes back Repeated. It fails only for a fill it cannot book: one without
// its ID, an unknown or sale reservation, no units, a cost that is not
// positive, a negative fee or another currency.
func (b *Budget) Commit(id ReservationID, p *Purchase) (Budget, Booking, error) {
	if b.repeated(p.ID) {
		return b.clone(), Booking{Swept: b.zero(), Repeated: true}, nil
	}
	i, err := b.reserved(id, false, ledger.Instrument{})
	if err != nil {
		return Budget{}, Booking{}, err
	}
	if err := checkID(p.ID); err != nil {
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
	out.markBooked(p.ID)
	out.checkLease(&booking)
	return out, booking, nil
}

// Sell books one fill of the sale id reserved for, following P-12: the cost
// of the lots it consumed leaves the holdings' cost, its units leave the
// holdings and the reservation, and its net proceeds, what it brought less
// the lots' cost, fill the shortfall first, with whatever passes the lease
// swept to the offensive sleeve and returned; a net loss adds to the
// shortfall. So a gain never adds buying power above the lease.
//
// The fill is one record, and its fee nets against its own proceeds. The
// sale's reserved fee covers the fee: the part it covers stays with the
// reservation, as paid (Reservation.FeePaid), so the units the sale still
// sells at its limit go on paying for it, and the fill's net gain, or a later
// fill's, wins it back. Any excess over the reserved fee nets against the
// fill's own proceeds. A lease breach is judged on what the fill does to the
// usage once all of that is booked, never on a step in between, so a partial
// fill whose fee is more than its own proceeds does not breach a lease the
// reservation covered. What the fills' gains have not won back of the paid fee
// joins the shortfall when the reservation is released.
//
// A fill of more units than the reservation still held, or whose fee passes
// the reserved fee and its own proceeds, is booked with BreachPastReservation,
// and one that leaves the usage past the lease with BreachPastLease. A fill of
// more units than the fief holds is booked with BreachPastHoldings: the fief
// gives up the units and lots it held and their pro rata share of the
// proceeds (attributed), and keeps the whole fee; the rest of the units and
// proceeds is returned, exactly, as the booking's Unattributed, as the fief
// never holds fewer than none (no shorts, P-11 (d)); the account's ledger
// books the whole fill, outside this package. A fill whose ID is already booked changes nothing and
// comes back Repeated. It fails only for a sale it cannot book: one without
// its ID, an unknown, buy or other instrument's reservation, no units, more
// lots' cost than the holdings carry, a negative amount or another currency.
func (b *Budget) Sell(id ReservationID, s *Sale) (Budget, Booking, error) {
	if b.repeated(s.ID) {
		return b.clone(), Booking{Swept: b.zero(), Repeated: true}, nil
	}
	i, err := b.reserved(id, true, s.Instrument)
	if err != nil {
		return Budget{}, Booking{}, err
	}
	sold, proceeds, err := b.attributed(s)
	if err != nil {
		return Budget{}, Booking{}, err
	}
	booking := Booking{
		Breaches:     slices.Clone(s.Breaches),
		Unattributed: Unattributed{Units: s.Units.Sub(sold), Proceeds: kernel.NewMoney(s.Proceeds.Amount().Sub(proceeds.Amount()), b.lease.Currency())},
	}
	if sold.Cmp(s.Units) < 0 {
		booking.Breaches = append(booking.Breaches, BreachPastHoldings)
	}
	out := b.clone()
	r := &out.reservations[i]
	covered := smaller(s.Fee, r.Notional)
	excess := difference(s.Fee, covered)
	if s.Units.Cmp(r.Units) > 0 || excess.Amount().Cmp(proceeds.Amount()) > 0 {
		booking.Breaches = append(booking.Breaches, BreachPastReservation)
	}
	r.Units = fewer(r.Units, s.Units)
	r.Notional = difference(r.Notional, covered)
	r.FeePaid = sum(r.FeePaid, covered)
	out.cost = difference(out.cost, s.LotsCost)
	out.addUnits(s.Instrument, sold.Neg())
	net := kernel.NewMoney(proceeds.Amount().Sub(s.LotsCost.Amount()).Sub(excess.Amount()), b.lease.Currency())
	if net.Sign() < 0 {
		out.shortfall = sum(out.shortfall, net.Neg())
	} else {
		won := smaller(r.FeePaid, net)
		r.FeePaid = difference(r.FeePaid, won)
		net = difference(net, won)
	}
	booking.Swept = out.fill(net)
	out.markBooked(s.ID)
	out.checkLease(&booking)
	return out, booking, nil
}

// checkSale checks what Sell cannot book.
func (b *Budget) checkSale(s *Sale) error {
	if err := checkID(s.ID); err != nil {
		return err
	}
	if err := b.nonNegative(s.LotsCost, s.Proceeds, s.Fee); err != nil {
		return err
	}
	switch {
	case s.Units.Sign() <= 0:
		return fmt.Errorf("%w: a sale of no units", ErrInvalidAmount)
	case s.LotsCost.Amount().Cmp(b.cost.Amount()) > 0:
		return fmt.Errorf("%w: a sale of more cost than the holdings carry", ErrInvalidAmount)
	}
	return nil
}

// The rounding of the fief's share of a sale past its holdings, the one place
// the share is rounded (REQ-kernel-decimal-quotient): to attributedPlaces
// decimal places, with attributedRounding, down toward zero, so the fief is
// never credited more than its units brought. The remainder is not rounded:
// it is the broker's proceeds less the share, exactly.
const (
	attributedPlaces   = 8
	attributedRounding = kernel.RoundDown
)

// attributed checks the sale (checkSale) and returns its units that are the
// fief's, at most what it holds, and the part of the proceeds they brought:
// all of them, unless the sale sold more than the fief holds, when it is the
// pro rata share, proceeds times held over sold, computed exactly and rounded
// once at the end.
func (b *Budget) attributed(s *Sale) (kernel.Quantity, kernel.Money, error) {
	if err := b.checkSale(s); err != nil {
		return kernel.Quantity{}, kernel.Money{}, err
	}
	held := b.units[s.Instrument]
	if s.Units.Cmp(held) <= 0 {
		return s.Units, s.Proceeds, nil
	}
	part, err := s.Proceeds.Amount().Mul(held.Decimal()).Quo(s.Units.Decimal(), attributedPlaces, attributedRounding)
	if err != nil {
		return kernel.Quantity{}, kernel.Money{}, fmt.Errorf("attributing a sale: %w", err)
	}
	return held, kernel.NewMoney(part, s.Proceeds.Currency()), nil
}

// checkID fails with ErrInvalidFill for a fill without its execution ID.
func checkID(id FillID) error {
	if id == "" {
		return fmt.Errorf("%w: a fill needs the broker's execution ID", ErrInvalidFill)
	}
	return nil
}

// repeated says whether the fill id is already booked.
func (b *Budget) repeated(id FillID) bool { return id != "" && b.booked[id] }

// markBooked records that the fill id is booked.
func (b *Budget) markBooked(id FillID) {
	if b.booked == nil {
		b.booked = map[FillID]bool{}
	}
	b.booked[id] = true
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
