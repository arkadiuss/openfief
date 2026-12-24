package execution_test

import (
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// account is what the broker has: units of the test instrument and cash.
func account(t *testing.T, held int64, cash string, orders ...execution.ReportedOrder) *execution.Figures {
	t.Helper()
	m := pln(t, cash)
	return &execution.Figures{
		Orders: orders, Units: map[ledger.Instrument]kernel.Quantity{instrument(t): units(held)}, Cash: map[kernel.Currency]kernel.Money{m.Currency(): m},
	}
}

// amounts are units of the test instrument and cash.
func amounts(t *testing.T, held int64, cash string) execution.Amounts {
	t.Helper()
	m := pln(t, cash)
	return execution.Amounts{
		Units: map[ledger.Instrument]kernel.Quantity{instrument(t): units(held)}, Cash: map[kernel.Currency]kernel.Decimal{m.Currency(): m.Amount()},
	}
}

// share is a fief's units of the test instrument and the cash it has left to spend.
func share(t *testing.T, fief fiefs.ID, held int64, left string) execution.Share {
	t.Helper()
	return execution.Share{Fief: fief, Units: map[ledger.Instrument]kernel.Quantity{instrument(t): units(held)}, Left: pln(t, left)}
}

// TestCompareAccounts compares an account whose ledger has 12 units and 1,000 PLN, of which
// its two fiefs hold 10 units and have 800 PLN left to spend: any other number at the
// broker is a difference, and one that leaves the fiefs too little is theirs.
func TestCompareAccounts(t *testing.T) {
	t.Parallel()
	const (
		otherUnits, otherCash = execution.DiffOtherUnits, execution.DiffOtherCash
		fewUnits, littleCash  = execution.DiffMissingUnits, execution.DiffMissingCash
		unreported            = execution.DiffUnreportedFill
	)
	type order = func(*testing.T) (execution.Sent, []execution.ReportedOrder)
	// buy is one of 10 units at 100 PLN, of which so many are booked and so many are
	// filled by the broker's list. The first fief holds 700 PLN for it.
	buy := func(booked, filled int64) order {
		return func(t *testing.T) (execution.Sent, []execution.ReportedOrder) {
			t.Helper()
			s := sentOrder(t, booked)
			return s, []execution.ReportedOrder{atBroker(&s, execution.ReportedOpen, filled)}
		}
	}
	// sale is the same the other way round.
	sale := func(booked, filled int64) order {
		return func(t *testing.T) (execution.Sent, []execution.ReportedOrder) {
			t.Helper()
			s := sentOrder(t, booked)
			s.Side = execution.SideSell
			return s, []execution.ReportedOrder{atBroker(&s, execution.ReportedOpen, filled)}
		}
	}
	// but changes how an order is here, and nowhere has the broker know none.
	but := func(o order, change func(*testing.T, *execution.Sent)) order {
		return func(t *testing.T) (execution.Sent, []execution.ReportedOrder) {
			t.Helper()
			s, found := o(t)
			change(t, &s)
			return s, found
		}
	}
	nowhere := func(o order) order {
		return func(t *testing.T) (execution.Sent, []execution.ReportedOrder) {
			t.Helper()
			s, _ := o(t)
			return s, nil
		}
	}
	late := func(n int64, paid string) func(*testing.T, *execution.Sent) {
		return func(t *testing.T, s *execution.Sent) {
			t.Helper()
			s.Late, s.Paid = units(n), pln(t, paid)
		}
	}
	sending := func(_ *testing.T, s *execution.Sent) { s.Sending = true }
	for name, tt := range map[string]struct {
		order order // Nil for none.
		late  []execution.Amounts
		units int64
		cash  string
		want  []execution.DifferenceKind
	}{
		"the same":                          {units: 12, cash: "1000"},
		"a unit more":                       {units: 13, cash: "1000", want: []execution.DifferenceKind{otherUnits}},
		"a unit fewer, and enough":          {units: 11, cash: "1000", want: []execution.DifferenceKind{otherUnits}},
		"just the fiefs' units":             {units: 10, cash: "1000", want: []execution.DifferenceKind{otherUnits}},
		"fewer than the fiefs hold":         {units: 9, cash: "1000", want: []execution.DifferenceKind{fewUnits, fewUnits}},
		"a grosz more":                      {units: 12, cash: "1000.01", want: []execution.DifferenceKind{otherCash}},
		"a grosz less, and enough":          {units: 12, cash: "999.99", want: []execution.DifferenceKind{otherCash}},
		"just what the fiefs may spend":     {units: 12, cash: "800", want: []execution.DifferenceKind{otherCash}},
		"less than the fiefs may spend":     {units: 12, cash: "799.99", want: []execution.DifferenceKind{littleCash, littleCash}},
		"a direct buy nobody booked":        {units: 13, cash: "899", want: []execution.DifferenceKind{otherUnits, otherCash}},
		"a buy unbooked":                    {order: buy(0, 3), units: 15, cash: "699", want: []execution.DifferenceKind{unreported}},
		"a buy unbooked, not in the units":  {order: buy(0, 3), units: 12, cash: "1000", want: []execution.DifferenceKind{unreported}},
		"more units than the buy bought":    {order: buy(0, 3), units: 16, cash: "699", want: []execution.DifferenceKind{unreported, otherUnits}},
		"more gone than the buy may cost":   {order: buy(0, 3), units: 15, cash: "99.99", want: []execution.DifferenceKind{unreported, littleCash, littleCash}},
		"a buy whose fief holds no more":    {order: but(buy(0, 3), func(_ *testing.T, s *execution.Sent) { s.Intent = "other" }), units: 15, cash: "1", want: []execution.DifferenceKind{unreported}},
		"a sale unbooked":                   {order: sale(0, 3), units: 9, cash: "1500", want: []execution.DifferenceKind{unreported}},
		"more gone than the sale sold":      {order: sale(0, 3), units: 6, cash: "1500", want: []execution.DifferenceKind{unreported, fewUnits, fewUnits}},
		"less cash after a sale":            {order: sale(0, 3), units: 9, cash: "999", want: []execution.DifferenceKind{unreported, otherCash}},
		"a buy that is being sent":          {order: nowhere(but(buy(0, 0), sending)), units: 22, cash: "300"},
		"more than it asked for":            {order: nowhere(but(buy(0, 0), sending)), units: 23, cash: "300", want: []execution.DifferenceKind{otherUnits}},
		"a buy nobody knows of":             {order: nowhere(buy(0, 0)), units: 22, cash: "300", want: []execution.DifferenceKind{execution.DiffUnknownOrder}},
		"a buy that lacks fills":            {order: nowhere(but(buy(1, 1), func(_ *testing.T, s *execution.Sent) { s.Open, s.Pending = false, units(2) })), units: 14, cash: "800", want: []execution.DifferenceKind{execution.DiffMissingFill}},
		"a buy the owner settled":           {order: nowhere(but(buy(1, 3), func(_ *testing.T, s *execution.Sent) { s.Open, s.Pending, s.Settled = false, units(2), true })), units: 14, cash: "1000", want: []execution.DifferenceKind{otherUnits}},
		"a buy not in the figures yet":      {order: but(buy(5, 5), late(5, "501")), units: 7, cash: "1501"},
		"a buy in the units alone":          {order: but(buy(5, 5), late(5, "501")), units: 12, cash: "1501"},
		"more cash than before the buy":     {order: but(buy(5, 5), late(5, "501")), units: 7, cash: "1501.01", want: []execution.DifferenceKind{otherCash}},
		"a sale not in the figures yet":     {order: but(sale(5, 5), late(5, "499")), units: 17, cash: "501"},
		"less than before the sale":         {order: but(sale(5, 5), late(5, "499")), units: 17, cash: "300.99", want: []execution.DifferenceKind{littleCash, littleCash}},
		"a buy the broker denies":           {order: buy(5, 2), units: 9, cash: "1303", want: []execution.DifferenceKind{execution.DiffOverbooked}},
		"a sale the broker denies":          {order: sale(5, 2), units: 15, cash: "1", want: []execution.DifferenceKind{execution.DiffOverbooked}},
		"a direct buy just booked":          {late: []execution.Amounts{amounts(t, 2, "-201")}, units: 10, cash: "1201"},
		"a direct sale just booked":         {late: []execution.Amounts{amounts(t, -2, "199")}, units: 14, cash: "801"},
		"more than before the direct buy":   {late: []execution.Amounts{amounts(t, 2, "-201")}, units: 10, cash: "1202", want: []execution.DifferenceKind{otherCash}},
		"fewer than before the direct sale": {late: []execution.Amounts{amounts(t, -2, "199")}, units: 9, cash: "801", want: []execution.DifferenceKind{fewUnits, fewUnits}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			first := share(t, "fief-1", 6, "750")
			first.Held = map[execution.IntentID]kernel.Money{"intent-1": pln(t, "700")}
			b := &execution.Books{Holds: amounts(t, 12, "1000"), Shares: []execution.Share{first, share(t, "fief-2", 4, "50")}, Late: tt.late}
			var orders []execution.ReportedOrder
			if tt.order != nil {
				s, found := tt.order(t)
				b.Sent, orders = []execution.Sent{s}, found
			}
			checkAccount(t, execution.Compare(b, account(t, tt.units, tt.cash, orders...)), tt.want)
		})
	}
}

