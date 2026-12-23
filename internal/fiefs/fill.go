package fiefs

import (
	"errors"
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
	// BreachPastLease: after the fill, the fief's usage passes its lease; or a
	// release of a sale (Released) raised it past the lease, as the units that
	// were to pay for the fee its fills paid are no longer sold.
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
// sale swept to the offensive sleeve, and every breach it raised, the
// caller's first. Repeated says the fill's ID was already booked, so nothing
// changed and nothing was raised.
type Booking struct {
	Swept    kernel.Money
	Breaches []Breach
	Repeated bool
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
// gives up the units and lots it held and the part of the proceeds they
// brought, and the excess stays unattributed, as the fief never holds fewer
// than none (no shorts, P-11 (d)); the account's ledger books the whole fill,
// outside this package. A fill whose ID is already booked changes nothing and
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
	booking := Booking{Breaches: slices.Clone(s.Breaches)}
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

// attributedPlaces is how many decimal places the part of a sale's proceeds
// that the fief's own units brought keeps, rounded down, so the fief is never
// credited more than its units brought.
const attributedPlaces = 8

// attributed checks the sale (checkSale) and returns its units that are the
// fief's, at most what it holds, and the part of the proceeds they brought:
// all of them, unless the sale sold more than the fief holds.
func (b *Budget) attributed(s *Sale) (kernel.Quantity, kernel.Money, error) {
	if err := b.checkSale(s); err != nil {
		return kernel.Quantity{}, kernel.Money{}, err
	}
	held := b.units[s.Instrument]
	if s.Units.Cmp(held) <= 0 {
		return s.Units, s.Proceeds, nil
	}
	part, err := s.Proceeds.Amount().Mul(held.Decimal()).Quo(s.Units.Decimal(), attributedPlaces, kernel.RoundDown)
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
