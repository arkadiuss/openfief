package execution

import (
	"slices"
	"strings"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Amounts are units of instruments and cash in currencies: what an account has, or a
// change to it, which may take some away.
type Amounts struct {
	Units map[ledger.Instrument]kernel.Quantity
	Cash  map[kernel.Currency]kernel.Decimal
}

// Add adds what other has to a.
func (a *Amounts) Add(other *Amounts) {
	if a.Units == nil {
		a.Units = map[ledger.Instrument]kernel.Quantity{}
	}
	if a.Cash == nil {
		a.Cash = map[kernel.Currency]kernel.Decimal{}
	}
	for in, units := range other.Units {
		a.Units[in] = a.Units[in].Add(units)
	}
	for c, cash := range other.Cash {
		a.Cash[c] = a.Cash[c].Add(cash)
	}
}

// Share is what of an account is a fief's by the ledger: the units it holds, the cash
// it still has to spend (fiefs.Budget.LeftToSpend), and how much of that each of its
// buys holds, which may be spent by now though nobody said so.
type Share struct {
	Fief  fiefs.ID
	Units map[ledger.Instrument]kernel.Quantity
	Left  kernel.Money
	Held  map[IntentID]kernel.Money
}

// ShareOf returns the share of the fief whose budget is b.
func ShareOf(fief fiefs.ID, b *fiefs.Budget) Share {
	s := Share{Fief: fief, Units: b.Holdings(), Left: b.LeftToSpend(), Held: map[IntentID]kernel.Money{}}
	reserved := b.Reservations()
	for i := range reserved {
		if r := &reserved[i]; !r.Sale {
			s.Held[IntentID(r.ID)] = r.Notional
		}
	}
	return s
}

// Books are what the ledger says of one account, which is kept for the fiefs (D-280):
// all that is in it, the share of each fief that trades on it, and every order sent there
// and not yet reconciled. What no fief has is the sleeve's cash that isn't leased, what
// revoked fiefs passed to the owner, and what direct trades left.
type Books struct {
	Holds  Amounts
	Shares []Share
	Sent   []Sent
	// Late is what each trade outside any fief changed that was booked so lately that the
	// broker's figures may not have it yet.
	Late []Amounts
}

// Compare returns every difference between the ledger's books of an account and
// the broker's figures of it (D-247, D-280, D-281).
//
// The orders the gateway sent are compared first, one by one, by their references. What
// differs in one is its fief's, and the units and cash it explains count for nobody else:
// a buy whose fill nobody booked leaves more units and less cash than the ledger has, and
// one that nobody can say anything of may have.
//
// Then the units and the cash are compared exactly. Where the account has fewer units than
// its fiefs hold, or less cash than they still have to spend, nobody can tell whose is
// missing, so every fief with some of it lacks it. Any other difference leaves every fief
// whole, and is nobody's.
func Compare(b *Books, f *Figures) []Difference {
	out, reported := f.direct(), f.ours()
	allow := allowance{units: map[ledger.Instrument]*leeway{}, cash: map[kernel.Currency]*leeway{}}
	for i := range b.Sent {
		s := &b.Sent[i]
		found := reported[s.Ref]
		if d, differs := s.compare(found); differs {
			out = append(out, d)
		}
		if d, ended := s.compareEnd(found); ended {
			out = append(out, d)
		}
		allow.forOrder(s, found, b.heldFor(s))
	}
	for i := range b.Late {
		allow.forTrade(&b.Late[i])
	}
	out = append(out, b.compareUnits(f, &allow)...)
	return append(out, b.compareCash(f, &allow)...)
}

// direct returns a difference for each open order that has none of our references.
func (f *Figures) direct() []Difference {
	var out []Difference
	for i := range f.Orders {
		if o := &f.Orders[i]; o.Ref == "" && o.State == ReportedOpen {
			out = append(out, Difference{
				Kind: DiffDirectOrder, Order: o.BrokerID, Instrument: o.Instrument, Broker: o.Quantity.Decimal(), Known: true,
			})
		}
	}
	return out
}

// ours returns the orders by our references.
func (f *Figures) ours() map[ClientRef][]*ReportedOrder {
	out := map[ClientRef][]*ReportedOrder{}
	for i := range f.Orders {
		if o := &f.Orders[i]; o.Ref != "" {
			out[o.Ref] = append(out[o.Ref], o)
		}
	}
	return out
}

// heldFor returns what its fief still holds for the order s, none for a sale.
func (b *Books) heldFor(s *Sent) kernel.Decimal {
	for i := range b.Shares {
		if b.Shares[i].Fief == s.Fief {
			return b.Shares[i].Held[s.Intent].Amount()
		}
	}
	return kernel.Decimal{}
}

// leeway is by how much the broker's figure may rightly be under the ledger's and over
// it. anyLess and anyMore say that nobody can tell by how much.
type leeway struct {
	less, more       kernel.Decimal
	anyLess, anyMore bool
}

// short says whether has is less than need by more than l allows.
func (l *leeway) short(need, has kernel.Decimal) bool {
	return !l.anyLess && need.Sub(l.less).Cmp(has) > 0
}

// differs says whether has isn't want, by more than l allows.
func (l *leeway) differs(want, has kernel.Decimal) bool {
	return l.short(want, has) || (!l.anyMore && has.Sub(l.more).Cmp(want) > 0)
}

// allowance is the leeway in each instrument and currency of an account.
type allowance struct {
	units map[ledger.Instrument]*leeway
	cash  map[kernel.Currency]*leeway
}

// leewayOf returns the leeway of k in m, and adds one that is missing.
func leewayOf[K comparable](m map[K]*leeway, k K) *leeway {
	if m[k] == nil {
		m[k] = &leeway{}
	}
	return m[k]
}

// forTrade allows for a trade that the ledger has and the figures maybe not yet.
func (a *allowance) forTrade(change *Amounts) {
	for in, units := range change.Units {
		leewayOf(a.units, in).undo(units.Decimal())
	}
	for c, cash := range change.Cash {
		leewayOf(a.cash, c).undo(cash)
	}
}

// undo allows for the figure to be as before the change.
func (l *leeway) undo(change kernel.Decimal) {
	if change.Sign() > 0 {
		l.less = l.less.Add(change)
		return
	}
	l.more = l.more.Sub(change)
}

// forOrder allows for what the order s did, or may have done, that not both the ledger and
// the figures have, found being what the broker has under its reference and held what its
// fief holds for it.
func (a *allowance) forOrder(s *Sent, found []*ReportedOrder, held kernel.Decimal) {
	unbooked, denied := s.maybeFilled(found), s.denied(found)
	units, cash := leewayOf(a.units, s.Instrument), leewayOf(a.cash, s.Limit.Currency())
	missing := s.Late.Add(denied).Decimal()
	if s.Side == SideSell {
		units.less, units.more = units.less.Add(unbooked.Decimal()), units.more.Add(missing)
		cash.less = cash.less.Add(s.Paid.Amount())
		// It brought its limit at least, and nobody knows how much more.
		cash.anyMore = cash.anyMore || !unbooked.IsZero()
		cash.anyLess = cash.anyLess || !denied.IsZero()
		return
	}
	units.more, units.less = units.more.Add(unbooked.Decimal()), units.less.Add(missing)
	cash.more = cash.more.Add(s.Paid.Amount())
	cash.anyMore = cash.anyMore || !denied.IsZero()
	if !unbooked.IsZero() {
		// One whose fief holds nothing for it any more cost nobody knows how much.
		cash.less, cash.anyLess = cash.less.Add(held), cash.anyLess || held.Sign() <= 0
	}
}

// maybeFilled returns how many units of the order are filled at the most that aren't
// booked, as far as anybody knows: what the broker's list or a cancel's confirmation says,
// and all that is left of an open one that the broker shows nothing of.
func (s *Sent) maybeFilled(found []*ReportedOrder) kernel.Quantity {
	if s.Settled {
		return kernel.Quantity{}
	}
	if len(found) == 0 && s.Open {
		return atLeastNone(s.Quantity.Sub(s.Filled))
	}
	said := s.Pending
	if listed := filledOf(found).Sub(s.Filled); listed.Cmp(said) > 0 {
		said = listed
	}
	return atLeastNone(said)
}

// denied returns how many of the units booked the broker says it never filled, but for
// those booked lately.
func (s *Sent) denied(found []*ReportedOrder) kernel.Quantity {
	if s.Settled || len(found) == 0 {
		return kernel.Quantity{}
	}
	return atLeastNone(s.Filled.Sub(s.Late).Sub(filledOf(found)))
}

// filledOf returns how many units the broker says it filled of the orders.
func filledOf(found []*ReportedOrder) kernel.Quantity {
	var sum kernel.Quantity
	for _, o := range found {
		sum = sum.Add(o.Filled)
	}
	return sum
}

// atLeastNone returns q, or none when it is less than that.
func atLeastNone(q kernel.Quantity) kernel.Quantity {
	if q.Sign() < 0 {
		return kernel.Quantity{}
	}
	return q
}

// compareUnits returns what differs in the units: a difference for each fief that holds an
// instrument the account has fewer of than its fiefs do, or else one for the account.
func (b *Books) compareUnits(f *Figures, allow *allowance) []Difference {
	held := Amounts{}
	for i := range b.Shares {
		held.Add(&Amounts{Units: b.Shares[i].Units})
	}
	all := keys(ledger.Instrument.String, held.Units, b.Holds.Units, f.Units)
	out := make([]Difference, 0, len(all))
	for _, in := range all {
		l := leewayOf(allow.units, in)
		n := numbers{need: held.Units[in].Decimal(), booked: b.Holds.Units[in].Decimal(), has: f.Units[in].Decimal()}
		out = append(out, n.compare(l, &Difference{Kind: DiffOtherUnits, Instrument: in}, DiffMissingUnits, func(yield func(fiefs.ID)) {
			for i := range b.Shares {
				if b.Shares[i].Units[in].Sign() > 0 {
					yield(b.Shares[i].Fief)
				}
			}
		})...)
	}
	return out
}

// compareCash returns what differs in the cash: a difference for each fief with some left
// to spend in a currency the account hasn't enough of, or else one for the account.
func (b *Books) compareCash(f *Figures, allow *allowance) []Difference {
	left, has := Amounts{}, Amounts{}
	for i := range b.Shares {
		m := b.Shares[i].Left
		left.Add(&Amounts{Cash: map[kernel.Currency]kernel.Decimal{m.Currency(): m.Amount()}})
	}
	for c, m := range f.Cash {
		has.Add(&Amounts{Cash: map[kernel.Currency]kernel.Decimal{c: m.Amount()}})
	}
	all := keys(kernel.Currency.String, left.Cash, b.Holds.Cash, has.Cash)
	out := make([]Difference, 0, len(all))
	for _, c := range all {
		l := leewayOf(allow.cash, c)
		n := numbers{need: left.Cash[c], booked: b.Holds.Cash[c], has: has.Cash[c]}
		out = append(out, n.compare(l, &Difference{Kind: DiffOtherCash, Currency: c}, DiffMissingCash, func(yield func(fiefs.ID)) {
			for i := range b.Shares {
				if m := b.Shares[i].Left; m.Sign() > 0 && m.Currency().Equal(c) {
					yield(b.Shares[i].Fief)
				}
			}
		})...)
	}
	return out
}

// numbers are of one instrument or currency of an account: what its fiefs need of it, what
// is booked on it and what the broker says it has.
type numbers struct{ need, booked, has kernel.Decimal }

// compare returns a difference of the kind short for each of the fiefs when the account has
// less than they need, by the broker's figure or by the ledger itself, and else other, when
// the two differ at all.
func (n *numbers) compare(l *leeway, other *Difference, short DifferenceKind, each func(func(fiefs.ID))) []Difference {
	known := n.need.Cmp(n.booked) > 0
	d := *other
	d.Ledger, d.Broker = n.booked, n.has
	if n.need.Sign() <= 0 || (!known && !l.short(n.need, n.has)) {
		if !l.differs(n.booked, n.has) {
			return nil
		}
		return []Difference{d}
	}
	var out []Difference
	d.Kind, d.Ledger, d.Known = short, n.need, known
	each(func(fief fiefs.ID) {
		d.Fief = fief
		out = append(out, d)
	})
	return out
}

// keys returns the keys of the maps, each once and in the order of their names.
func keys[K comparable, V any, M ~map[K]V](name func(K) string, in ...M) []K {
	var out []K
	for _, m := range in {
		for k := range m {
			out = append(out, k)
		}
	}
	slices.SortFunc(out, func(a, b K) int { return strings.Compare(name(a), name(b)) })
	return slices.Compact(out)
}