// checkAccount fails the test unless the differences are of these kinds, none of them known
// at once, and only what leaves every fief whole is no fief's.
func checkAccount(t *testing.T, found []execution.Difference, want []execution.DifferenceKind) {
	t.Helper()
	if got := kinds(found); !slices.Equal(got, want) {
		t.Errorf("found %v, want %v", got, want)
	}
	for i := range found {
		if d := &found[i]; (d.Fief == "") != (d.Kind == execution.DiffOtherUnits || d.Kind == execution.DiffOtherCash) || d.Known {
			t.Errorf("%s is of fief %q, and known: %t", d.Kind, d.Fief, d.Known)
		}
	}
}

// TestLedgerShortOfItsFiefs checks that an account that has too little for its fiefs by the
// ledger itself, as after a direct trade, is short whatever the broker's figures show yet,
// and that nothing explains it.
func TestLedgerShortOfItsFiefs(t *testing.T) {
	t.Parallel()
	b := &execution.Books{
		Holds: amounts(t, 5, "299"), Shares: []execution.Share{share(t, "fief-1", 6, "0"), share(t, "fief-2", 0, "300")},
		Late: []execution.Amounts{amounts(t, -1, "99"), amounts(t, 1, "-101")},
	}
	want := map[execution.DifferenceKind]fiefs.ID{execution.DiffMissingUnits: "fief-1", execution.DiffMissingCash: "fief-2"}
	for name, figures := range map[string]*execution.Figures{"it shows": account(t, 5, "299"), "not yet": account(t, 6, "400")} {
		found := execution.Compare(b, figures)
		if len(found) != 2 {
			t.Errorf("%s: found %+v", name, found)
		}
		for _, d := range found {
			if d.Fief != want[d.Kind] || !d.Known {
				t.Errorf("%s: %s is %q's and known: %t, want %q's", name, d.Kind, d.Fief, d.Known, want[d.Kind])
			}
		}
	}
}

