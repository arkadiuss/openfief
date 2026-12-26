package execution_test

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// guess is an order of a few units that nobody booked anything of, in whole PLN.
type guess struct {
	side              execution.Side
	units, limit, fee int64
	// stated says that the broker's list has it with all of its units filled.
	stated bool
}

// costs returns what trading n units of the order costs at the most: less than nothing for a
// sale that brings more than its fee.
func (g *guess) costs(n int64) int64 {
	switch {
	case n == 0:
		return 0
	case g.side == execution.SideSell:
		return g.fee - n*g.limit
	}
	return n*g.limit + g.fee
}

// atMost returns the most that trading the orders may have cost so that the account has
// came units more, trying every number of units of each. ok is false when none does.
func atMost(orders []guess, came int64) (int64, bool) {
	if len(orders) == 0 {
		return 0, came == 0
	}
	cost, ok := int64(0), false
	g := &orders[0]
	from := int64(0)
	if g.stated {
		from = g.units
	}
	for n := from; n <= g.units; n++ {
		change := n
		if g.side == execution.SideSell {
			change = -n
		}
		rest, fits := atMost(orders[1:], came-change)
		if c := rest + g.costs(n); fits && (!ok || c > cost) {
			cost, ok = c, true
		}
	}
	return cost, ok
}

// TestEveryWayOrdersMayHaveTraded compares an account whose fief needs all of it with up to
// three orders of a few units that nobody booked, against a search of every way in which they
// may have traded. What the dearest of them costs is explained, whichever it was, and the
// account is short of anything gone beyond that. Only a fee may hide as much as it is: an order
// that may trade a part of a unit costs its fee for next to nothing.
func TestEveryWayOrdersMayHaveTraded(t *testing.T) {
	t.Parallel()
	const cash = 10_000
	r := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // Picks test cases, which have to be the same every time.
	for range 20_000 {
		orders := make([]guess, 1+r.IntN(3))
		var came, fees int64
		for i := range orders {
			g := guess{side: execution.SideBuy, units: 1 + r.Int64N(3), limit: 80 + r.Int64N(41), fee: r.Int64N(3), stated: r.IntN(3) == 0}
			n := g.units
			if !g.stated {
				n = r.Int64N(g.units + 1)
			}
			if r.IntN(2) == 0 {
				g.side, n = execution.SideSell, -n
			}
			orders[i], came, fees = g, came+n, fees+g.fee
		}
		cost, _ := atMost(orders, came)
		if lacking(t, orders, 20+came, cash-cost) {
			t.Fatalf("%+v brought %d units for %d PLN, and the account is found short", orders, came, cost)
		}
		if !lacking(t, orders, 20+came, cash-cost-fees-1) {
			t.Fatalf("%+v brought %d units for %d PLN, and nobody finds %d PLN more gone", orders, came, cost, fees+1)
		}
	}
}

// lacking says whether an account that has that many units and that much cash is found to
// lack something its fief needs.
func lacking(t *testing.T, orders []guess, held, cash int64) bool {
	t.Helper()
	s := share(t, "fief-1", 20, "10000")
	s.Fees = map[execution.IntentID]kernel.Money{}
	b := &execution.Books{Holds: amounts(t, 20, "10000")}
	var listed []execution.ReportedOrder
	for i := range orders {
		g, id := &orders[i], "intent-"+strconv.Itoa(i)
		o := sentOrder(t, 0)
		o.Intent, o.Ref, o.Side = execution.IntentID(id), execution.ClientRef(id), g.side
		o.Quantity, o.Limit = units(g.units), pln(t, strconv.FormatInt(g.limit, 10))
		s.Fees[o.Intent] = pln(t, strconv.FormatInt(g.fee, 10))
		b.Sent = append(b.Sent, o)
		if g.stated {
			listed = append(listed, atBroker(&o, execution.ReportedFilled, g.units))
		}
	}
	b.Shares = []execution.Share{s}
	found := execution.Compare(b, account(t, held, strconv.FormatInt(cash, 10), listed...))
	for i := range found {
		if found[i].Fief == "fief-1" && (found[i].Kind == execution.DiffMissingCash || found[i].Kind == execution.DiffMissingUnits) {
			return true
		}
	}
	return false
}

