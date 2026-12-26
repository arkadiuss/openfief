package fiefs_test

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// Property tests draw synthetic sequences from a seeded generator, so every
// run checks the same sequences and a failure names the seed, sequence and
// step that broke.
const (
	propertySeed  = 20261222
	propertyCases = 300
	propertySteps = 60
)

// rng is splitmix64: a tiny deterministic generator, so the tests need no
// math/rand and no wall clock.
type rng struct{ state uint64 }

func (r *rng) next() uint64 {
	r.state += 0x9e3779b97f4a7c15
	z := r.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// intn returns a number in [0, n), for n > 0.
func (r *rng) intn(n int) int {
	v := int(r.next() >> 1) // fits a 64-bit int
	return v % n
}

// fees returns one of the tests' fee schedules: none, or 0.1% of an
// execution's value with a 10 PLN minimum.
func (r *rng) fees() feeTable {
	if r.intn(2) == 0 {
		return noFees()
	}
	return minFee()
}

// grosze returns between 0.00 and max-0.01 PLN, in grosze.
func (r *rng) grosze(t *testing.T, maxGrosze int) kernel.Money {
	t.Helper()
	return kernel.NewMoney(kernel.NewDecimal(int64(r.intn(maxGrosze)), -2), currency(t, "PLN"))
}

// TestBudgetInvariantsHoldOverRandomSequences applies random sequences of
// reservations, sale reservations, fills, sales (some of more units than the
// fief holds), repeated fills, releases, releases of what a cancel left
// unfilled, top-ups and lease changes, some of them refused, and checks after
// every step that nothing is negative, that nothing the fief asks for takes
// its usage past the lease, that a fill that does is booked with
// BreachPastLease, that a release never raises the usage, and that a repeated
// fill changes nothing (D-236, D-237, D-241, D-249).
func TestBudgetInvariantsHoldOverRandomSequences(t *testing.T) {
	t.Parallel()
	r := &rng{state: propertySeed}
	for c := range propertyCases {
		b := newBudget(t)
		h := &history{}
		for step := range propertySteps {
			op := r.intn(opCount)
			got := randomStep(t, r, &b, op, h, fmt.Sprintf("r-%d-%d", c, step))
			if msg := releaseRaises(t, &b); msg != "" {
				t.Fatalf("seed %d, case %d, before step %d: %s", propertySeed, c, step, msg)
			}
			if msg := brokenInvariant(t, &b, &got); msg != "" {
				t.Fatalf("seed %d, case %d, step %d (op %d): %s", propertySeed, c, step, op, msg)
			}
			b = got.next
		}
	}
}

// The operations randomStep draws from.
const (
	opReserve = iota
	opReserveSale
	opCommit
	opSell
	opRepeat
	opRelease
	opReleaseUnfilled
	opTopUp
	opChangeLease
	opCount
)

// history is what a random sequence made so far: its reservations' IDs and
// its last fill, which opRepeat books again.
type history struct {
	ids  []fiefs.ReservationID
	last func(*fiefs.Budget) (fiefs.Budget, fiefs.Booking, error)
}

// outcome is what one random step led to: the budget, and the booking of a
// fill or what a release released.
type outcome struct {
	next     fiefs.Budget
	booking  *fiefs.Booking
	released *fiefs.Released
	repeated bool
}

// randomStep applies one random operation to b and returns what it led to,
// b itself when the operation is refused. Amounts are drawn so that some
// operations are refused and some fills breach.
func randomStep(t *testing.T, r *rng, b *fiefs.Budget, op int, h *history, fresh string) outcome {
	t.Helper()
	switch op {
	case opReserve, opReserveSale:
		id := fiefs.ReservationID(fresh)
		h.ids = append(h.ids, id)
		return outcome{next: request(t, r, b, op, id)}
	case opCommit, opSell:
		return fillOf(t, r, b, op, h.pick(r), h, fiefs.FillID("exec-"+fresh))
	case opRepeat:
		return repeat(b, h)
	case opRelease, opReleaseUnfilled:
		return releaseOf(t, r, b, op, h.pick(r))
	}
	return leaseOp(t, r, b, op)
}

// pick returns one of the sequence's reservations, or one that never was.
func (h *history) pick(r *rng) fiefs.ReservationID {
	if len(h.ids) == 0 {
		return "none"
	}
	return h.ids[r.intn(len(h.ids))]
}

// repeat books the sequence's last fill again.
func repeat(b *fiefs.Budget, h *history) outcome {
	if h.last == nil {
		return outcome{next: *b}
	}
	next, booking, err := h.last(b)
	if err != nil {
		return outcome{next: *b}
	}
	return outcome{next: next, booking: &booking, repeated: true}
}

// releaseOf ends reservation id, or releases a random unfilled part of it.
func releaseOf(t *testing.T, r *rng, b *fiefs.Budget, op int, id fiefs.ReservationID) outcome {
	t.Helper()
	var next fiefs.Budget
	var released fiefs.Released
	var err error
	if op == opRelease {
		next, released, err = b.Release(id)
	} else {
		next, released, err = b.ReleaseUnfilled(id, &fiefs.Unfilled{Units: units(int64(r.intn(20))), Notional: r.grosze(t, 300_000)})
	}
	if err != nil {
		return outcome{next: *b}
	}
	return outcome{next: next, released: &released}
}

// leaseOp tops the budget up or changes its lease, at random amounts.
func leaseOp(t *testing.T, r *rng, b *fiefs.Budget, op int) outcome {
	t.Helper()
	var next fiefs.Budget
	var err error
	if op == opTopUp {
		next, _, err = b.TopUp(r.grosze(t, 50_000))
	} else {
		var l fiefs.Lease
		if l, err = fiefs.NewLease(r.grosze(t, 1_000_000)); err == nil {
			next, err = b.ChangeLease(l)
		}
	}
	if err != nil {
		return outcome{next: *b}
	}
	return outcome{next: next}
}

// request makes a random reservation, a buy's or a sale's, under id, and
// returns the budget it leads to, or b when it is refused.
func request(t *testing.T, r *rng, b *fiefs.Budget, op int, id fiefs.ReservationID) fiefs.Budget {
	t.Helper()
	var next fiefs.Budget
	var err error
	if op == opReserve {
		next, err = b.Reserve(id, &fiefs.BuyReservation{Instrument: testa(t), Units: units(int64(r.intn(20))), Limit: r.grosze(t, 20_000), Fee: r.grosze(t, 2_000)}, r.fees())
	} else {
		next, err = b.ReserveSale(id, &fiefs.SaleReservation{Instrument: testa(t), Units: units(int64(r.intn(20))), Limit: r.grosze(t, 20_000), Fee: r.grosze(t, 2_000)}, r.fees())
	}
	if err != nil {
		return *b
	}
	return next
}

// fillOf books a random fill, a buy's or a sale's, to reservation id, and
// returns what it led to, b when it cannot be booked. It records the fill in
// h, for opRepeat to book again.
func fillOf(t *testing.T, r *rng, b *fiefs.Budget, op int, id fiefs.ReservationID, h *history, fill fiefs.FillID) outcome {
	t.Helper()
	n := units(int64(r.intn(20)))
	var book func(*fiefs.Budget) (fiefs.Budget, fiefs.Booking, error)
	if op == opCommit {
		p := &fiefs.Purchase{ID: fill, Instrument: testa(t), Units: n, Price: r.grosze(t, 20_000), Cost: r.grosze(t, 150_000), Fee: r.grosze(t, 1_000)}
		fees := r.fees()
		book = func(b *fiefs.Budget) (fiefs.Budget, fiefs.Booking, error) { return b.Commit(id, p, fees) }
	} else {
		s := &fiefs.Sale{ID: fill, Instrument: testa(t), Units: n, Price: r.grosze(t, 20_000), LotsCost: r.grosze(t, 150_000), Proceeds: r.grosze(t, 250_000), Fee: r.grosze(t, 1_000)}
		fees := r.fees()
		book = func(b *fiefs.Budget) (fiefs.Budget, fiefs.Booking, error) { return b.Sell(id, s, fees) }
	}
	next, booking, err := book(b)
	if err != nil {
		return outcome{next: *b}
	}
	h.last = book
	return outcome{next: next, booking: &booking}
}

// brokenInvariant says what is wrong with the step from before to what it
// led to, or "".
func brokenInvariant(t *testing.T, before *fiefs.Budget, got *outcome) string {
	t.Helper()
	after := &got.next
	if msg := negative(t, after); msg != "" {
		return msg
	}
	used, lease := after.Used().Amount(), after.Lease().Amount().Amount()
	over := used.Cmp(lease) > 0
	rose := used.Cmp(before.Used().Amount()) > 0
	if msg := wrongReport(t, before, got, over, rose); msg != "" {
		return msg
	}
	if !over && !used.Add(after.Available().Amount()).Equal(lease) {
		return "usage plus available is not the lease"
	}
	return ""
}

// wrongReport says how the step's report disagrees with what it did to the
// usage, over the lease or not and raised or not, or "".
func wrongReport(t *testing.T, before *fiefs.Budget, got *outcome, over, rose bool) string {
	t.Helper()
	after := &got.next
	switch {
	case got.repeated:
		return changedByRepeat(t, before, got)
	case got.booking != nil:
		if misreported(got.booking, over && rose) {
			return "usage " + after.Used().String() + " against the lease and breaches " + fmt.Sprint(got.booking.Breaches) + " disagree"
		}
	case got.released != nil:
		if rose {
			return "a release raised the usage to " + after.Used().String()
		}
	case over && rose:
		return "a request took the usage " + after.Used().String() + " past the lease " + after.Lease().Amount().String()
	}
	return ""
}

// misreported says whether the fill of booking doesn't say that it took the usage further past
// the lease, or says it wrongly. One that did by its fee alone may say only that (D-247).
func misreported(booking *fiefs.Booking, further bool) bool {
	if slices.Contains(booking.Breaches, fiefs.BreachPastLease) {
		return !further
	}
	return further && !slices.Contains(booking.Breaches, fiefs.BreachFeePastReservation)
}

// changedByRepeat says how a repeated fill changed the budget, which it
// must not, or "".
func changedByRepeat(t *testing.T, before *fiefs.Budget, got *outcome) string {
	t.Helper()
	after := &got.next
	if !got.booking.Repeated || got.booking.Breached() || !after.Used().Equal(before.Used()) || !after.Units(testa(t)).Equal(before.Units(testa(t))) {
		return "a repeated fill changed the budget"
	}
	return ""
}

// negative says which part of b is negative, or what exit-fee reserve it
// keeps for a holding of no units, or "".
func negative(t *testing.T, b *fiefs.Budget) string {
	t.Helper()
	u := b.Usage()
	for name, m := range map[string]kernel.Money{
		"reserved": u.Reserved, "cost": u.Cost, "exit-fee reserve": u.ExitReserve, "shortfall": u.Shortfall, "available": b.Available(),
	} {
		if m.Sign() < 0 {
			return name + " is negative: " + m.String()
		}
	}
	reservations := b.Reservations()
	for i := range reservations {
		if res := &reservations[i]; res.Notional.Sign() < 0 || res.Units.Sign() < 0 || res.Exit.Sign() < 0 {
			return "reservation " + string(res.ID) + " is negative"
		}
	}
	return emptyHolding(t, b)
}

// emptyHolding says what b keeps of a holding of no units, units or an
// exit-fee reserve, or "".
func emptyHolding(t *testing.T, b *fiefs.Budget) string {
	t.Helper()
	for _, q := range b.Holdings() {
		if q.Sign() <= 0 {
			return "a holding of no units is kept"
		}
	}
	if b.Units(testa(t)).IsZero() && !b.ExitReserve(testa(t)).IsZero() {
		return "an exit-fee reserve is kept for a holding of no units"
	}
	return ""
}

// releaseRaises tries, on b, the release of every reservation it holds and
// of a range of unfilled quantities of each, none, one, a few and more than
// any reservation holds, with an unfilled notional of none, a little and more
// than any reservation holds, under each of the tests' fee schedules, and says
// which one raised the usage or the exit-fee reserve, or "". With the random
// sequences of TestBudgetInvariantsHoldOverRandomSequences it checks that a
// release never raises either, whatever sequence led to the budget.
func releaseRaises(t *testing.T, b *fiefs.Budget) string {
	t.Helper()
	before := levelsOf(b)
	reservations := b.Reservations()
	for i := range reservations {
		id := reservations[i].ID
		if next, _, err := b.Release(id); err == nil {
			if msg := before.raised(&next); msg != "" {
				return "releasing " + string(id) + " " + msg
			}
		}
		if msg := unfilledRaises(t, b, &before, id); msg != "" {
			return msg
		}
	}
	return ""
}

// unfilledRaises tries, on b, releases of a range of unfilled parts of
// reservation id, with every unfilled notional for a buy and every fee
// schedule for a sale, the one part of the release that each reads, and says
// which one raised the usage or the exit-fee reserve, or "".
func unfilledRaises(t *testing.T, b *fiefs.Budget, before *levels, id fiefs.ReservationID) string {
	t.Helper()
	r, _ := b.Reservation(id)
	notionals, schedules := []string{"0", "0.01", "10000"}, []fiefs.FeeSchedule{noFees()}
	if r.Sale {
		notionals, schedules = []string{"0"}, []fiefs.FeeSchedule{noFees(), minFee()}
	}
	for _, n := range []int64{0, 1, 3, 7, 19, 1000} {
		for _, notional := range notionals {
			for _, fees := range schedules {
				next, _, err := b.ReleaseUnfilled(id, &fiefs.Unfilled{Units: units(n), Notional: pln(t, notional)})
				if err != nil {
					continue
				}
				if msg := before.raised(&next); msg != "" {
					return fmt.Sprintf("releasing %d unfilled units (%s PLN) of %s under %v %s", n, notional, id, fees, msg)
				}
			}
		}
	}
	return ""
}

// levels are a budget's usage and all its exit-fee reserve, the holdings' and
// the reservations'.
type levels struct{ used, exit kernel.Decimal }

// levelsOf returns b's levels.
func levelsOf(b *fiefs.Budget) levels {
	u := b.Usage()
	exit := u.ExitReserve.Amount()
	reservations := b.Reservations()
	for i := range reservations {
		exit = exit.Add(reservations[i].Exit.Amount())
	}
	return levels{used: u.Total().Amount(), exit: exit}
}

// raised says how the release that led to after raised the usage or the
// exit-fee reserve above l, or "".
func (l *levels) raised(after *fiefs.Budget) string {
	got := levelsOf(after)
	if got.used.Cmp(l.used) > 0 {
		return "raised the usage to " + got.used.String()
	}
	if got.exit.Cmp(l.exit) > 0 {
		return "raised the exit-fee reserve to " + got.exit.String()
	}
	return ""
}

// TestReleasesNeverRaiseUsage enumerates sequences that end in a cancel: a
// fief that bought its holding with an exit-fee reserve or none reserves a
// sale of some of its units, at a limit and with a fee the agent expects,
// which fit what is available or not, filled by none to a few fills each
// charging a fee and bringing a loss, the cost or a gain, then the release of
// a part, all or more than all of its units as unfilled, then the release of
// the reservation; and a buy reserved, partly filled and released the same
// way. It checks that neither release raises the usage or the exit-fee
// reserve, so a cancel never breaches the lease and never leaks a reserve
// (D-241, D-249).
func TestReleasesNeverRaiseUsage(t *testing.T) {
	t.Parallel()
	sequences := releaseSequences()
	for i := range sequences {
		if msg := sequences[i].releaseRaises(t); msg != "" {
			t.Errorf("%s: %s", &sequences[i], msg)
		}
	}
}

// releaseSequence is one enumerated sequence of TestReleasesNeverRaiseUsage:
// under fee schedule fees, a fief that bought held units for cost PLN and a
// fee of buyFee PLN reserves
// a sale of sell of them at limit with fee (or, when buy is set, a buy of 10
// units at 10 PLN), books a number of fills (fills) of one unit each charging
// fillFee and bringing proceeds per unit, then releases unfilled units.
type releaseSequence struct {
	buy               bool
	fees              feeTable
	held              int64
	cost, buyFee      string
	sell              int64
	limit, fee        string
	fills             int
	fillFee, proceeds string
	unfilled          int64
}

// String names the sequence in a failure.
func (s *releaseSequence) String() string {
	if s.buy {
		return fmt.Sprintf("under %v, buy, %d fills of fee %s, %d unfilled", s.fees, s.fills, s.fillFee, s.unfilled)
	}
	return fmt.Sprintf("under %v, %d held at %s, sale of %d at %s with fee %s, %d fills of fee %s at %s, %d unfilled",
		s.fees, s.held, s.cost, s.sell, s.limit, s.fee, s.fills, s.fillFee, s.proceeds, s.unfilled)
}

// releaseRaises runs the sequence and says which of its releases raised the
// usage or the exit-fee reserve, or "".
func (s *releaseSequence) releaseRaises(t *testing.T) string {
	t.Helper()
	b, ok := s.prepare(t)
	if !ok {
		return ""
	}
	before := levelsOf(&b)
	next, _, err := b.ReleaseUnfilled("r-1", &fiefs.Unfilled{Units: units(s.unfilled), Notional: pln(t, s.unfilledNotional())})
	if err != nil {
		t.Fatal(err)
	}
	if msg := before.raised(&next); msg != "" {
		return "ReleaseUnfilled " + msg
	}
	before = levelsOf(&next)
	next, _, err = next.Release("r-1")
	if err != nil {
		t.Fatal(err)
	}
	if msg := before.raised(&next); msg != "" {
		return "Release " + msg
	}
	return ""
}

// unfilledNotional is what a buy's unfilled units come to at a 10 PLN limit.
func (s *releaseSequence) unfilledNotional() string {
	if !s.buy {
		return "0"
	}
	return strconv.FormatInt(10*s.unfilled, 10)
}

// prepare returns the budget the sequence leads to before its releases, and
// false when the lease refuses its sale reservation, which ends the sequence
// with nothing to release.
func (s *releaseSequence) prepare(t *testing.T) (fiefs.Budget, bool) {
	t.Helper()
	b := newBudget(t)
	if s.buy {
		b = must(t)(b.Reserve("r-1", buyReservation(t, 10, "10", "0"), s.fees))
		for i := range s.fills {
			b, _ = mustBook(t)(b.Commit("r-1", &fiefs.Purchase{ID: fiefs.FillID(fmt.Sprint("buy-", i)), Instrument: testa(t), Units: units(1), Price: pln(t, "10"), Cost: pln(t, "10"), Fee: pln(t, s.fillFee)}, s.fees))
		}
		return b, true
	}
	b = buyWith(t, &b, s.held, s.cost, s.buyFee, s.fees)
	b, err := b.ReserveSale("r-1", saleReservation(t, s.sell, s.limit, s.fee), s.fees)
	if errors.Is(err, fiefs.ErrNotAvailable) {
		return fiefs.Budget{}, false
	}
	b = must(t)(b, err)
	perUnit, err := pln(t, s.cost).Amount().Quo(kernel.NewDecimal(s.held, 0), 2, kernel.RoundDown)
	if err != nil {
		t.Fatal(err)
	}
	for i := range s.fills {
		lots := kernel.NewMoney(perUnit, currency(t, "PLN"))
		sale := &fiefs.Sale{ID: fiefs.FillID(fmt.Sprint("sale-", i)), Instrument: testa(t), Units: units(1), Price: pln(t, s.proceeds), LotsCost: lots, Proceeds: pln(t, s.proceeds), Fee: pln(t, s.fillFee)}
		b, _ = mustBook(t)(b.Sell("r-1", sale, s.fees))
	}
	return b, true
}

// holding is a fief's holding before an enumerated sale: its units, what
// they cost and the fee its buy paid.
type holding struct {
	n         int64
	cost, fee string
}

// releaseSequences enumerates the sequences: under each fee schedule, every
// combination of the holdings, sales and fills below, and every buy. The
// holding of 996 units for 4,980 PLN, bought with the fee schedule's fee,
// uses the whole 5,000 PLN lease with its 10 PLN fee and its 10 PLN exit-fee
// reserve under a fee schedule with a 10 PLN minimum.
func releaseSequences() []releaseSequence {
	var out []releaseSequence
	for _, fees := range []feeTable{noFees(), minFee()} {
		for _, h := range []holding{{10, "1000", "0"}, {996, "4980", "10"}, {990, "4950", "0"}} {
			for _, sell := range []int64{h.n, 4} {
				out = append(out, saleSequences(fees, h, sell)...)
			}
		}
		for fills := range 4 {
			for _, fillFee := range []string{"0", "1", "50"} {
				for _, unfilled := range []int64{0, 1, 3, 2000} {
					out = append(out, releaseSequence{buy: true, fees: fees, fills: fills, fillFee: fillFee, unfilled: unfilled})
				}
			}
		}
	}
	return out
}

// saleSequences enumerates the sales of sell of h's units under fees: every
// limit, fee, number of fills and unfilled part below.
func saleSequences(fees feeTable, h holding, sell int64) []releaseSequence {
	limits, agentFees, unfilled := []string{"0.01", "5", "100"}, []string{"0", "1", "15", "500"}, []int64{0, 1, 3, 2000}
	out := make([]releaseSequence, 0, len(limits)*len(agentFees)*4*len(unfilled)*9)
	for _, limit := range limits {
		for _, fee := range agentFees {
			for fills := range 4 {
				for _, u := range unfilled {
					out = append(out, fillSequences(&releaseSequence{fees: fees, held: h.n, cost: h.cost, buyFee: h.fee, sell: sell, limit: limit, fee: fee, fills: fills, unfilled: u})...)
				}
			}
		}
	}
	return out
}

// fillSequences returns s with every fill fee and proceeds per unit below.
func fillSequences(s *releaseSequence) []releaseSequence {
	out := make([]releaseSequence, 0, 9)
	for _, fillFee := range []string{"0", "1", "20"} {
		for _, proceeds := range []string{"0.5", "5", "200"} {
			next := *s
			next.fillFee, next.proceeds = fillFee, proceeds
			out = append(out, next)
		}
	}
	return out
}
