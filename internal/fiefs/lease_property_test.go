package fiefs_test

import (
	"fmt"
	"slices"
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
// BreachPastLease, that a release that does reports it, and that a repeated
// fill changes nothing (P-12, P-13, P-25).
func TestBudgetInvariantsHoldOverRandomSequences(t *testing.T) {
	t.Parallel()
	r := &rng{state: propertySeed}
	for c := range propertyCases {
		b := newBudget(t)
		h := &history{}
		for step := range propertySteps {
			op := r.intn(opCount)
			got := randomStep(t, r, &b, op, h, fmt.Sprintf("r-%d-%d", c, step))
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
		return fillOf(t, r, b, op, h.pick(r), h)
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
		next, err = b.Reserve(id, r.grosze(t, 300_000))
	} else {
		next, err = b.ReserveSale(id, &fiefs.SaleReservation{Instrument: testa(t), Units: units(int64(r.intn(20))), Limit: r.grosze(t, 20_000), Fee: r.grosze(t, 2_000)})
	}
	if err != nil {
		return *b
	}
	return next
}

// fillOf books a random fill, a buy's or a sale's, to reservation id, and
// returns what it led to, b when it cannot be booked. It records the fill in
// h, for opRepeat to book again.
func fillOf(t *testing.T, r *rng, b *fiefs.Budget, op int, id fiefs.ReservationID, h *history) outcome {
	t.Helper()
	n := units(int64(r.intn(20)))
	var book func(*fiefs.Budget) (fiefs.Budget, fiefs.Booking, error)
	if op == opCommit {
		p := &fiefs.Purchase{ID: fillID(), Instrument: testa(t), Units: n, Cost: r.grosze(t, 150_000), Fee: r.grosze(t, 1_000)}
		book = func(b *fiefs.Budget) (fiefs.Budget, fiefs.Booking, error) { return b.Commit(id, p) }
	} else {
		s := &fiefs.Sale{ID: fillID(), Instrument: testa(t), Units: n, LotsCost: r.grosze(t, 150_000), Proceeds: r.grosze(t, 250_000), Fee: r.grosze(t, 1_000)}
		book = func(b *fiefs.Budget) (fiefs.Budget, fiefs.Booking, error) { return b.Sell(id, s) }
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
	if msg := negative(after); msg != "" {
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
		if over != slices.Contains(got.booking.Breaches, fiefs.BreachPastLease) {
			return "usage " + after.Used().String() + " against the lease and breaches " + fmt.Sprint(got.booking.Breaches) + " disagree"
		}
	case got.released != nil:
		if (over && rose) != slices.Contains(got.released.Breaches, fiefs.BreachPastLease) {
			return "a release's usage " + after.Used().String() + " against the lease and breaches " + fmt.Sprint(got.released.Breaches) + " disagree"
		}
	case over && rose:
		return "a request took the usage " + after.Used().String() + " past the lease " + after.Lease().Amount().String()
	}
	return ""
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

// negative says which part of b is negative, or "".
func negative(b *fiefs.Budget) string {
	u := b.Usage()
	for name, m := range map[string]kernel.Money{
		"reserved": u.Reserved, "cost": u.Cost, "shortfall": u.Shortfall, "available": b.Available(),
	} {
		if m.Sign() < 0 {
			return name + " is negative: " + m.String()
		}
	}
	reservations := b.Reservations()
	for i := range reservations {
		if res := &reservations[i]; res.Notional.Sign() < 0 || res.Units.Sign() < 0 || res.FeePaid.Sign() < 0 {
			return "reservation " + string(res.ID) + " is negative"
		}
	}
	for _, q := range b.Holdings() {
		if q.Sign() <= 0 {
			return "a holding of no units is kept"
		}
	}
	return ""
}
