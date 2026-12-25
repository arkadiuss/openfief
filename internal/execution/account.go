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
// it still has to spend (fiefs.Budget.LeftToSpend), and the fee that each of
// its reservations has for the units still to trade, besides their limit.
type Share struct {
	Fief  fiefs.ID
	Units map[ledger.Instrument]kernel.Quantity
	Left  kernel.Money
	Fees  map[IntentID]kernel.Money
}

// ShareOf returns the share of the fief whose budget is b.
func ShareOf(fief fiefs.ID, b *fiefs.Budget) Share {
	s := Share{Fief: fief, Units: b.Holdings(), Left: b.LeftToSpend(), Fees: map[IntentID]kernel.Money{}}
	reserved := b.Reservations()
	for i := range reserved {
		s.Fees[IntentID(reserved[i].ID)] = feeIn(&reserved[i])
	}
	return s
}

// feeIn returns the fee that the reservation has for its units. A buy's holds the units at
// their limit too, and what its fills cost less than that, which can't be told from the fee.
func feeIn(r *fiefs.Reservation) kernel.Money {
	fee := r.Notional.Amount().Add(r.Exit.Amount())
	if !r.Sale {
		fee = r.Notional.Amount().Sub(r.Units.Decimal().Mul(r.Limit.Amount()))
	}
	if fee.Sign() < 0 {
		fee = kernel.Decimal{}
	}
	return kernel.NewMoney(fee, r.Notional.Currency())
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
// one that nobody can say anything of may have. It explains the cash only for units that
// did come (maybeTraded).
//
// Then the units and the cash are compared exactly. Where the account has fewer units than
// its fiefs hold, or less cash than they still have to spend, nobody can tell whose is
// missing, so every fief with some of it lacks it. Any other difference leaves every fief
// whole, and is nobody's.
func Compare(b *Books, f *Figures) []Difference {
	out, reported := f.direct(), f.ours()
	for i := range b.Sent {
		s := &b.Sent[i]
		found := reported[s.Ref]
		if d, differs := s.compare(found); differs {
			out = append(out, d)
		}
		if d, ended := s.compareEnd(found); ended {
			out = append(out, d)
		}
	}
	allow := b.allowance(f, reported, false)
	account := append(b.compareUnits(f, allow), b.compareCash(f, allow)...)
	out = append(out, account...)
	masked := b.masked(f, reported, account)
	for i := range masked {
		masked[i].Known, masked[i].Masked = false, true
	}
	return append(out, masked...)
}

// masked returns what the account lacks unless units booked lately, which the figures may
// not have, are what an order nobody can account for brought. Nothing says so but that it is
// possible, and in an account that trades all the time it always is. So it needs the time that
// what is on its way may take, and doesn't end one that is there (Judge). found is what lacks
// in any case.
func (b *Books) masked(f *Figures, reported map[ClientRef][]*ReportedOrder, found []Difference) []Difference {
	certain := b.allowance(f, reported, true)
	return slices.DeleteFunc(append(b.compareUnits(f, certain), b.compareCash(f, certain)...), func(d Difference) bool {
		return d.Fief == "" || slices.ContainsFunc(found, func(o Difference) bool { return o.key() == d.key() })
	})
}

// allowance returns the leeway in the figures for what the ledger and the orders say of the
// account. certain is as in explain.
func (b *Books) allowance(f *Figures, reported map[ClientRef][]*ReportedOrder, certain bool) *allowance {
	a := &allowance{units: map[ledger.Instrument]*leeway{}, cash: map[kernel.Currency]*leeway{}, maybe: map[ledger.Instrument]*maybes{}}
	for i := range b.Sent {
		s := &b.Sent[i]
		a.forOrder(s, reported[s.Ref], b.feeFor(s))
	}
	for i := range b.Late {
		a.forTrade(&b.Late[i])
	}
	a.explain(b, f, certain)
	return a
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

// feeFor returns the fee its fief still has for the order s, none when it holds nothing
// for it any more.
func (b *Books) feeFor(s *Sent) kernel.Decimal {
	for i := range b.Shares {
		if b.Shares[i].Fief == s.Fief {
			return b.Shares[i].Fees[s.Intent].Amount()
		}
	}
	return kernel.Decimal{}
}

// leeway is by how much the broker's figure may rightly be under the ledger's and over
// it. anyMore says that nobody can tell by how much it may be over, and late is what of
// the ledger's the figure may not show yet, came being the part of it that came in.
type leeway struct {
	less, more kernel.Decimal
	anyMore    bool
	late, came kernel.Decimal
}

// short says whether has is less than need by more than l allows.
func (l *leeway) short(need, has kernel.Decimal) bool {
	return need.Sub(l.less).Cmp(has) > 0
}

// covers says whether has is need at least, whatever l allows.
func (l *leeway) covers(need, has kernel.Decimal) bool {
	return !l.anyMore && has.Sub(l.more).Cmp(need) >= 0
}

// differs says whether has isn't want, by more than l allows.
func (l *leeway) differs(want, has kernel.Decimal) bool {
	return l.short(want, has) || (!l.anyMore && has.Sub(l.more).Cmp(want) > 0)
}

// allowance is the leeway in each instrument and currency of an account, and the orders
// that may have traded what nobody booked.
type allowance struct {
	units map[ledger.Instrument]*leeway
	cash  map[kernel.Currency]*leeway
	maybe map[ledger.Instrument]*maybes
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
		leewayOf(a.units, in).lag(units.Decimal())
	}
	for c, cash := range change.Cash {
		leewayOf(a.cash, c).lag(cash)
	}
}

// lag allows for the figure to be as before the change.
func (l *leeway) lag(change kernel.Decimal) {
	l.late = l.late.Add(change)
	if change.Sign() > 0 {
		l.less, l.came = l.less.Add(change), l.came.Add(change)
		return
	}
	l.more = l.more.Sub(change)
}

// forOrder allows for what is booked of the order s and the figures don't have, found being
// what the broker has under its reference, and notes what it may have traded besides. fee
// is what its fief has for that.
func (a *allowance) forOrder(s *Sent, found []*ReportedOrder, fee kernel.Decimal) {
	c, denied := s.Limit.Currency(), s.denied(found).Decimal()
	units, cash := leewayOf(a.units, s.Instrument), leewayOf(a.cash, c)
	if a.maybe[s.Instrument] == nil {
		a.maybe[s.Instrument] = &maybes{}
	}
	m := a.maybe[s.Instrument]
	maybe := &maybeTraded{currency: c, units: s.maybeFilled(found).Decimal(), limit: s.Limit.Amount(), fee: fee, stated: len(found) > 0 || !s.Open}
	maybe.most, maybe.priced = s.maybeBrought(found)
	m.add(maybe, s.Side)
	if s.Side == SideSell {
		units.lag(s.Late.Decimal().Neg())
		cash.lag(s.Paid.Amount())
		// The units are still there, and what they were booked to bring isn't.
		m.add(&maybeTraded{currency: c, units: denied, limit: s.Limit.Amount(), extra: s.pastLimit(), stated: true}, SideBuy)
		return
	}
	units.lag(s.Late.Decimal())
	cash.lag(s.Paid.Amount().Neg())
	units.less = units.less.Add(denied)
	cash.anyMore = cash.anyMore || denied.Sign() > 0
}

// pastLimit returns how much more a sale is booked to have brought than its limit.
func (s *Sent) pastLimit() kernel.Decimal {
	past := s.Value.Amount().Sub(s.Filled.Decimal().Mul(s.Limit.Amount()))
	if past.Sign() < 0 {
		return kernel.Decimal{}
	}
	return past
}

// maybeBrought returns what the units of a sale that the broker's list has filled and nobody
// booked brought at the most, and whether the list tells: it has an average price then, and
// no cancel's confirmation says that more is filled.
func (s *Sent) maybeBrought(found []*ReportedOrder) (kernel.Decimal, bool) {
	if s.Side != SideSell || len(found) != 1 || found[0].Average.Sign() <= 0 || !found[0].Average.Currency().Equal(s.Limit.Currency()) ||
		s.Filled.Add(s.Pending).Cmp(found[0].Filled) > 0 {
		return kernel.Decimal{}, false
	}
	return found[0].Filled.Decimal().Mul(found[0].Average.Amount()).Sub(s.Value.Amount()), true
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
		n := numbers{
			need: held.Units[in].Decimal(), booked: b.Holds.Units[in].Decimal(), has: f.Units[in].Decimal(), open: b.mayHaveSold(f, allow, in),
		}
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
		n := numbers{need: left.Cash[c], booked: b.Holds.Cash[c], has: has.Cash[c], open: b.mayHaveBought(f, allow, c)}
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

// mayHaveBought returns what the account may have spent on open buys whose fills only its
// units show so far: neither the broker's list nor an event has them. It is what the units it
// has and nothing explains cost at the orders' limits, with their fees.
func (b *Books) mayHaveBought(f *Figures, allow *allowance, c kernel.Currency) kernel.Decimal {
	var spent kernel.Decimal
	extra := map[ledger.Instrument]kernel.Decimal{}
	for i := range b.Sent {
		s := &b.Sent[i]
		if !s.Open || s.Side != SideBuy || !s.Limit.Currency().Equal(c) {
			continue
		}
		if _, seen := extra[s.Instrument]; !seen {
			extra[s.Instrument] = f.Units[s.Instrument].Decimal().Sub(b.Holds.Units[s.Instrument].Decimal()).Sub(leewayOf(allow.units, s.Instrument).more)
		}
		if n := lesser(extra[s.Instrument], s.Quantity.Sub(s.Filled).Decimal()); n.Sign() > 0 {
			extra[s.Instrument] = extra[s.Instrument].Sub(n)
			spent = spent.Add(n.Mul(s.Limit.Amount())).Add(b.feeFor(s))
		}
	}
	return spent
}

// mayHaveSold returns how many units of the instrument may have gone by open sales whose
// fills only the account's cash shows so far, as mayHaveBought does the other way round.
func (b *Books) mayHaveSold(f *Figures, allow *allowance, in ledger.Instrument) kernel.Decimal {
	var sold kernel.Decimal
	for i := range b.Sent {
		s := &b.Sent[i]
		if !s.Open || s.Side != SideSell || s.Instrument != in {
			continue
		}
		c := s.Limit.Currency()
		if f.Cash[c].Amount().Sub(b.Holds.Cash[c]).Cmp(leewayOf(allow.cash, c).more) > 0 {
			sold = sold.Add(s.Quantity.Sub(s.Filled).Decimal())
		}
	}
	return sold
}

// numbers are of one instrument or currency of an account: what its fiefs need of it, what
// is booked on it and what the broker says it has. open is how much of it an open order
// may have taken, by what came for it, that nobody has reported.
type numbers struct{ need, booked, has, open kernel.Decimal }

// compare returns a difference of the kind short for each of the fiefs when the account has
// less than they need, and else other, when the ledger and the broker differ at all.
func (n *numbers) compare(l *leeway, other *Difference, short DifferenceKind, each func(func(fiefs.ID))) []Difference {
	d := *other
	d.Ledger, d.Broker = n.booked, n.has
	if !n.lacks(l) {
		if !l.differs(n.booked, n.has) {
			return nil
		}
		return []Difference{d}
	}
	var out []Difference
	d.Kind, d.Ledger, d.Known = short, n.need, n.known(l)
	each(func(fief fiefs.ID) {
		d.Fief = fief
		out = append(out, d)
	})
	return out
}

// lacks says whether the account has less than its fiefs need, by the broker's figure or by
// the ledger. Where the ledger has too little and the broker enough, the ledger lacks
// something, such as a deposit that isn't imported yet, and no fief is short. What was booked
// lately may not be in the figure, though, and then it may only look like enough.
func (n *numbers) lacks(l *leeway) bool {
	if n.need.Sign() <= 0 {
		return false
	}
	return l.short(n.need, n.has) || (n.need.Cmp(n.booked) > 0 && !l.covers(n.need, n.has))
}

// known says whether nothing on its way can end what the account lacks, since the ledger has
// too little as well. When the figure may only look like enough, the ledger is right about it
// if the figure is just what it says, with all that was booked lately or with none. With any
// other figure nobody can tell yet, nor when a fill on its way of an open order would explain it.
func (n *numbers) known(l *leeway) bool {
	if n.need.Cmp(n.booked) <= 0 {
		return false
	}
	return l.short(n.need, n.has.Add(n.open)) || n.has.Equal(n.booked) || n.has.Equal(n.booked.Sub(l.late))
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
