package fiefs_test

import (
	"fmt"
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
// reservations, fills, releases, sales, top-ups and lease changes, some of
// them refused, and checks after every step that the reserved notional plus
// what is committed (the holdings' cost, fees and losses) never exceeds the
// lease and that nothing is negative (P-12, P-13).
func TestBudgetInvariantsHoldOverRandomSequences(t *testing.T) {
	t.Parallel()
	r := &rng{state: propertySeed}
	for c := range propertyCases {
		b := newBudget(t)
		var ids []fiefs.ReservationID
		for step := range propertySteps {
			op := r.intn(6)
			b = randomStep(t, r, &b, op, &ids, fmt.Sprintf("r-%d-%d", c, step))
			if msg := brokenInvariant(&b); msg != "" {
				t.Fatalf("seed %d, case %d, step %d (op %d): %s", propertySeed, c, step, op, msg)
			}
		}
	}
}

// randomStep applies one random operation to b and returns the budget it
// leads to, or b itself when the operation is refused. Amounts are drawn so
// that some operations are refused.
func randomStep(t *testing.T, r *rng, b *fiefs.Budget, op int, ids *[]fiefs.ReservationID, fresh string) fiefs.Budget {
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
	case 0:
		id := fiefs.ReservationID(fresh)
		*ids = append(*ids, id)
		return keep(b.Reserve(id, r.grosze(t, 300_000)))
	case 1:
		return keep(b.Commit(pick(), fiefs.Purchase{Cost: r.grosze(t, 150_000), Fee: r.grosze(t, 1_000)}))
	case 2:
		return keep2(b.Release(pick()))
	case 3:
		return keep2(b.Sell(&fiefs.Sale{LotsCost: r.grosze(t, 150_000), Proceeds: r.grosze(t, 250_000), Fee: r.grosze(t, 1_000)}))
	case 4:
		return keep2(b.TopUp(r.grosze(t, 50_000)))
	default:
		l, err := fiefs.NewLease(r.grosze(t, 1_000_000))
		if err != nil {
			return *b
		}
		return keep(b.ChangeLease(l))
	}
}

// brokenInvariant says what is wrong with b, or "".
func brokenInvariant(b *fiefs.Budget) string {
	u := b.Usage()
	for name, m := range map[string]kernel.Money{
		"reserved": u.Reserved, "cost": u.Cost, "fees": u.Fees, "losses": u.Losses, "available": b.Available(),
	} {
		if m.Sign() < 0 {
			return name + " is negative: " + m.String()
		}
	}
	for _, res := range b.Reservations() {
		if res.Notional.Sign() < 0 {
			return "reservation " + string(res.ID) + " is negative"
		}
	}
	if u.Total().Amount().Cmp(b.Lease().Amount().Amount()) > 0 {
		return "usage " + u.Total().String() + " exceeds the lease " + b.Lease().Amount().String()
	}
	if !u.Total().Amount().Add(b.Available().Amount()).Equal(b.Lease().Amount().Amount()) {
		return "usage plus available is not the lease"
	}
	return ""
}
