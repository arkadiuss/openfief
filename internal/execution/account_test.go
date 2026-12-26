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
		unreported, unknown   = execution.DiffUnreportedFill, execution.DiffUnknownOrder
	)
	type order = func(*testing.T) (execution.Sent, []execution.ReportedOrder)
	// buy is one of 10 units at 69 PLN, of which so many are booked and so many are
	// filled by the broker's list. The first fief has a fee of 10 PLN for it.
	buy := func(booked, filled int64) order {
		return func(t *testing.T) (execution.Sent, []execution.ReportedOrder) {
			t.Helper()
			s := sentOrder(t, booked)
			s.Limit = pln(t, "69")
			return s, []execution.ReportedOrder{atBroker(&s, execution.ReportedOpen, filled)}
		}
	}
	// sale is the same the other way round.
	sale := func(booked, filled int64) order {
		return func(t *testing.T) (execution.Sent, []execution.ReportedOrder) {
			t.Helper()
			s := sentOrder(t, booked)
			s.Side, s.Limit = execution.SideSell, pln(t, "69")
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
	notHeld := func(_ *testing.T, s *execution.Sent) { s.Intent = "other" }
	lacksTwo := func(_ *testing.T, s *execution.Sent) { s.Open, s.Pending = false, units(2) }
	booked := func(value string) func(*testing.T, *execution.Sent) {
		return func(t *testing.T, s *execution.Sent) { t.Helper(); s.Value = pln(t, value) }
	}
	sending := func(_ *testing.T, s *execution.Sent) { s.Sending = true }
	for name, tt := range map[string]struct {
		order order // Nil for none.
		late  []execution.Amounts
		units int64
		cash  string
		want  []execution.DifferenceKind
	}{
		"the same":                         {units: 12, cash: "1000"},
		"a unit more":                      {units: 13, cash: "1000", want: []execution.DifferenceKind{otherUnits}},
		"a unit fewer, and enough":         {units: 11, cash: "1000", want: []execution.DifferenceKind{otherUnits}},
		"just the fiefs' units":            {units: 10, cash: "1000", want: []execution.DifferenceKind{otherUnits}},
		"fewer than the fiefs hold":        {units: 9, cash: "1000", want: []execution.DifferenceKind{fewUnits, fewUnits}},
		"a grosz more":                     {units: 12, cash: "1000.01", want: []execution.DifferenceKind{otherCash}},
		"a grosz less, and enough":         {units: 12, cash: "999.99", want: []execution.DifferenceKind{otherCash}},
		"just what the fiefs may spend":    {units: 12, cash: "800", want: []execution.DifferenceKind{otherCash}},
		"less than the fiefs may spend":    {units: 12, cash: "799.99", want: []execution.DifferenceKind{littleCash, littleCash}},
		"a direct buy nobody booked":       {units: 13, cash: "899", want: []execution.DifferenceKind{otherUnits, otherCash}},
		"a buy unbooked":                   {order: buy(0, 3), units: 15, cash: "792", want: []execution.DifferenceKind{unreported}},
		"a buy unbooked, not in the units": {order: buy(0, 3), units: 12, cash: "1000", want: []execution.DifferenceKind{unreported}},
		"more units than the buy bought":   {order: buy(0, 3), units: 16, cash: "792", want: []execution.DifferenceKind{unreported, otherUnits}},
		"all that the buy may cost":        {order: buy(0, 3), units: 15, cash: "583", want: []execution.DifferenceKind{unreported, otherCash}},
		"more gone than the buy may cost":  {order: buy(0, 3), units: 15, cash: "582.99", want: []execution.DifferenceKind{unreported, littleCash, littleCash}},
		"a buy whose fief holds no more":   {order: but(buy(0, 3), notHeld), units: 15, cash: "593", want: []execution.DifferenceKind{unreported, otherCash}},
		"more gone, and it holds no more":  {order: but(buy(0, 3), notHeld), units: 15, cash: "592.99", want: []execution.DifferenceKind{unreported, littleCash, littleCash}},
		"a sale unbooked":                  {order: sale(0, 3), units: 9, cash: "1500", want: []execution.DifferenceKind{unreported}},
		"all that the sale brought":        {order: sale(0, 3), units: 9, cash: "1197", want: []execution.DifferenceKind{unreported}},
		"a sale that brought too little":   {order: sale(0, 3), units: 9, cash: "1196.99", want: []execution.DifferenceKind{unreported, otherUnits}},
		"more gone than the sale sold":     {order: sale(0, 3), units: 6, cash: "1500", want: []execution.DifferenceKind{unreported, fewUnits, fewUnits}},
		"a sale that sold nothing":         {order: sale(0, 3), units: 12, cash: "1207", want: []execution.DifferenceKind{unreported, otherCash}},
		"less cash after a sale":           {order: sale(0, 3), units: 9, cash: "999", want: []execution.DifferenceKind{unreported, fewUnits, fewUnits, otherCash}},
		"a buy that is being sent":         {order: nowhere(but(buy(0, 0), sending)), units: 22, cash: "300"},
		"more than it asked for":           {order: nowhere(but(buy(0, 0), sending)), units: 23, cash: "300", want: []execution.DifferenceKind{otherUnits}},
		"a buy nobody knows of":            {order: nowhere(buy(0, 0)), units: 22, cash: "300", want: []execution.DifferenceKind{unknown}},
		"cash gone, and that buy bought none": {
			order: nowhere(buy(0, 0)), units: 12, cash: "799.99", want: []execution.DifferenceKind{unknown, littleCash, littleCash},
		},
		"cash gone, and that buy bought some": {
			order: nowhere(buy(0, 0)), units: 13, cash: "720.99", want: []execution.DifferenceKind{unknown, littleCash, littleCash},
		},
		"units gone, and a sale sold none": {
			order: nowhere(sale(0, 0)), units: 9, cash: "1000", want: []execution.DifferenceKind{unknown, fewUnits, fewUnits},
		},
		"units gone, and a sale sold some": {
			// 1 of the 5 gone was paid for: the sale's fief has 9 left of its 10 then, and the account 7.
			order: nowhere(sale(0, 0)), units: 7, cash: "1059", want: []execution.DifferenceKind{unknown, fewUnits, fewUnits},
		},
		"a buy that lacks fills":         {order: nowhere(but(buy(1, 1), lacksTwo)), units: 14, cash: "852", want: []execution.DifferenceKind{execution.DiffMissingFill}},
		"cash gone, and they never came": {order: nowhere(but(buy(1, 1), lacksTwo)), units: 12, cash: "799", want: []execution.DifferenceKind{execution.DiffMissingFill, littleCash, littleCash}},
		"a buy the owner settled": {
			order: nowhere(but(buy(1, 3), func(_ *testing.T, s *execution.Sent) { s.Open, s.Pending, s.Settled = false, units(2), true })), units: 14, cash: "1000", want: []execution.DifferenceKind{otherUnits},
		},
		"a buy not in the figures yet":      {order: but(buy(5, 5), late(5, "501")), units: 7, cash: "1501"},
		"a buy in the units alone":          {order: but(buy(5, 5), late(5, "501")), units: 12, cash: "1501"},
		"more cash than before the buy":     {order: but(buy(5, 5), late(5, "501")), units: 7, cash: "1501.01", want: []execution.DifferenceKind{otherCash}},
		"a sale not in the figures yet":     {order: but(sale(5, 5), late(5, "499")), units: 17, cash: "501"},
		"less than before the sale":         {order: but(sale(5, 5), late(5, "499")), units: 17, cash: "300.99", want: []execution.DifferenceKind{littleCash, littleCash}},
		"a buy the broker denies":           {order: buy(5, 2), units: 9, cash: "1303", want: []execution.DifferenceKind{execution.DiffOverbooked}},
		"a sale the broker denies":          {order: but(sale(5, 2), booked("400")), units: 15, cash: "538", want: []execution.DifferenceKind{execution.DiffOverbooked, otherCash}},
		"more gone than it brought":         {order: but(sale(5, 2), booked("400")), units: 15, cash: "537.99", want: []execution.DifferenceKind{execution.DiffOverbooked, littleCash, littleCash}},
		"cash gone, and its units too":      {order: but(sale(5, 2), booked("400")), units: 12, cash: "799", want: []execution.DifferenceKind{execution.DiffOverbooked, littleCash, littleCash}},
		"a direct buy just booked":          {late: []execution.Amounts{amounts(t, 2, "-201")}, units: 10, cash: "1201"},
		"a direct sale just booked":         {late: []execution.Amounts{amounts(t, -2, "199")}, units: 14, cash: "801"},
		"more than before the direct buy":   {late: []execution.Amounts{amounts(t, 2, "-201")}, units: 10, cash: "1202", want: []execution.DifferenceKind{otherCash}},
		"fewer than before the direct sale": {late: []execution.Amounts{amounts(t, -2, "199")}, units: 9, cash: "801", want: []execution.DifferenceKind{fewUnits, fewUnits}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			first := share(t, "fief-1", 6, "750")
			first.Fees = map[execution.IntentID]kernel.Money{"intent-1": pln(t, "10")}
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
// ledger itself, as after two direct trades, is short whatever the broker's figures show
// yet. That is known once they show both trades, or as long as they show neither. With what
// only one of them brought it could be something else.
func TestLedgerShortOfItsFiefs(t *testing.T) {
	t.Parallel()
	b := &execution.Books{
		Holds: amounts(t, 5, "299"), Shares: []execution.Share{share(t, "fief-1", 6, "0"), share(t, "fief-2", 0, "300")},
		Late: []execution.Amounts{amounts(t, -1, "99"), amounts(t, 1, "-101")},
	}
	want := map[execution.DifferenceKind]fiefs.ID{execution.DiffMissingUnits: "fief-1", execution.DiffMissingCash: "fief-2"}
	for name, tt := range map[string]struct {
		figures *execution.Figures
		known   bool
	}{"both show": {account(t, 5, "299"), true}, "neither shows": {account(t, 5, "301"), true}, "what one brought": {account(t, 6, "400"), false}} {
		found := execution.Compare(b, tt.figures)
		if len(found) != 2 {
			t.Errorf("%s: found %+v", name, found)
		}
		for _, d := range found {
			if d.Fief != want[d.Kind] || d.Known != tt.known {
				t.Errorf("%s: %s is %q's and known: %t, want %q's and %t", name, d.Kind, d.Fief, d.Known, want[d.Kind], tt.known)
			}
		}
	}
}

// TestLedgerThatLacksADeposit has a direct buy of 5 units for 501 PLN leave the ledger 1 PLN
// short of the 500 that its fief may spend, while the broker has a deposit that isn't
// imported yet. With enough of it no fief is short. While the figures may not have the buy
// yet, nobody can tell whether the deposit is enough.
func TestLedgerThatLacksADeposit(t *testing.T) {
	t.Parallel()
	late := []execution.Amounts{amounts(t, 5, "-501")}
	const other, short = execution.DiffOtherCash, execution.DiffMissingCash
	for name, tt := range map[string]struct {
		late  []execution.Amounts
		cash  string
		want  execution.DifferenceKind
		known bool
	}{
		"none":                      {nil, "499", short, true},
		"enough":                    {nil, "500", other, false},
		"too little":                {nil, "499.99", short, true},
		"plenty":                    {late, "1001", other, false},
		"enough, if the buy shows":  {late, "999", short, false},
		"none, and the buy shows":   {late, "499", short, true},
		"none, and the buy doesn't": {late, "1000", short, true},
	} {
		b := &execution.Books{Holds: amounts(t, 5, "499"), Shares: []execution.Share{share(t, "fief-1", 0, "500")}, Late: tt.late}
		found := execution.Compare(b, account(t, 5, tt.cash))
		if len(found) != 1 || found[0].Kind != tt.want || found[0].Known != tt.known || (found[0].Fief == "") != (tt.want == other) {
			t.Errorf("%s: found %+v, want %s, known: %t", name, found, tt.want, tt.known)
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
// reservation is still to spend, and of that only its fee is besides the limit.
func TestShareOf(t *testing.T) {
	t.Parallel()
	f := activeFief(t)
	buy := &fiefs.BuyReservation{Instrument: instrument(t), Units: units(10), Limit: pln(t, "100"), Fee: pln(t, "1")}
	reserved, err := f.Budget.Reserve("intent-1", buy, flatFee{})
	if err != nil {
		t.Fatal(err)
	}
	s := execution.ShareOf("fief-1", &reserved)
	if s.Fief != "fief-1" || !s.Left.Equal(pln(t, "5000")) || len(s.Units) != 0 || len(s.Fees) != 1 || !s.Fees["intent-1"].Equal(pln(t, "1")) {
		t.Errorf("the share is %+v, want all of the lease, with a fee of 1 PLN for the buy", s)
	}
}

// TestOrderValue checks what an order's fills cost with their fees, or bring after them.
func TestOrderValue(t *testing.T) {
	t.Parallel()
	fills := []execution.Fill{
		{ID: "exec-1", Quantity: units(2), Price: pln(t, "100"), Fee: pln(t, "1")},
		{ID: "exec-2", Quantity: units(3), Price: pln(t, "90"), Fee: pln(t, "0.5")},
	}
	for side, want := range map[execution.Side]string{execution.SideBuy: "471.5", execution.SideSell: "468.5"} {
		o := execution.Order{Side: side, Fills: fills}
		if got := o.Value(pln(t, "1").Currency()); !got.Equal(pln(t, want)) {
			t.Errorf("a %s is worth %s, want %s PLN", side, got, want)
		}
	}
}

// TestTwoOrdersNobodyKnowsOf compares an account of 12 units and 1,000 PLN, all of which
// its fief needs, with two orders of 10 units at 69 PLN and a fee of 10 PLN that nobody
// knows of. What they explain together counts once.
func TestTwoOrdersNobodyKnowsOf(t *testing.T) {
	t.Parallel()
	const buy, sale, unknown = execution.SideBuy, execution.SideSell, execution.DiffUnknownOrder
	for name, tt := range map[string]struct {
		sides [2]execution.Side
		units int64
		cash  string
		want  []execution.DifferenceKind
	}{
		"neither traded":            {[2]execution.Side{buy, sale}, 12, "1000", nil},
		"both traded":               {[2]execution.Side{buy, sale}, 12, "980", nil},
		"more gone than their fees": {[2]execution.Side{buy, sale}, 12, "979.99", []execution.DifferenceKind{execution.DiffMissingCash}},
		"more bought than sold":     {[2]execution.Side{buy, sale}, 15, "773", nil},
		"more sold than bought":     {[2]execution.Side{buy, sale}, 9, "1187", nil},
		"one buy":                   {[2]execution.Side{buy, buy}, 22, "290", nil},
		"one buy, and more gone":    {[2]execution.Side{buy, buy}, 22, "289.99", []execution.DifferenceKind{execution.DiffMissingCash}},
		"both buys":                 {[2]execution.Side{buy, buy}, 32, "-400", nil},
		"one sale":                  {[2]execution.Side{sale, sale}, 2, "1680", nil},
		"one sale, and more gone":   {[2]execution.Side{sale, sale}, 1, "1680", []execution.DifferenceKind{execution.DiffMissingUnits}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := share(t, "fief-1", 12, "1000")
			s.Fees = map[execution.IntentID]kernel.Money{}
			b := &execution.Books{Holds: amounts(t, 12, "1000")}
			for i, id := range []execution.IntentID{"intent-1", "intent-2"} {
				o := sentOrder(t, 0)
				o.Intent, o.Ref, o.Side, o.Limit = id, execution.ClientRef(id), tt.sides[i], pln(t, "69")
				s.Fees[id] = pln(t, "10")
				b.Sent = append(b.Sent, o)
			}
			b.Shares = []execution.Share{s}
			checkAccount(t, execution.Compare(b, account(t, tt.units, tt.cash)), append([]execution.DifferenceKind{unknown, unknown}, tt.want...))
		})
	}
}
