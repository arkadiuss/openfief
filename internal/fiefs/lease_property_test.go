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
// reservations, sale reservations, fills, sales, releases, top-ups and lease
// changes, some of them refused, and checks after every step that nothing is
// negative, that nothing the fief asks for takes its usage past the lease,
// and that a fill that does is booked with BreachPastLease (P-12, P-13).
func TestBudgetInvariantsHoldOverRandomSequences(t *testing.T) {
	t.Parallel()
	r := &rng{state: propertySeed}
	for c := range propertyCases {
		b := newBudget(t)
		var ids []fiefs.ReservationID
		for step := range propertySteps {
			op := r.intn(opCount)
			next, booking := randomStep(t, r, &b, op, &ids, fmt.Sprintf("r-%d-%d", c, step))
			if msg := brokenInvariant(&b, &next, booking); msg != "" {
				t.Fatalf("seed %d, case %d, step %d (op %d): %s", propertySeed, c, step, op, msg)
			}
			b = next
		}
	}
}

// The operations randomStep draws from.
const (
	opReserve = iota
	opReserveSale
	opCommit
	opSell
	opRelease
	opTopUp
	opChangeLease
	opCount
)

// randomStep applies one random operation to b and returns the budget it
// leads to, or b itself when the operation is refused, with a fill's booking.
// Amounts are drawn so that some operations are refused and some fills breach.
func randomStep(t *testing.T, r *rng, b *fiefs.Budget, op int, ids *[]fiefs.ReservationID, fresh string) (fiefs.Budget, *fiefs.Booking) {
	t.Helper()
	pick := func() fiefs.ReservationID {
		if len(*ids) == 0 {
			return "none"
		}
		return (*ids)[r.intn(len(*ids))]
	}
	keep := func(next fiefs.Budget, err error) fiefs.Budget {
		if err != nil {
			return *b
		}
		return next
	}
	keep2 := func(next fiefs.Budget, _ kernel.Money, err error) fiefs.Budget { return keep(next, err) }
	switch op {
	case opReserve, opReserveSale:
		id := fiefs.ReservationID(fresh)
		*ids = append(*ids, id)
		return request(t, r, b, op, id), nil
	case opCommit, opSell:
		return fillOf(t, r, b, op, pick())
	case opRelease:
		return keep2(b.Release(pick())), nil
	case opTopUp:
		return keep2(b.TopUp(r.grosze(t, 50_000))), nil
	default:
		l, err := fiefs.NewLease(r.grosze(t, 1_000_000))
		if err != nil {
			return *b, nil
		}
		return keep(b.ChangeLease(l)), nil
	}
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
// returns the budget it leads to and its booking, or b and nil when it cannot
// be booked.
func fillOf(t *testing.T, r *rng, b *fiefs.Budget, op int, id fiefs.ReservationID) (fiefs.Budget, *fiefs.Booking) {
	t.Helper()
	n := units(int64(r.intn(20)))
	var next fiefs.Budget
	var booking fiefs.Booking
	var err error
	if op == opCommit {
		next, booking, err = b.Commit(id, &fiefs.Purchase{Instrument: testa(t), Units: n, Cost: r.grosze(t, 150_000), Fee: r.grosze(t, 1_000)})
	} else {
		next, booking, err = b.Sell(id, &fiefs.Sale{Instrument: testa(t), Units: n, LotsCost: r.grosze(t, 150_000), Proceeds: r.grosze(t, 250_000), Fee: r.grosze(t, 1_000)})
	}
	if err != nil {
		return *b, nil
	}
	return next, &booking
}

// brokenInvariant says what is wrong with the step from before to after, or
// "". booking is the step's, when it booked a fill.
func brokenInvariant(before, after *fiefs.Budget, booking *fiefs.Booking) string {
	if msg := negative(after); msg != "" {
		return msg
	}
	used, lease := after.Used().Amount(), after.Lease().Amount().Amount()
	over := used.Cmp(lease) > 0
	switch {
	case booking != nil:
		if over != slices.Contains(booking.Breaches, fiefs.BreachPastLease) {
			return "usage " + after.Used().String() + " against the lease and breaches " + fmt.Sprint(booking.Breaches) + " disagree"
		}
	case over && used.Cmp(before.Used().Amount()) > 0:
		return "a request took the usage " + after.Used().String() + " past the lease " + after.Lease().Amount().String()
	}
	if !over && !used.Add(after.Available().Amount()).Equal(lease) {
		return "usage plus available is not the lease"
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
		if res := &reservations[i]; res.Notional.Sign() < 0 || res.Units.Sign() < 0 {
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