// TestFiefWithNothingInTheAccountLacksNothing checks that a shortage is only of
// the fiefs that have what is short.
func TestFiefWithNothingInTheAccountLacksNothing(t *testing.T) {
	t.Parallel()
	b := &execution.Books{
		Holds: amounts(t, 6, "300"), Shares: []execution.Share{share(t, "fief-1", 6, "0"), {Fief: "fief-2", Left: pln(t, "300")}},
	}
	found := execution.Compare(b, account(t, 0, "0"))
	if len(found) != 2 || found[0].Fief != "fief-1" || found[1].Fief != "fief-2" {
		t.Errorf("found %+v, want units missing of fief-1 and cash of fief-2", found)
	}
}

// TestDirectOrderDiffers checks that an open order without our reference is found, by the
// broker's ID, and none that is done.
func TestDirectOrderDiffers(t *testing.T) {
	t.Parallel()
	s := sentOrder(t, 0)
	open, done := atBroker(&s, execution.ReportedOpen, 0), atBroker(&s, execution.ReportedCancelled, 0)
	open.Ref, done.Ref, open.BrokerID, done.BrokerID = "", "", "direct-1", "direct-2"
	found := execution.Compare(&execution.Books{}, &execution.Figures{Orders: []execution.ReportedOrder{open, done}})
	if len(found) != 1 || found[0].Kind != execution.DiffDirectOrder || found[0].Order != "direct-1" || found[0].Fief != "" || !found[0].Known {
		t.Errorf("found %+v, want the open order", found)
	}
}

// TestShareOf checks what a fief's budget says is its own in the account: a buy's
// reservation is still to spend, and may be spent by now.
func TestShareOf(t *testing.T) {
	t.Parallel()
	f := activeFief(t)
	buy := &fiefs.BuyReservation{Instrument: instrument(t), Units: units(10), Limit: pln(t, "100"), Fee: pln(t, "1")}
	reserved, err := f.Budget.Reserve("intent-1", buy, flatFee{})
	if err != nil {
		t.Fatal(err)
	}
	held, _ := reserved.Reservation("intent-1")
	s := execution.ShareOf("fief-1", &reserved)
	if s.Fief != "fief-1" || !s.Left.Equal(pln(t, "5000")) || len(s.Units) != 0 || len(s.Held) != 1 || !s.Held["intent-1"].Equal(held.Notional) {
		t.Errorf("the share is %+v, want all of the lease, of which the buy holds %s", s, held.Notional)
	}
}
