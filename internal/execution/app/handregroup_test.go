package app

import (
	"fmt"
	"maps"
	"math/bits"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// lot is a set of the units an order bought, one bit for each. Every unit has its own price and fee, so
// two lots never cost the same.
type lot uint8

func (l lot) String() string {
	var out strings.Builder
	for i := range 8 {
		if l&(1<<i) != 0 {
			fmt.Fprint(&out, i+1)
		}
	}
	return out.String()
}

// regrouping is one order of units, an import that brings them in lots, and an owner who answers every
// question truthfully.
type regrouping struct {
	t     *testing.T
	units int
	in    ledger.Instrument
	pln   kernel.Currency
	day   kernel.Date
	// nearly has the owner also say yes where that is only nearly true (books.near), and otherwise
	// they leave such a question open.
	nearly bool
	// early has the next import also come before they answered everything.
	early bool
}

func newRegrouping(t *testing.T, units int) *regrouping {
	t.Helper()
	pln, err := kernel.ParseCurrency("PLN")
	if err != nil {
		t.Fatal(err)
	}
	isin, err := ledger.ParseISIN("XS0000000009")
	if err != nil {
		t.Fatal(err)
	}
	day, err := kernel.NewDate(2026, 3, 4)
	if err != nil {
		t.Fatal(err)
	}
	return &regrouping{t: t, units: units, in: ledger.Instrument{ISIN: isin, Symbol: "SYNF"}, pln: pln, day: day}
}

func (r *regrouping) money(grosze int64) kernel.Money {
	return kernel.NewMoney(kernel.NewDecimal(grosze, 2), r.pln)
}

// trade is the lot as the import has it.
func (r *regrouping) trade(l lot) *execution.ImportedTrade {
	total, fee := int64(0), int64(0)
	for i := range 8 {
		if l&(1<<i) != 0 {
			total, fee = total+10000+1<<i, fee+100+1<<i
		}
	}
	return &execution.ImportedTrade{
		ID: fiefs.FillID(l.String()), Instrument: r.in, Side: execution.SideBuy, Date: r.day,
		Quantity: kernel.NewQuantity(kernel.NewDecimal(int64(bits.OnesCount8(uint8(l))), 0)), Total: r.money(total), Fee: r.money(fee),
	}
}

// books is what is stored of the order, and what of it is true: the lot each fill was booked for.
type books struct {
	fills   []HandFill
	of      []lot
	answers []HandAnswer
	notes   map[noteKey]string
	said    []string
	// near says that a yes was only nearly true: some units of the transaction were lost ones, and
	// some new. Then it can't be told which units are booked, only that they aren't more than the
	// order has.
	near bool
	// seen are all units that an import had.
	seen lot
}

func (s *books) clone() *books {
	out := &books{fills: slices.Clone(s.fills), of: slices.Clone(s.of), answers: slices.Clone(s.answers), notes: map[noteKey]string{}, said: slices.Clone(s.said), near: s.near, seen: s.seen}
	maps.Copy(out.notes, s.notes)
	return out
}

// booked are the units that a fill was booked for.
func (s *books) booked() lot {
	var out lot
	for _, l := range s.of {
		out |= l
	}
	return out
}

// book is what HandOrders reads while the import has the lots.
func (r *regrouping) book(s *books, lots []lot) *handBook {
	b := &handBook{fills: s.fills, answers: s.answers, notes: s.notes, trades: map[fiefs.FillID]*execution.ImportedTrade{}}
	for _, l := range lots {
		b.trades[fiefs.FillID(l.String())] = r.trade(l)
	}
	i := &execution.Intent{Request: execution.Request{ID: "a", Fief: "fief-1", Instrument: r.in, Side: execution.SideBuy, Quantity: kernel.NewQuantity(kernel.NewDecimal(int64(r.units), 0)), Limit: r.money(100000)}}
	if o := b.handOrderOf(i); o.Quantity.Sign() > 0 {
		o.Sent, o.Placed = r.day, r.day
		o.Asked = b.asked()["a"]
		b.open = append(b.open, o)
	}
	return b
}

// take books the lot l as the transaction of the match, and fails when a unit of it is booked already.
func (r *regrouping) take(s *books, m execution.HandMatch, l lot, as *execution.ImportedTrade) string {
	if both := s.booked() & l; both != 0 && !s.near {
		return fmt.Sprintf("books %s, of which %s is booked already", l, both)
	}
	want := r.trade(l)
	s.fills, s.of = append(s.fills, HandFill{HandMatch: m, Import: *as}), append(s.of, l)
	if s.near {
		return ""
	}
	if !as.Quantity.Equal(want.Quantity) || !as.Total.Equal(want.Total) || !as.Fee.Equal(want.Fee) {
		return fmt.Sprintf("books %s for %s, fee %s, want %s for %s, fee %s", as.Quantity, as.Total, as.Fee, want.Quantity, want.Total, want.Fee)
	}
	return ""
}

// settle matches what the import has, as HandOrders.Match does, and returns what is asked now.
func (r *regrouping) settle(s *books, lots []lot) (held []execution.HeldTrade, wrong string) { //nolint:nonamedreturns // they say which is which
	b := r.book(s, lots)
	found := b.match()
	for _, m := range found.Fills {
		if wrong = r.take(s, m, lotOf(m.Trade), b.trades[m.Trade]); wrong != "" {
			return nil, "unasked, it " + wrong
		}
	}
	for i := range found.Held {
		s.notes[noteKey{eventHeld, found.Held[i].HandMatch}] = string(found.Held[i].Why)
	}
	return found.Held, ""
}

func lotOf(id fiefs.FillID) lot {
	var out lot
	for _, c := range string(id) {
		out |= 1 << (c - '1')
	}
	return out
}

// truth is the owner's answer to a question about the lot l, of which the units booked are fills
// already, and whether it is all true: a lot may have some of the lost units and some new ones.
func truth(why execution.HeldWhy, l, missing, booked lot) (is, exact bool) { //nolint:nonamedreturns // they say which is which
	switch {
	case !ofLost(why):
		return true, true // all that the import has is of this order
	case l&booked == 0:
		return false, true
	case why == execution.HeldLost:
		return true, l&^missing == 0
	}
	return true, l&missing == missing
}

// answer does what HandOrders.Answer does with the owner's answer.
func (r *regrouping) answer(s *books, lots []lot, h *execution.HeldTrade, is bool) string {
	b := r.book(s, lots)
	a := HandAnswer{HandMatch: h.HandMatch, Is: is, Lost: ofLost(h.Why)}
	if a.Lost {
		a.InsteadOf = b.about(&a)
	}
	s.said = append(s.said, fmt.Sprintf("%s %s: %t", h.Trade, h.Why, is))
	if !is || h.Why == execution.HeldLost {
		s.answers = append(s.answers, a)
		return ""
	}
	t, ok := b.bookable(&a.HandMatch, h.Why)
	if !ok {
		return "" // refused, and nothing is kept
	}
	s.answers = append(s.answers, a)
	l := lotOf(h.Trade)
	if h.Why == execution.HeldMerged {
		l &^= s.booked()
	}
	return r.take(s, h.HandMatch, l, t)
}

// answered has the owner answer what is asked, in every order, and calls then with each outcome.
// It returns what went wrong first.
func (r *regrouping) answered(s *books, lots []lot, then func(*books) string) string {
	held, wrong := r.settle(s, lots)
	if wrong != "" {
		return s.tell(wrong)
	}
	if len(held) == 0 {
		if wrong := r.wrong(s, lots); wrong != "" {
			return s.tell(wrong)
		}
		return then(s)
	}
	return r.answers(s, lots, held, then)
}

// answers is answered once it is known what is held.
func (r *regrouping) answers(s *books, lots []lot, held []execution.HeldTrade, then func(*books) string) string {
	open, missing := true, s.booked()&^r.present(s, lots)
	for i := range held {
		is, exact := truth(held[i].Why, lotOf(held[i].Trade), missing, s.booked())
		if !exact && !r.nearly {
			continue
		}
		open = false
		next := s.clone()
		next.near = s.near || !exact
		if wrong := r.answer(next, lots, &held[i], is); wrong != "" {
			return next.tell(wrong)
		}
		if wrong := r.answered(next, lots, then); wrong != "" {
			return wrong
		}
	}
	if open || r.early {
		return then(s)
	}
	return ""
}

func (s *books) tell(wrong string) string { return strings.Join(s.said, ", ") + ": " + wrong }

// present are the booked units that the import has, under any name.
func (r *regrouping) present(s *books, lots []lot) lot {
	b, out := r.book(s, lots), lot(0)
	for i := range s.fills {
		for _, id := range b.names(&s.fills[i]) {
			if b.has(id) {
				out |= lotOf(id)
			}
		}
	}
	return out
}

// wrong says what of the order's books isn't as the import has it, once nothing is asked.
func (r *regrouping) wrong(s *books, lots []lot) string {
	known, units := lot(0), kernel.Quantity{}
	for _, l := range lots {
		known |= l
	}
	total, fee := r.money(0), r.money(0)
	for i := range s.fills {
		f := &s.fills[i].Import
		units, total, fee = units.Add(f.Quantity), r.sum(total, f.Total), r.sum(fee, f.Fee)
	}
	if s.near {
		if all := r.trade(s.seen).Quantity; units.Cmp(all) > 0 {
			return fmt.Sprintf("booked %s units, and there are %s", units, all)
		}
		return ""
	}
	if known|s.booked() == 0 {
		return ""
	}
	if known&^s.booked() != 0 {
		return fmt.Sprintf("nothing is asked, and %s isn't booked", known&^s.booked())
	}
	if want := r.trade(s.booked()); !units.Equal(want.Quantity) || !total.Equal(want.Total) || !fee.Equal(want.Fee) {
		return fmt.Sprintf("booked %s for %s, fee %s, want %s for %s, fee %s", units, total, fee, want.Quantity, want.Total, want.Fee)
	}
	return ""
}

func (r *regrouping) sum(a, b kernel.Money) kernel.Money {
	r.t.Helper()
	out, err := a.Add(b)
	if err != nil {
		r.t.Fatal(err)
	}
	return out
}

// run brings the imports one after another, each answered in full, and says what goes wrong.
func (r *regrouping) run(imports ...[]lot) string {
	var next func(int) func(*books) string
	next = func(i int) func(*books) string {
		return func(s *books) string {
			if i == len(imports) {
				return ""
			}
			s = s.clone()
			s.said = append(s.said, fmt.Sprintf("imports %v", imports[i]))
			for _, l := range imports[i] {
				s.seen |= l
			}
			return r.answered(s, imports[i], next(i+1))
		}
	}
	return next(0)(&books{notes: map[noteKey]string{}})
}

// groupings are all the ways an import can have the units, or some of them, in lots.
func groupings(units int) [][]lot {
	out := [][]lot{nil}
	for i := range units {
		var more [][]lot
		for _, g := range out {
			more = append(more, g, append(slices.Clone(g), 1<<i))
			for j := range g {
				with := slices.Clone(g)
				with[j] |= 1 << i
				more = append(more, with)
			}
		}
		out = more
	}
	return out
}

// TestRegroupedParts checks for every way an import can have an order's units, whole or in parts,
// all of them or some, and for every way the next import has them, that whatever the order in
// which the owner answers, each unit is booked once, for what it cost and its fee, and never
// while something is asked that could make it another. More imports are samples.
func TestRegroupedParts(t *testing.T) {
	t.Parallel()
	for units := 2; units <= 4; units++ {
		r, all := newRegrouping(t, units), groupings(units)
		r.nearly = true
		for _, first := range all {
			for _, second := range all {
				r.check(first, second)
			}
		}
	}
	random := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // the same samples each time
	for _, tt := range []struct {
		units, imports, samples int
		early                   bool
	}{{3, 3, 1000, true}, {3, 5, 1000, false}, {4, 4, 500, false}} {
		r, all := newRegrouping(t, tt.units), groupings(tt.units)
		r.early = tt.early
		for range tt.samples {
			imports := make([][]lot, 0, tt.imports)
			for range tt.imports {
				imports = append(imports, all[random.IntN(len(all))])
			}
			r.check(imports...)
		}
	}
}

// check fails the test when the imports, one after another, leave the order's books wrong.
func (r *regrouping) check(imports ...[]lot) {
	r.t.Helper()
	if wrong := r.run(imports...); wrong != "" {
		r.t.Fatalf("of %d units: %s", r.units, wrong)
	}
}

// TestRegroupedPartsThatWereBookedTwice has the smallest cases that TestRegroupedParts found.
func TestRegroupedPartsThatWereBookedTwice(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		units   int
		early   bool
		imports [][]lot
	}{
		"a lost unit in a new transaction, beside one like it":  {3, false, [][]lot{{0b100}, {0b101, 0b010}}},
		"two lost, after one of them came back with a new unit": {4, false, [][]lot{{0b0100, 0b1000}, {0b0101, 0b1000}, {0b0101, 0b1010}}},
		"a transaction that was no lost one, then is":           {3, true, [][]lot{{0b010}, {0b001}, {0b011}, {0b001, 0b010}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newRegrouping(t, tt.units)
			r.early = tt.early
			r.check(tt.imports...)
		})
	}
}