// TestShortageOutlivesSteadyTrading checks that a shortage keeps its time while units booked
// lately, which the figures may not have, could be what an order nobody knows of brought:
// another fief that trades all the time would else hold it off for good. Such a shortage is
// confirmed after InFlight, also one that was masked from the start.
func TestShortageOutlivesSteadyTrading(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
	patience := execution.Patience{Confirm: 30 * time.Second, InFlight: 30 * time.Minute}
	// after compares the account after n buys of 4 units by the other fief, the last of them
	// just booked, with gone PLN missing.
	after := func(n, gone int64) []execution.Difference {
		unknown, other := sentOrder(t, 0), sentOrder(t, 4*n)
		unknown.Quantity = units(30)
		other.Ref, other.Intent, other.Fief, other.Open, other.Quantity = "ref-2", "intent-2", "fief-2", n == 0, units(4*max(n, 1))
		if n > 0 {
			other.Late, other.Paid = units(4), pln(t, "400")
		}
		cash := strconv.FormatInt(10_000-400*n, 10)
		first, second := share(t, "fief-1", 6, "4000"), share(t, "fief-2", 6+4*n, strconv.FormatInt(6000-400*n, 10))
		b := &execution.Books{Holds: amounts(t, 12+4*n, cash), Shares: []execution.Share{first, second}, Sent: []execution.Sent{unknown, other}}
		listed := atBroker(&other, execution.ReportedFilled, 4*n)
		if n == 0 {
			listed.State = execution.ReportedOpen
		}
		return execution.Compare(b, account(t, 12+4*n, strconv.FormatInt(10_000-400*n-gone, 10), listed))
	}
	var found []execution.Finding
	for i := range int64(8) { // Twice four looks: at first nothing may explain it, and then a fill may.
		first, step := i/4, i%4
		if step == 0 {
			found = nil
		}
		found = execution.Judge(after(first+step, 300), found, 0, start.Add(time.Duration(step)*10*time.Minute), patience)
		if s := missingCash(found); !s.Since.Equal(start) || s.Confirmed != (step == 3) {
			t.Errorf("after buy %d the shortage is there since %s, and confirmed: %t", first+step, s.Since, s.Confirmed)
		}
	}
	if s := missingCash(execution.Judge(after(2, 0), found, 0, start.Add(time.Hour), patience)); !s.Since.IsZero() {
		t.Error("the shortage is there after the cash came back")
	}
}

// missingCash returns the finding that cash is missing, zero for none.
func missingCash(found []execution.Finding) execution.Finding {
	for i := range found {
		if found[i].Kind == execution.DiffMissingCash {
			return found[i]
		}
	}
	return execution.Finding{}
}

// TestShortageWaitsForAFillOnItsWay checks that what the ledger itself lacks isn't known at
// once while the account has units nothing explains, or cash, and an open order that may
// have brought them: the ledger lacks a deposit of 500 PLN and has booked a direct buy of 101
// PLN, and the broker has filled 5 units its list doesn't show yet.
func TestShortageWaitsForAFillOnItsWay(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		order execution.ReportedState
		units int64
		cash  string
		known bool
	}{
		"a buy that filled":                {order: execution.ReportedOpen, units: 18, cash: "9898"},
		"more gone than it cost":           {order: execution.ReportedOpen, units: 18, cash: "9497", known: true},
		"no units came":                    {order: execution.ReportedOpen, units: 13, cash: "9898", known: true},
		"units came, and no order is open": {order: execution.ReportedCancelled, units: 18, cash: "9898", known: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o := sentOrder(t, 0)
			o.Open = tt.order == execution.ReportedOpen
			first := share(t, "fief-1", 6, "6000")
			first.Fees = map[execution.IntentID]kernel.Money{"intent-1": pln(t, "1")}
			b := &execution.Books{Holds: amounts(t, 13, "9899"), Shares: []execution.Share{first, share(t, "fief-2", 6, "4000")}, Sent: []execution.Sent{o}}
			found := execution.Compare(b, account(t, tt.units, tt.cash, atBroker(&o, tt.order, 0)))
			if got := knownOf(found, execution.DiffMissingCash); !slices.Equal(got, []bool{tt.known, tt.known}) {
				t.Errorf("the two fiefs' missing cash is known: %v, want %t", got, tt.known)
			}
		})
	}
}

