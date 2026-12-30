package fiefs

import (
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Breach is the kind of a breach: why a booked fill breached the fief's lease
// or disagreed with what the fief, its order or its fee schedule recorded. A
// fill is the broker's fact: it is booked whatever it is, and a breach
// suspends an active fief for the cause Breach.Cause names (D-239,
// D-247). Breaches are judged on fills, on a cancel's confirmation of
// more units than its order had, and on an order's fees as it is settled
// (Fief.SettleFees); a release never raises one.
//
// The kinds are a closed set: Cause switches over every one of them with no
// default, so the exhaustive linter fails the build of a kind added without a
// cause, and the fief refuses a kind outside the set (Breach.Valid).
type Breach string

// The breaches, a closed set.
const (
	// BreachPastLimit: the fill is priced past its intent's limit, a buy above
	// it or a sale below it. The execution context finds it.
	BreachPastLimit Breach = "past_limit"
	// BreachPastOrder: the fill is for more units than its order had left.
	// The execution context finds it.
	BreachPastOrder Breach = "past_order"
	// BreachPastReservation: a fill is for more units than its reservation
	// still held, whatever they cost, or took more than its reservation held
	// for it, judged on its net effect, by something other than fees the fee
	// schedule explains, such as a buy's cost past its limit.
	BreachPastReservation Breach = "past_reservation"
	// BreachFeePastReservation: a fill took more than its reservation held
	// for it by its order's fees alone, each of which the fee schedule
	// explains, as when a broker charges its minimum fee on each part of an
	// order while the reservation holds one. It is no fault of the fief's nor
	// of the broker's: it is booked, suspends nothing, and an attention item
	// tells the owner (D-247). feeBreaches has its bound.
	BreachFeePastReservation Breach = "fee_past_reservation"
	// BreachPastLease: the fill took the fief's usage past its lease, or
	// further past it, by more than BreachFeePastReservation allows.
	BreachPastLease Breach = "past_lease"
	// BreachPastHoldings: a sale's fill is for more units than the fief
	// holds. The fief gives up only what it held; it never holds fewer than
	// none (no shorts, D-242).
	BreachPastHoldings Breach = "past_holdings"
	// BreachPastFeeSchedule: a fill's fee, a buy's or a sale's, takes its
	// order's fees beyond what the fee schedule explains (feeBreaches),
	// whether or not its reservation covered it: the agent names the fee it
	// expects, so a large estimate must not hide what the broker charged.
	// The table is stale, or the charge is wrong.
	BreachPastFeeSchedule Breach = "past_fee_schedule"
	// BreachFeeNotChecked: a fill took more than its reservation held for it,
	// and the fee schedule, which would say whose that is, could not be read.
	// The fill is booked with the broker's fee, unchecked (D-247). What even
	// its whole fee doesn't explain is BreachPastReservation besides. A buy's
	// fill raises it too when the exit-fee reserve of units its reservation
	// didn't hold could not be estimated for the same reason
	// (Budget.unreservedExit).
	BreachFeeNotChecked Breach = "fee_not_checked"
	// BreachPastFeeRule stands for BreachPastFeeSchedule and BreachFeeNotChecked where the
	// schedule is a rule the owner set (OwnersRule): the fee their import reports is more
	// than the rule explains. The rule is likely off, so the fee is booked, suspends
	// nothing, and an attention item tells the owner to check the rule (D-291).
	BreachPastFeeRule Breach = "past_fee_rule"
)

// Breaches returns every breach.
func Breaches() []Breach {
	return []Breach{BreachPastLimit, BreachPastOrder, BreachPastReservation, BreachFeePastReservation, BreachPastLease, BreachPastHoldings, BreachPastFeeSchedule, BreachFeeNotChecked, BreachPastFeeRule}
}

// Valid says whether b is one of the breaches.
func (b Breach) Valid() bool { return slices.Contains(Breaches(), b) }

// Cause returns the cause of the suspension the breach calls for: a lease
// breach for past_lease and past_reservation, which the fief's own budget
// finds and the agent's spending causes, and a reconciliation mismatch for
// past_limit, past_order, past_holdings and past_fee_schedule, where the
// broker's report disagrees with the intent, the order, the fief's holdings or
// the fee schedule, and fee_not_checked, where it may. fee_past_reservation and
// past_fee_rule call for none, "": the fief stays as it is (D-247, D-291). A string outside the set
// has none either: the fief refuses one, and stored data goes through StoredCause.
func (b Breach) Cause() Suspension {
	switch b {
	case BreachPastLease, BreachPastReservation:
		return SuspensionLeaseBreach
	case BreachPastLimit, BreachPastOrder, BreachPastHoldings, BreachPastFeeSchedule, BreachFeeNotChecked:
		return SuspensionReconciliation
	case BreachFeePastReservation, BreachPastFeeRule:
		return ""
	}
	return ""
}

// StoredCause returns the cause of a breach of kind, as read back from
// storage: the cause Breach.Cause names, none for a breach that suspends
// nothing, or a reconciliation mismatch for a kind this build does not know, as a breach nobody can classify must not
// read as one a top-up clears. It is the one place that falls back.
func StoredCause(kind string) Suspension {
	if b := Breach(kind); b.Valid() {
		return b.Cause()
	}
	return SuspensionReconciliation
}

// SuspensionFor returns the cause of the suspension that breaches, raised
// together by one booking, call for, and false when there is none. When they
// call for both causes, the reconciliation mismatch takes precedence over the
// lease breach: it says the fief's own records disagree with the broker's, so
// its usage cannot be trusted until the reconciler has looked, and it must not
// read as a breach the owner can clear with a top-up. Every breach stays in
// the booking's Breaches and on the fief's history (Fief.Breaches). The fief
// refuses a breach outside the set before it asks.
func SuspensionFor(breaches []Breach) (Suspension, bool) {
	lease := false
	for _, b := range breaches {
		why := b.Cause()
		if why == SuspensionReconciliation {
			return why, true
		}
		lease = lease || why == SuspensionLeaseBreach
	}
	if lease {
		return SuspensionLeaseBreach, true
	}
	return "", false
}

// checkBreaches fails with ErrInvalidFill for a fill that carries a breach
// outside the set.
func checkBreaches(breaches []Breach) error {
	for _, b := range breaches {
		if !b.Valid() {
			return fmt.Errorf("%w: an unknown breach", ErrInvalidFill)
		}
	}
	return nil
}

// ErrInvalidFill reports a fill without the broker's execution ID, which is
// what makes booking it twice impossible, or one that carries a breach outside
// the set.
var ErrInvalidFill = errors.New("invalid fill")

// FillID is the broker's execution ID of one fill. A fill is booked once: a
// fill whose ID is already booked changes nothing.
type FillID string

// Purchase is one fill of a buy: the units of the instrument it bought, the
// price of each, their cost, which becomes the cost of their lot, and the fee.
type Purchase struct {
	// ID is the broker's execution ID.
	ID         FillID
	Instrument ledger.Instrument
	Units      kernel.Quantity
	Price      kernel.Money
	Cost       kernel.Money
	Fee        kernel.Money
	// Order is what is known of the fill's order, for its fee to be judged by.
	Order OrderFees
	// Breaches are what the caller already found wrong with the fill, such
	// as BreachPastLimit or BreachPastOrder. They are booked with it.
	Breaches []Breach
}

// Sale is one fill of a sale: the units of the instrument it sold, the price
// of each, the cost of the lots it consumed (FIFO, ledger.ConsumeFIFO, which
// consumes no more than the fief's lots hold), the gross proceeds and the fee.
// A fill is one record, booked at once: its fee and its proceeds are never two
// steps.
type Sale struct {
	// ID is the broker's execution ID.
	ID         FillID
	Instrument ledger.Instrument
	Units      kernel.Quantity
	Price      kernel.Money
	LotsCost   kernel.Money
	Proceeds   kernel.Money
	Fee        kernel.Money
	// Order is what is known of the fill's order, as for a Purchase.
	Order OrderFees
	// Breaches are what the caller already found wrong with the fill, as for
	// a Purchase.
	Breaches []Breach
}

// Booking is what booking one fill did besides changing the budget: what a
// sale swept to the offensive sleeve, what it raised the lease by when the
// fief's gains compound (Compounded), what of a sale past the fief's holdings
// is not the fief's (Unattributed), and every breach it raised, the caller's
// first. Repeated says the fill's ID was already booked, so nothing changed
// and nothing was raised.
type Booking struct {
	Swept        kernel.Money
	Compounded   kernel.Money
	Unattributed Unattributed
	Breaches     []Breach
	Repeated     bool
	// OutsideFief says the fief is over, handed over to the owner or closed, so
	// it can't take the fill and nothing of it is booked here: the whole fill,
	// its fee included, belongs on the account, outside any fief. The caller
	// books it there, once by its ID, and raises an attention item (D-247).
	// Breaches are then those the caller passed in, which no fief records.
	OutsideFief bool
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

// Commit books one fill of the buy id reserved for (D-249): its cost and fee
// move from the reservation to the cost of the fief's holdings and to its
// shortfall, its units join the holdings, and its units' share of the buy's
// exit-fee reserve moves to the holding's, pro rata to the units the buy
// still buys: the reservation keeps its other units' share, rounded down
// (shareRounding), and the holding gets the rest, exactly, all of it on the
// fill of the last unit. Units it bought past those the reservation still held
// had no share, so unreservedExit reserves their exit fee now: every unit the
// fief holds has its own, even when that takes the usage past the lease (D-241).
// What the reservation still holds stays reserved until Release.
//
// A fill is judged on its net effect, its cost and fee together, so one priced
// under its limit may charge a larger fee. A fill whose cost and fee are more
// than the reservation still holds is booked all the same, its reservation
// emptied, with the breaches feeBreaches names for what it took past it, the
// rule a sale's fee follows too, one of more units than it still held with
// BreachPastReservation whatever they cost, and with BreachPastLease if it takes
// the usage past the lease by more than fees the schedule explains (checkLease). A fill whose ID is already booked changes nothing and comes
// back Repeated. A fill whose reservation is released already, as after its
// order's commit, is booked as one its reservation held nothing for, so always
// with BreachPastReservation (D-247). It fails only for a fill it cannot book:
// one without its ID or with an unknown breach, no reservation's ID, a sale's or
// other instrument's reservation,
// no units, a cost or price that is not positive, a negative fee or another
// currency. A fee schedule that fails is a breach, not an error
// (BreachFeeNotChecked).
func (b *Budget) Commit(id ReservationID, p *Purchase, fees FeeSchedule) (Budget, Booking, error) {
	if b.repeated(p.ID) {
		return b.clone(), Booking{Swept: b.zero(), Compounded: b.zero(), Repeated: true}, nil
	}
	out := b.clone()
	r, err := out.reserved(id, false, p.Instrument)
	if err != nil {
		return Budget{}, Booking{}, err
	}
	if bad := b.checkPurchase(p); bad != nil {
		return Budget{}, Booking{}, bad
	}
	booking := Booking{Swept: b.zero(), Compounded: b.zero(), Breaches: slices.Clone(p.Breaches)}
	used := sum(p.Cost, p.Fee)
	// A fill of more units than r held, or that cost more than they do at its
	// limit, isn't past it by its fee alone.
	within := p.Units.Cmp(r.Units) <= 0 && difference(p.Cost, r.Limit.Mul(p.Units.Decimal()).MinorUp()).Sign() <= 0
	past, explained := b.feeBreaches(overrun{difference(used, r.Notional), within}, &Filled{Units: p.Units, Price: p.Price, Fee: p.Fee}, &p.Order, false, fees)
	booking.Breaches = append(booking.Breaches, pastReservation(r, p.Units, past)...)
	left := fewer(r.Units, p.Units)
	stays, err := share(r.Exit, left, r.Units)
	if err != nil {
		return Budget{}, Booking{}, err
	}
	exit, checked := b.unreservedExit(r, p, fees)
	if why := unchecked(fees); !checked && !slices.Contains(booking.Breaches, why) {
		booking.Breaches = append(booking.Breaches, why)
	}
	out.setExit(p.Instrument, sum(out.ExitReserve(p.Instrument), difference(r.Exit, stays), exit))
	r.Notional = difference(r.Notional, used)
	r.Exit, r.Units = stays, left
	out.cost = sum(out.cost, p.Cost)
	out.shortfall = sum(out.shortfall, p.Fee)
	out.addUnits(p.Instrument, p.Units)
	out.markBooked(p.ID)
	out.checkLease(b.Used(), explained, &booking)
	return out, booking, nil
}

// unreservedExit returns the exit-fee reserve of the units p bought past those
// its reservation r still held, all of them when r is gone (Commit): the fee
// schedule's fee for selling them at the larger of r's limit and the fill's
// price, as Budget.Reserve estimates it at the limit. When the schedule fails,
// it is the broker's own fee for the whole fill, the one fee known for units at
// that price, and it returns false, for Commit to raise BreachFeeNotChecked: so
// the owner sees that the reserve is no estimate of the schedule's, and may be
// too small, or nothing when the broker charged none.
func (b *Budget) unreservedExit(r *Reservation, p *Purchase, fees FeeSchedule) (kernel.Money, bool) {
	extra := fewer(p.Units, r.Units)
	if extra.Sign() <= 0 {
		return b.zero(), true
	}
	exit, err := b.scheduled(fees, extra, larger(p.Price, r.Limit))
	if err != nil {
		return p.Fee, false
	}
	return exit, true
}

// overrun is what a fill took past what its reservation held for it, judged on
// the fill's net effect. within says that it could be the fees' alone: the
// fill's units were reserved, and it isn't priced past the limit.
type overrun struct {
	past   kernel.Money
	within bool
}

// feeBreaches is the one rule every fee breach follows, a buy's and a sale's
// (D-241). The fees of the order o up to the fill f are held against the fee
// schedule's fee for the whole order, or the sum of its fees for the fills so far if
// that is larger (judged). What f's fee is beyond that is BreachPastFeeSchedule, a
// reconciliation mismatch, whatever was reserved for the order: what the agent
// expected to pay is no measure of what the broker may charge.
//
// What over has besides is BreachFeePastReservation, which suspends nothing, up to
// this bound: a fill within its units and its limit, and an overrun of no more than
// the order's fees so far that the schedule explains, f's own and those before it,
// each of which left less for f. One minor unit more is BreachPastReservation, a
// lease breach. The second result is the part within the bound, zero for none.
// Each breach is raised once at most.
//
// When the schedule fails, there is nothing to judge the fee by. A fill within its
// reservation then raises nothing, and of an overrun the part the fee could account
// for is BreachFeeNotChecked, whoever's it is, since a fill is always booked (D-247).
//
// Where the schedule is a rule the owner set, BreachPastFeeRule stands for both and suspends nothing
// (D-291). The bound is then all that the order's fees came to, explained or not: an earlier part's
// fee past the rule left less for f, and it isn't the fief's fault either. The second result has it.
func (b *Budget) feeBreaches(over overrun, f *Filled, o *OrderFees, sale bool, fees FeeSchedule) ([]Breach, kernel.Money) {
	order, err := b.judged(f, o, sale, fees)
	if err != nil {
		return b.feeUnchecked(over, f, o, fees)
	}
	byOwner := ownersRule(fees)
	var out []Breach
	told := b.zero()
	if order.beyond.Sign() > 0 {
		out = append(out, unexplained(fees))
	}
	if byOwner {
		told = smaller(over.past, order.beyond)
	}
	rest := difference(over.past, order.beyond)
	switch {
	case rest.Sign() <= 0:
		return out, told
	case over.within && difference(rest, order.explained).Sign() <= 0:
		return append(out, BreachFeePastReservation), sum(told, rest)
	case byOwner && b.feesAlone(over, f, o):
		// Told of with the earlier part too, but this one is past its reservation for it.
		return []Breach{BreachPastFeeRule}, over.past
	default:
		return append(out, BreachPastReservation), told
	}
}

// feesAlone says whether over is no more than the fees of f's order o so far, f's included, explained
// or not.
func (b *Budget) feesAlone(over overrun, f *Filled, o *OrderFees) bool {
	return over.within && difference(over.past, b.charged(f, o)).Sign() <= 0
}

// unexplained is the breach of a fee that fees doesn't explain.
func unexplained(fees FeeSchedule) Breach {
	if ownersRule(fees) {
		return BreachPastFeeRule
	}
	return BreachPastFeeSchedule
}

// unchecked is the breach of a fee that fees can't be asked about.
func unchecked(fees FeeSchedule) Breach {
	if ownersRule(fees) {
		return BreachPastFeeRule
	}
	return BreachFeeNotChecked
}

// feeUnchecked returns the breaches of what f took past its reservation while no
// fee schedule could be read (feeBreaches), and the part that suspends nothing.
func (b *Budget) feeUnchecked(over overrun, f *Filled, o *OrderFees, fees FeeSchedule) ([]Breach, kernel.Money) {
	if over.past.Sign() <= 0 {
		return nil, b.zero()
	}
	out := []Breach{unchecked(fees)}
	if ownersRule(fees) && b.feesAlone(over, f, o) {
		return out, over.past
	}
	if difference(over.past, f.Fee).Sign() > 0 {
		out = append(out, BreachPastReservation)
	}
	return out, b.zero()
}

// checkPurchase checks what Commit cannot book.
func (b *Budget) checkPurchase(p *Purchase) error {
	if err := checkID(p.ID); err != nil {
		return err
	}
	if err := checkBreaches(p.Breaches); err != nil {
		return err
	}
	if err := b.positive(p.Cost); err != nil {
		return err
	}
	if err := b.positive(p.Price); err != nil {
		return err
	}
	if err := b.nonNegative(p.Fee); err != nil {
		return err
	}
	if p.Units.Sign() <= 0 {
		return fmt.Errorf("%w: a fill of no units", ErrInvalidAmount)
	}
	return nil
}

// Sell books one fill of the sale id reserved for, following D-236, D-237 and D-241:
// the cost of the lots it consumed leaves the holdings' cost, its units leave
// the holdings and the reservation, its fee joins the shortfall, and its gain,
// what it brought less the lots' cost, fills the shortfall first, with
// whatever passes the lease swept to the offensive sleeve and returned, or,
// when the fief's gains compound, raising the lease up to its ceiling first
// (Booking.Compounded) and only the rest swept; a loss adds to the
// shortfall. So a gain never adds buying power above the lease, nor the
// lease above its ceiling.
//
// The fill is one record, booked at once, and a breach is judged on its net
// effect, its proceeds less its fee, once all of it is booked. Its fee is paid
// from the exit-fee reserve the sale claimed for its units first, then from
// the fee the sale reserved for itself; paying it moves reserved usage to the
// shortfall and leaves the usage as it was. A fill priced above its limit
// brings more than the reservation counted on, its units at the limit, and
// that more pays what its fee is beyond both: a sale filled above its limit
// can only lower the usage, as against its limit, and never breaches for the
// larger fee its price charges. What the fee is beyond all three is booked
// whole all the same, and feeBreaches, the rule a buy's fee follows too,
// splits it by whose it is: the part beyond what the fee schedule explains
// is BreachPastFeeSchedule, the broker charging
// past a stale table, a reconciliation mismatch; the part within it is
// BreachFeePastReservation, which suspends nothing.
//
// A fill of more units than the reservation still held is booked with
// BreachPastReservation, and the exit-fee reserve of the holding's units no
// sale claimed is released for the extra units it took from them; one that
// takes the usage past the lease by more than fees the schedule explains with
// BreachPastLease (checkLease). A fill of more units
// than the fief holds is booked with BreachPastHoldings: the fief gives up the
// units and lots it held and their pro rata share of the proceeds
// (attributed), and keeps the whole fee; the rest of the units and proceeds is
// returned, exactly, as the booking's Unattributed, as the fief never holds
// fewer than none (no shorts, D-242); the account's ledger books the whole
// fill, outside this package. A holding sold to none releases its exit-fee
// reserve. A fill whose ID is already booked changes nothing and comes back
// Repeated. One whose reservation is released already is booked as Commit books
// it, with BreachPastReservation, its fee judged against its own price. It fails
// only for a sale it cannot book: one without its ID or with an unknown breach,
// no reservation's ID, a buy's or other instrument's reservation,
// no units, no price, more lots' cost than the holdings carry, a negative
// amount or another currency.
func (b *Budget) Sell(id ReservationID, s *Sale, fees FeeSchedule) (Budget, Booking, error) {
	if b.repeated(s.ID) {
		return b.clone(), Booking{Swept: b.zero(), Compounded: b.zero(), Repeated: true}, nil
	}
	out := b.clone()
	r, err := out.reserved(id, true, s.Instrument)
	if err != nil {
		return Budget{}, Booking{}, err
	}
	sold, proceeds, err := b.attributed(s)
	if err != nil {
		return Budget{}, Booking{}, err
	}
	booking := b.saleBooking(s, sold, proceeds)
	past, explained := out.payFee(r, s, fees)
	booking.Breaches = append(booking.Breaches, pastReservation(r, s.Units, past)...)
	if err := out.cutLack(s.Instrument, sold); err != nil {
		return Budget{}, Booking{}, err
	}
	if err := out.takeUnits(r, sold); err != nil {
		return Budget{}, Booking{}, err
	}
	out.cost = difference(out.cost, s.LotsCost)
	out.shortfall = sum(out.shortfall, s.Fee)
	gain := kernel.NewMoney(proceeds.Amount().Sub(s.LotsCost.Amount()), b.lease.Currency())
	if gain.Sign() < 0 {
		out.shortfall = sum(out.shortfall, gain.Neg())
	}
	out.gain(gain, &booking)
	out.markBooked(s.ID)
	out.checkLease(b.Used(), explained, &booking)
	return out, booking, nil
}

// saleBooking returns the booking of the sale s, of which the fief's are the
// units sold, which brought proceeds, before its fee is paid: the caller's breaches,
// BreachPastHoldings for a sale past the holdings, and what of it is not the
// fief's.
func (b *Budget) saleBooking(s *Sale, sold kernel.Quantity, proceeds kernel.Money) Booking {
	booking := Booking{
		Breaches:     slices.Clone(s.Breaches),
		Unattributed: Unattributed{Units: s.Units.Sub(sold), Proceeds: kernel.NewMoney(s.Proceeds.Amount().Sub(proceeds.Amount()), b.lease.Currency())},
	}
	if sold.Cmp(s.Units) < 0 {
		booking.Breaches = append(booking.Breaches, BreachPastHoldings)
	}
	return booking
}

// pastReservation returns the breaches of a fill of units, a buy's or a
// sale's, against its reservation r, before r gives up its units:
// BreachPastReservation for more units than r held (D-247), and past, its
// fee's breaches, each kind once.
func pastReservation(r *Reservation, units kernel.Quantity, past []Breach) []Breach {
	var out []Breach
	if units.Cmp(r.Units) > 0 && !slices.Contains(past, BreachPastReservation) {
		out = append(out, BreachPastReservation)
	}
	return append(out, past...)
}

// payFee pays the sale's fee from r's exit-fee reserve, then from its own
// fee, and returns what feeBreaches says of what the fee is beyond both and
// beyond what the fill brought above r's limit (Sell), or above none of
// its own price for a reservation released already, which has no limit left.
func (b *Budget) payFee(r *Reservation, s *Sale, fees FeeSchedule) ([]Breach, kernel.Money) {
	within := s.Units.Cmp(r.Units) <= 0
	fromExit := smaller(s.Fee, r.Exit)
	fromOwn := smaller(difference(s.Fee, fromExit), r.Notional)
	r.Exit = difference(r.Exit, fromExit)
	r.Notional = difference(r.Notional, fromOwn)
	unpaid := difference(s.Fee, sum(fromExit, fromOwn))
	limit := r.Limit
	if limit.IsZero() {
		limit = s.Price
	}
	above := difference(s.Proceeds, limit.Mul(s.Units.Decimal()))
	return b.feeBreaches(overrun{difference(unpaid, above), within}, &Filled{Units: s.Units, Price: s.Price, Fee: s.Fee}, &s.Order, true, fees)
}

// takeUnits takes the sold units, which the fief held, from r and from the
// holdings. Units past what r still held come from the holding's units no sale
// claimed, and their share of its exit-fee reserve is released with them.
func (b *Budget) takeUnits(r *Reservation, sold kernel.Quantity) error {
	if extra := fewer(sold, r.Units); extra.Sign() > 0 {
		free := b.FreeUnits(r.Instrument)
		taken, err := share(b.ExitReserve(r.Instrument), smallerQuantity(extra, free), free)
		if err != nil {
			return err
		}
		b.setExit(r.Instrument, difference(b.ExitReserve(r.Instrument), taken))
	}
	r.Units = fewer(r.Units, sold)
	b.addUnits(r.Instrument, sold.Neg())
	return nil
}

// checkSale checks what Sell cannot book, but for the lots' cost (attributed).
func (b *Budget) checkSale(s *Sale) error {
	if err := checkID(s.ID); err != nil {
		return err
	}
	if err := checkBreaches(s.Breaches); err != nil {
		return err
	}
	if err := b.positive(s.Price); err != nil {
		return err
	}
	if err := b.nonNegative(s.LotsCost, s.Proceeds, s.Fee); err != nil {
		return err
	}
	if s.Units.Sign() <= 0 {
		return fmt.Errorf("%w: a sale of no units", ErrInvalidAmount)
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

// attributed checks the sale (checkSale), and that its lots' cost isn't more
// than the holdings carry, and returns its units that are the
// fief's, at most what it holds, and the part of the proceeds they brought:
// all of them, unless the sale sold more than the fief holds, when it is the
// pro rata share, proceeds times held over sold, computed exactly and rounded
// once at the end.
func (b *Budget) attributed(s *Sale) (kernel.Quantity, kernel.Money, error) {
	if err := b.checkSale(s); err != nil {
		return kernel.Quantity{}, kernel.Money{}, err
	}
	if s.LotsCost.Amount().Cmp(b.cost.Amount()) > 0 {
		return kernel.Quantity{}, kernel.Money{}, fmt.Errorf("%w: a sale of more cost than the holdings carry", ErrInvalidAmount)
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

// reserved returns the budget's reservation id for a fill to take from, which
// must be a sale of in when sale is true and a buy of in otherwise. One that is
// released already holds nothing: it comes back empty, and not the budget's, so
// all the fill takes is past it (D-247). The budget can't tell it from one that
// never was.
func (b *Budget) reserved(id ReservationID, sale bool, in ledger.Instrument) (*Reservation, error) {
	if id == "" {
		return nil, fmt.Errorf("%w: a fill names its reservation", ErrNoReservation)
	}
	i := b.find(id)
	if i < 0 {
		return &Reservation{ID: id, Sale: sale, Instrument: in, Notional: b.zero(), Exit: b.zero()}, nil
	}
	r := &b.reservations[i]
	if r.Sale != sale || r.Instrument != in {
		return nil, fmt.Errorf("%w: %s", ErrWrongReservation, id)
	}
	return r, nil
}

// addUnits adds n units of in to the holdings, n being negative for a sale,
// and forgets an instrument none of which is left, releasing what is left of
// its exit-fee reserve: no exit is left to pay for.
func (b *Budget) addUnits(in ledger.Instrument, n kernel.Quantity) {
	if b.units == nil {
		b.units = map[ledger.Instrument]kernel.Quantity{}
	}
	left := b.units[in].Add(n)
	if left.Sign() <= 0 {
		delete(b.units, in)
		delete(b.exit, in)
		delete(b.lack, in)
		return
	}
	b.units[in] = left
}

// checkLease adds BreachPastLease to booking when its fill took the usage past
// the lease, or further past it, from was, by more than explained, the fees that
// BreachFeePastReservation and BreachPastFeeRule cover. A fill that leaves the usage as it was raises
// nothing, though an earlier one's fees took it past the lease. While it is
// there nothing is available for a buy, and each holding keeps the fee of its
// one complete exit (Available, ReserveSale).
func (b *Budget) checkLease(was, explained kernel.Money, booking *Booking) {
	if further := difference(b.Used(), larger(was, b.lease.amount)); difference(further, explained).Sign() > 0 {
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
