package execution

import (
	"slices"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ReportedState is where an order is at the broker.
type ReportedState string

// The states of an order at the broker, a closed set.
const (
	ReportedOpen      ReportedState = "open"
	ReportedFilled    ReportedState = "filled"
	ReportedCancelled ReportedState = "cancelled"
	ReportedRejected  ReportedState = "rejected"
)

// ReportedOrder is an order as the broker has it now, under our reference, or
// under none when it isn't one of ours.
type ReportedOrder struct {
	Ref        ClientRef
	BrokerID   BrokerOrderID
	Account    ledger.AccountID
	Instrument ledger.Instrument
	Side       Side
	Quantity   kernel.Quantity
	Limit      kernel.Money
	Filled     kernel.Quantity
	State      ReportedState
}

// Figures are what the broker says of one account: every order it knows under
// the references asked for, its open orders, the units it holds of each
// instrument and its cash in each currency, all of them the owner's own and the
// fiefs' together.
type Figures struct {
	Orders []ReportedOrder
	Units  map[ledger.Instrument]kernel.Quantity
	Cash   map[kernel.Currency]kernel.Money
}

// Share is what of an account is a fief's by the ledger: the units it holds, and
// the cash it hasn't spent (UnspentOf).
type Share struct {
	Fief    fiefs.ID
	Units   map[ledger.Instrument]kernel.Quantity
	Unspent kernel.Money
}

// Sent is an order the gateway sent, as the ledger has it.
type Sent struct {
	Ref        ClientRef
	Intent     IntentID
	Fief       fiefs.ID
	Instrument ledger.Instrument
	Side       Side
	Quantity   kernel.Quantity
	Limit      kernel.Money
	// Open says the order may still be filled.
	Open bool
	// Sending says the broker's answer hasn't come, and not for long, so there may be no
	// order yet.
	Sending bool
	// Changed is when anything last happened to the order: an attempt to place it, or an
	// event of the broker's.
	Changed time.Time
	// Recent says something happened to the order so lately that the broker's list
	// may not show it yet.
	Recent bool
	// Filled is how many units are booked, and Pending how many more the cancel's
	// confirmation says are filled (Order.Pending).
	Filled, Pending kernel.Quantity
	// Settled says the owner settled it at what is booked, so what the broker says
	// it filled is judged no more.
	Settled bool
	// Late are the units booked so lately that the broker's figures may not have
	// them yet, and Brought what they brought in cash, for a sale.
	Late    kernel.Quantity
	Brought kernel.Money
}

// Books are what the ledger says of one account: the share of each fief that
// trades on it, and every order sent there and not yet reconciled.
type Books struct {
	Shares []Share
	Sent   []Sent
}

// UnspentOf returns the cash of the fief's lease that has to be in its account:
// its lease less what its holdings cost, what it lost, and what its reservations
// hold, since an open order may be filled and paid for already. It is never less
// than none.
func UnspentOf(b *fiefs.Budget) kernel.Money {
	u, lease := b.Usage(), b.Lease().Amount()
	left := lease.Amount().Sub(u.Cost.Amount()).Sub(u.Shortfall.Amount()).Sub(u.Reserved.Amount())
	if left.Sign() < 0 {
		left = kernel.Decimal{}
	}
	return kernel.NewMoney(left, lease.Currency())
}

// DifferenceKind says what differs between the ledger and the broker.
type DifferenceKind string

// The kinds of difference, a closed set. The first three are explained for a
// while, as something on its way; the others by nothing.
const (
	// DiffUnreportedFill: the broker filled more of an order than is booked.
	DiffUnreportedFill DifferenceKind = "unreported_fill"
	// DiffMissingFill: a cancel confirmed more units filled than were reported.
	DiffMissingFill DifferenceKind = "missing_fill"
	// DiffUnreportedEnd: the broker is done with an order that is open here. It is found
	// besides an unreported fill of the same order.
	DiffUnreportedEnd DifferenceKind = "unreported_end"
	// DiffOverbooked: more of an order is booked than the broker says it filled.
	DiffOverbooked DifferenceKind = "overbooked"
	// DiffUnknownOrder: the broker doesn't know an order that is open here.
	DiffUnknownOrder DifferenceKind = "unknown_order"
	// DiffStillOpen: an order is open at the broker that isn't here, or that was
	// never sent from here though it has our reference.
	DiffStillOpen DifferenceKind = "still_open"
	// DiffOtherTerms: an order isn't at the broker what was sent.
	DiffOtherTerms DifferenceKind = "other_terms"
	// DiffDuplicateOrder: the broker has two orders under one reference.
	DiffDuplicateOrder DifferenceKind = "duplicate_order"
	// DiffMissingUnits: the account holds fewer units of an instrument than its
	// fiefs do. Whose are missing can't be told, so each fief that holds some has
	// this difference.
	DiffMissingUnits DifferenceKind = "missing_units"
	// DiffMissingCash: the account has less cash than its fiefs haven't spent,
	// which each fief with unspent cash has.
	DiffMissingCash DifferenceKind = "missing_cash"
)

// DifferenceKinds returns every kind.
func DifferenceKinds() []DifferenceKind {
	return []DifferenceKind{
		DiffUnreportedFill, DiffMissingFill, DiffUnreportedEnd, DiffOverbooked, DiffUnknownOrder, DiffStillOpen,
		DiffOtherTerms, DiffDuplicateOrder, DiffMissingUnits, DiffMissingCash,
	}
}

// Explained says whether the kind is what something on its way looks like: a
// fill, or an order's end, that the broker has made and not reported yet.
func (k DifferenceKind) Explained() bool {
	return k == DiffUnreportedFill || k == DiffMissingFill || k == DiffUnreportedEnd
}

// Difference is one thing in which the ledger and the broker differ, with both
// numbers: units, or cash in Currency. Fief is empty for an order with our
// reference that no fief is known for.
type Difference struct {
	Kind       DifferenceKind
	Fief       fiefs.ID
	Intent     IntentID
	Ref        ClientRef
	Instrument ledger.Instrument
	Currency   kernel.Currency
	Ledger     kernel.Decimal
	Broker     kernel.Decimal
}

// key names the difference from one comparison to the next. What is booked of an
// order is in it, so that a difference in one that goes on is another. A fill that was
// never reported is the same one before and after the order ended. An order's end that
// wasn't stays the same whatever is booked meanwhile: the broker is done with it. How much is
// missing of the account isn't: a fief that lacks something is short for as long as
// it lacks any of it, whether that grows or shrinks meanwhile. A shortage that goes
// away for one comparison starts anew.
func (d *Difference) key() string {
	kind, booked := d.Kind, d.Ledger.String()
	if kind == DiffMissingUnits || kind == DiffMissingCash || kind == DiffUnreportedEnd {
		booked = ""
	}
	if kind == DiffMissingFill {
		kind = DiffUnreportedFill
	}
	return strings.Join([]string{
		string(kind), string(d.Fief), string(d.Intent), string(d.Ref), d.Instrument.String(), d.Currency.String(), booked,
	}, "\x00")
}

// Compare returns every difference between the ledger's books of an account and
// the broker's figures of it (D-247).
//
// An account holds the owner's own holdings and cash with the fiefs', and the
// broker doesn't tell them apart. So units or cash above the fiefs' shares are
// the owner's and no difference, and only fewer are one. What a fief's own
// orders did is told by their references, order by order.
func Compare(b *Books, f *Figures) []Difference {
	var out []Difference
	reported := map[ClientRef][]*ReportedOrder{}
	for i := range f.Orders {
		o := &f.Orders[i]
		reported[o.Ref] = append(reported[o.Ref], o)
	}
	unbooked := map[ledger.Instrument]kernel.Quantity{}
	for i := range b.Sent {
		s := &b.Sent[i]
		found := reported[s.Ref]
		if d, differs := s.compare(found); differs {
			out = append(out, d)
		}
		if d, ended := s.compareEnd(found); ended {
			out = append(out, d)
		}
		unbooked[s.Instrument] = unbooked[s.Instrument].Add(s.unsure(found))
	}
	out = append(out, b.compareUnits(f, unbooked)...)
	return append(out, b.compareCash(f)...)
}

// MayHaveFilled says whether a fill of the order of ref that nobody reported could
// be what is in the account, so that the order can't be settled at what is booked.
// own are the units of its instrument that the owner says they hold in the account
// outside any fief, which the broker doesn't tell from a fief's. unbooked are the units
// of the order that the broker does say are filled though they aren't booked: they are
// in the account, or out of it for a sale.
//
// It is false only for an account whose units add up: those of the fiefs and the
// owner's are all it holds, and no more. A fill nobody reported shows as units too
// many, or too few for a sale. Two things could hide it, so it is true with either:
// units booked so lately that the broker's figures may not have them, and another
// order of the instrument, on the other side, that may have filled more than is
// booked.
func (b *Books) MayHaveFilled(ref ClientRef, f *Figures, own, unbooked kernel.Quantity) bool {
	at := slices.IndexFunc(b.Sent, func(s Sent) bool { return s.Ref == ref })
	if at < 0 {
		return true
	}
	order, units := &b.Sent[at], own
	for i := range b.Shares {
		units = units.Add(b.Shares[i].Units[order.Instrument])
	}
	if slices.ContainsFunc(b.Sent, func(s Sent) bool { return s.mayHide(order) }) {
		return true
	}
	if order.Side == SideSell {
		return !f.Units[order.Instrument].Add(unbooked).Equal(units)
	}
	return !f.Units[order.Instrument].Equal(units.Add(unbooked))
}

// Matches says whether the ledger and the broker are both done with the order
// and agree on it, found being what the broker has under its reference. One the
// broker has none of any more is taken at the ledger's word, unless it awaits
// fills the cancel confirmed.
func (s *Sent) Matches(found []ReportedOrder) bool {
	ptrs := make([]*ReportedOrder, 0, len(found))
	for i := range found {
		ptrs = append(ptrs, &found[i])
	}
	_, differs := s.compare(ptrs)
	return !differs && !s.Open && !s.Recent && s.Late.IsZero()
}

// StillAbout returns the findings of a comparison that began at then which still say
// something of the orders as they are: not those of an order that something happened to
// since, such as another attempt to place it. What wasn't reported of an order the broker
// has is still about it, unless more is booked by now (key). clocks is how far the clocks that dated
// the two may differ.
func (b *Books) StillAbout(findings []Finding, then time.Time, clocks time.Duration) []Finding {
	changed := map[ClientRef]bool{}
	for i := range b.Sent {
		s := &b.Sent[i]
		changed[s.Ref] = s.Changed.Add(clocks).After(then)
	}
	var out []Finding
	for i := range findings {
		if ref := findings[i].Ref; ref == "" || !changed[ref] || findings[i].Kind.Explained() {
			out = append(out, findings[i])
		}
	}
	return out
}

// mayHide says whether what s, an order sent, did could hide a fill of order that
// nobody reported (MayHaveFilled).
func (s *Sent) mayHide(order *Sent) bool {
	if s.Instrument != order.Instrument {
		return false
	}
	unsure := s.Open || (s.Pending.Sign() > 0 && !s.Settled)
	return !s.Late.IsZero() || (s.Side != order.Side && unsure)
}

// compare returns the difference in one order, if there is one.
func (s *Sent) compare(found []*ReportedOrder) (Difference, bool) {
	d := Difference{Fief: s.Fief, Intent: s.Intent, Ref: s.Ref, Instrument: s.Instrument, Ledger: s.Filled.Decimal()}
	if len(found) == 0 {
		return s.compareNone(&d)
	}
	o := found[0]
	d.Broker = o.Filled.Decimal()
	switch {
	case len(found) > 1:
		d.Kind = DiffDuplicateOrder
	case !s.Open && o.State == ReportedOpen:
		d.Kind = DiffStillOpen
		return d, !s.Recent
	case !s.sameTerms(o):
		d.Kind = DiffOtherTerms
	default:
		d.Kind = s.compareFilled(o)
		if d.Kind == DiffMissingFill {
			d.Broker = s.Filled.Add(s.Pending).Decimal()
		}
	}
	return d, d.Kind != ""
}

// compareNone completes the difference d in an order the broker doesn't know, if it
// is one.
func (s *Sent) compareNone(d *Difference) (Difference, bool) {
	if s.Pending.Sign() > 0 && !s.Settled {
		d.Kind, d.Broker = DiffMissingFill, s.Filled.Add(s.Pending).Decimal()
		return *d, true
	}
	d.Kind = DiffUnknownOrder
	return *d, s.Open && !s.Sending && !s.Recent
}

// sameTerms says whether the broker's order is what was sent.
func (s *Sent) sameTerms(o *ReportedOrder) bool {
	return o.Quantity.Equal(s.Quantity) && o.Limit.Equal(s.Limit) && o.Side == s.Side && o.Instrument == s.Instrument
}

// compareFilled returns how what is filled of the order differs, if it does.
func (s *Sent) compareFilled(o *ReportedOrder) DifferenceKind {
	switch {
	case s.Settled:
		return ""
	case o.Filled.Cmp(s.Filled) > 0:
		return DiffUnreportedFill
	case s.Filled.Sub(s.Late).Cmp(o.Filled) > 0:
		return DiffOverbooked
	case s.Pending.Sign() > 0:
		return DiffMissingFill
	}
	return ""
}

// compareEnd returns that the broker is done with an order that is open here, if it is, as
// long as nothing else but its fills differs.
func (s *Sent) compareEnd(found []*ReportedOrder) (Difference, bool) {
	if !s.Open || len(found) != 1 || found[0].State == ReportedOpen {
		return Difference{}, false
	}
	d, differs := s.compare(found)
	ended := !differs || d.Kind == DiffUnreportedFill
	d.Kind = DiffUnreportedEnd
	return d, ended
}

// unsure returns how many of the units the ledger has may rightly be missing
// from the account: those a sale sold that aren't booked yet, and those a buy
// bought so lately that the broker's figures may not have them.
func (s *Sent) unsure(found []*ReportedOrder) kernel.Quantity {
	if s.Side == SideBuy {
		return s.Late
	}
	var sold kernel.Quantity
	for _, o := range found {
		sold = sold.Add(o.Filled)
	}
	if sold = sold.Sub(s.Filled); sold.Sign() < 0 {
		return kernel.Quantity{}
	}
	return sold
}

// compareUnits returns the units the account lacks, a difference for each fief
// that holds the instrument.
func (b *Books) compareUnits(f *Figures, unsure map[ledger.Instrument]kernel.Quantity) []Difference {
	total := map[ledger.Instrument]kernel.Quantity{}
	for i := range b.Shares {
		for in, units := range b.Shares[i].Units {
			total[in] = total[in].Add(units)
		}
	}
	var out []Difference
	for i := range b.Shares {
		share := &b.Shares[i]
		for _, in := range instruments(share.Units) {
			held := total[in].Sub(unsure[in])
			if held.Cmp(f.Units[in]) > 0 {
				out = append(out, Difference{
					Kind: DiffMissingUnits, Fief: share.Fief, Instrument: in, Ledger: held.Decimal(), Broker: f.Units[in].Decimal(),
				})
			}
		}
	}
	return out
}

// compareCash returns the cash the account lacks, a difference for each fief
// that has unspent cash in the currency.
func (b *Books) compareCash(f *Figures) []Difference {
	total := map[kernel.Currency]kernel.Decimal{}
	for i := range b.Shares {
		m := b.Shares[i].Unspent
		total[m.Currency()] = total[m.Currency()].Add(m.Amount())
	}
	for i := range b.Sent {
		if s := &b.Sent[i]; s.Side == SideSell {
			c := s.Limit.Currency()
			total[c] = total[c].Sub(s.Brought.Amount())
		}
	}
	var out []Difference
	for i := range b.Shares {
		share := &b.Shares[i]
		c := share.Unspent.Currency()
		if has := f.Cash[c].Amount(); share.Unspent.Sign() > 0 && total[c].Cmp(has) > 0 {
			out = append(out, Difference{Kind: DiffMissingCash, Fief: share.Fief, Currency: c, Ledger: total[c], Broker: has})
		}
	}
	return out
}

// instruments returns the instruments of units, in one order.
func instruments(units map[ledger.Instrument]kernel.Quantity) []ledger.Instrument {
	out := make([]ledger.Instrument, 0, len(units))
	for in := range units {
		out = append(out, in)
	}
	slices.SortFunc(out, func(a, b ledger.Instrument) int { return strings.Compare(a.String(), b.String()) })
	return out
}

// Patience is how long a difference has to stay (Finding.Since) before it counts: one
// nothing explains for Confirm, and one that something on its way explains for
// InFlight, if that is longer. So the owner sets the one (D-247) whatever the install
// has set for the other. An order's end that wasn't reported is no reason to suspend: the
// gateway ends the order itself after InFlight (Ends). So it counts only when it is still
// there as long after that as a difference has to stay.
type Patience struct {
	Confirm  time.Duration
	InFlight time.Duration
}

// Counts says whether the finding, which has been there since Finding.Since, has stayed
// for long enough at the time at.
func (p Patience) Counts(f *Finding, at time.Time) bool {
	wait := p.Confirm
	if f.Kind.Explained() {
		wait = max(p.Confirm, p.InFlight)
	}
	if f.Kind == DiffUnreportedEnd {
		wait += p.InFlight
	}
	return at.Sub(f.Since) >= wait
}

// Ends says whether the broker's list has by the time at shown an order finished for so
// long that the event which says so is lost: the order is then ended from the list.
func (p Patience) Ends(f *Finding, at time.Time) bool {
	return f.Kind == DiffUnreportedEnd && at.Sub(f.Since) >= p.InFlight
}

// Explains says whether something on its way may still explain the finding at the time at:
// it is of such a kind and hasn't been there for InFlight. After that it is a difference
// like any other.
func (p Patience) Explains(f *Finding, at time.Time) bool {
	return f.Kind.Explained() && at.Sub(f.Since) < p.InFlight
}

// Finding is a difference a comparison found: since when it has been there (key), and
// whether it is confirmed, which suspends its fief.
type Finding struct {
	Difference

	Since     time.Time
	Confirmed bool
}

// Judge returns the differences found at now as findings, given those of the
// comparison before. The ledger and the broker can't be read at one moment, so
// a difference seen once may be a fill between the two readings. It is confirmed
// once two comparisons in a row at least have found it the same, over the time
// that patience gives its kind. unseen is how much of the time since the comparison
// before nobody could compare, as while the broker was away: what differs at both
// ends of that may be two things, so it doesn't count.
func Judge(found []Difference, before []Finding, unseen time.Duration, now time.Time, patience Patience) []Finding {
	since := make(map[string]time.Time, len(before))
	for i := range before {
		if since[before[i].key()] = before[i].Since; !before[i].Confirmed {
			since[before[i].key()] = before[i].Since.Add(unseen)
		}
	}
	out := make([]Finding, 0, len(found))
	for i := range found {
		first, seen := since[found[i].key()]
		if !seen {
			first = now
		}
		f := Finding{Difference: found[i], Since: first}
		f.Confirmed = seen && patience.Counts(&f, now)
		out = append(out, f)
	}
	return out
}

// ConfirmedIn says whether the comparison before had confirmed the same
// difference.
func (f *Finding) ConfirmedIn(before []Finding) bool {
	return slices.ContainsFunc(before, func(b Finding) bool { return b.Confirmed && b.key() == f.key() })
}