// knownOf says of each difference of the kind whether it is known at once.
func knownOf(found []execution.Difference, kind execution.DifferenceKind) []bool {
	var out []bool
	for i := range found {
		if found[i].Kind == kind {
			out = append(out, found[i].Known)
		}
	}
	return out
}

// TestUnitsWaitForASaleOnItsWay is the same for units the ledger itself has too few of, and
// a sale whose cash alone shows.
func TestUnitsWaitForASaleOnItsWay(t *testing.T) {
	t.Parallel()
	for cash, known := range map[string]bool{"1500": false, "1000": true} {
		o := sentOrder(t, 0)
		o.Side = execution.SideSell
		b := &execution.Books{Holds: amounts(t, 11, "1000"), Shares: []execution.Share{share(t, "fief-1", 12, "1000")}, Sent: []execution.Sent{o}}
		found := execution.Compare(b, account(t, 7, cash, atBroker(&o, execution.ReportedOpen, 0)))
		if got := knownOf(found, execution.DiffMissingUnits); !slices.Equal(got, []bool{known}) {
			t.Errorf("with %s PLN the missing units are known: %v, want %t", cash, got, known)
		}
	}
}

// TestSaleHidesNoDeposit checks that a sale whose fill nobody booked explains no more cash
// than the broker's average price says it brought, and any where the broker doesn't say.
func TestSaleHidesNoDeposit(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		average, cash string
		want          []execution.DifferenceKind
	}{
		"what the sale brought": {"100", "1200", nil},
		"a deposit besides":     {"100", "51200", []execution.DifferenceKind{execution.DiffOtherCash}},
		"no average price":      {"0", "51200", nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o := sentOrder(t, 0)
			o.Side, o.Limit = execution.SideSell, pln(t, "69")
			listed := atBroker(&o, execution.ReportedOpen, 2)
			listed.Average = pln(t, tt.average)
			b := &execution.Books{Holds: amounts(t, 12, "1000"), Shares: []execution.Share{share(t, "fief-1", 12, "1000")}, Sent: []execution.Sent{o}}
			checkAccount(t, execution.Compare(b, account(t, 10, tt.cash, listed)), append([]execution.DifferenceKind{execution.DiffUnreportedFill}, tt.want...))
		})
	}
}

// TestLimitsCompareWithinACurrency checks that a unit which one of the buys nobody knows of
// brought explains the cash of either, though the limit of one is the higher number and the
// other the dearer unit.
func TestLimitsCompareWithinACurrency(t *testing.T) {
	t.Parallel()
	usd, err := kernel.ParseCurrency("USD")
	if err != nil {
		t.Fatal(err)
	}
	dollars := func(n int64) kernel.Money { return kernel.NewMoney(kernel.NewDecimal(n, 0), usd) }
	for name, tt := range map[string]struct {
		zloty   string
		dollars int64
		want    []execution.DifferenceKind
	}{
		"bought in PLN":        {"900", 1000, nil},
		"bought in USD":        {"1000", 970, nil},
		"bought twice in PLN":  {"880", 1000, []execution.DifferenceKind{execution.DiffMissingCash}},
		"more gone than in it": {"1000", 969, []execution.DifferenceKind{execution.DiffMissingCash}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			one, other := sentOrder(t, 0), sentOrder(t, 0)
			other.Ref, other.Intent, other.Fief, other.Limit = "ref-2", "intent-2", "fief-2", dollars(30)
			cheap := sentOrder(t, 0)
			cheap.Ref, cheap.Intent, cheap.Limit = "ref-3", "intent-3", pln(t, "20")
			b := &execution.Books{
				Holds:  amounts(t, 12, "1000"),
				Shares: []execution.Share{share(t, "fief-1", 12, "1000"), {Fief: "fief-2", Left: dollars(1000)}}, Sent: []execution.Sent{one, other, cheap},
			}
			b.Holds.Cash[usd] = dollars(1000).Amount()
			has := account(t, 13, tt.zloty)
			has.Cash[usd] = dollars(tt.dollars)
			checkAccount(t, execution.Compare(b, has), append(slices.Repeat([]execution.DifferenceKind{execution.DiffUnknownOrder}, 3), tt.want...))
		})
	}
}
