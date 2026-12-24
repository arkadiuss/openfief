package execution_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// sentOrder is a buy of 10 units at 100 PLN, open, with filled units booked.
func sentOrder(t *testing.T, filled int64) execution.Sent {
	t.Helper()
	return execution.Sent{
		Ref: "ref-1", Intent: "intent-1", Fief: "fief-1", Instrument: instrument(t), Side: execution.SideBuy,
		Quantity: units(10), Limit: pln(t, "100"), Open: true, Filled: units(filled),
	}
}

// atBroker is the order s as the broker has it, with filled units filled.
func atBroker(s *execution.Sent, state execution.ReportedState, filled int64) execution.ReportedOrder {
	return execution.ReportedOrder{Ref: s.Ref, Instrument: s.Instrument, Side: s.Side, Quantity: s.Quantity, Limit: s.Limit, Filled: units(filled), State: state}
}

// kinds returns the differences' kinds.
func kinds(found []execution.Difference) []execution.DifferenceKind {
	out := make([]execution.DifferenceKind, 0, len(found))
	for i := range found {
		out = append(out, found[i].Kind)
	}
	return out
}

func TestCompareOrders(t *testing.T) {
	t.Parallel()
	const open, filled, cancelled = execution.ReportedOpen, execution.ReportedFilled, execution.ReportedCancelled
	done := func(s *execution.Sent) { s.Open = false }
	for name, tt := range map[string]struct {
		booked int64
		change func(*execution.Sent)
		state  execution.ReportedState // Empty for an order the broker doesn't know.
		has    int64
		report func(*execution.ReportedOrder)
		want   execution.DifferenceKind
	}{
		"agree, open":                    {booked: 4, state: open, has: 4},
		"agree, filled":                  {booked: 10, change: done, state: filled, has: 10},
		"agree, forgotten once done":     {booked: 10, change: done},
		"filled more than booked":        {booked: 4, state: open, has: 6, want: execution.DiffUnreportedFill},
		"filled after the end":           {booked: 4, change: done, state: cancelled, has: 5, want: execution.DiffUnreportedFill},
		"booked more than filled":        {booked: 6, state: open, has: 4, want: execution.DiffOverbooked},
		"booked lately":                  {booked: 6, change: func(s *execution.Sent) { s.Late = units(2) }, state: open, has: 4},
		"booked lately and more":         {booked: 6, change: func(s *execution.Sent) { s.Late = units(1) }, state: open, has: 4, want: execution.DiffOverbooked},
		"cancel confirmed more":          {booked: 4, change: func(s *execution.Sent) { s.Open, s.Pending = false, units(2) }, state: cancelled, has: 4, want: execution.DiffMissingFill},
		"settled by the owner":           {booked: 4, change: func(s *execution.Sent) { s.Open, s.Settled = false, true }, state: cancelled, has: 6},
		"cancelled and not told":         {booked: 4, state: cancelled, has: 4, want: execution.DiffUnreportedEnd},
		"unknown to the broker":          {want: execution.DiffUnknownOrder},
		"unknown while it is sent":       {change: func(s *execution.Sent) { s.Sending = true }},
		"unknown so soon":                {change: func(s *execution.Sent) { s.Recent = true }},
		"sent, and filled already":       {change: func(s *execution.Sent) { s.Sending = true }, state: open, has: 3, want: execution.DiffUnreportedFill},
		"unknown, and lacks fills":       {booked: 4, change: func(s *execution.Sent) { s.Open, s.Pending = false, units(2) }, want: execution.DiffMissingFill},
		"unknown, settled by the owner":  {booked: 4, change: func(s *execution.Sent) { s.Open, s.Settled = false, true }},
		"done here just now":             {change: func(s *execution.Sent) { s.Open, s.Recent = false, true }, state: open},
		"agree, just now":                {booked: 10, change: func(s *execution.Sent) { s.Open, s.Recent = false, true }, state: filled, has: 10},
		"done here and open there":       {change: done, state: open, want: execution.DiffStillOpen},
		"another quantity":               {state: open, report: func(o *execution.ReportedOrder) { o.Quantity = units(11) }, want: execution.DiffOtherTerms},
		"another limit":                  {state: open, report: func(o *execution.ReportedOrder) { o.Limit = pln(t, "101") }, want: execution.DiffOtherTerms},
		"another side":                   {state: open, report: func(o *execution.ReportedOrder) { o.Side = execution.SideSell }, want: execution.DiffOtherTerms},
		"another instrument":             {state: open, report: func(o *execution.ReportedOrder) { o.Instrument = ledger.Instrument{Symbol: "OTHER"} }, want: execution.DiffOtherTerms},
		"another quantity, and overdone": {booked: 4, state: open, report: func(o *execution.ReportedOrder) { o.Quantity = units(11) }, want: execution.DiffOtherTerms},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := sentOrder(t, tt.booked)
			if tt.change != nil {
				tt.change(&s)
			}
			o := atBroker(&s, tt.state, tt.has)
			if tt.report != nil {
				tt.report(&o)
			}
			checkOrder(t, &s, &o, tt.want)
		})
	}
}

// checkOrder fails the test unless the order s, which the broker has as o, or not
// at all when o has no state, differs by want alone.
func checkOrder(t *testing.T, s *execution.Sent, o *execution.ReportedOrder, want execution.DifferenceKind) {
	t.Helper()
	f := &execution.Figures{}
	if o.State != "" {
		f.Orders = append(f.Orders, *o)
	}
	got := kinds(execution.Compare(&execution.Books{Sent: []execution.Sent{*s}}, f))
	if want == "" && len(got) != 0 || want != "" && !slices.Equal(got, []execution.DifferenceKind{want}) {
		t.Errorf("found %v, want %q", got, want)
	}
	if match := s.Matches(f.Orders); match != (want == "" && !s.Open && !s.Recent && s.Late.IsZero()) {
		t.Errorf("the order matches: %t", match)
	}
}

// TestOrderEndsOnItsOwnClock follows an order whose fill never comes, which the broker is
// done with ten minutes later, and one of whose fills is booked after that: its end is
// found besides the fill, and starts the time of its own then, which nothing booked
// starts anew. The fill keeps its time too, though the order is ended meanwhile.
func TestOrderEndsOnItsOwnClock(t *testing.T) {
	t.Parallel()
	at, patience := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC), execution.Patience{Confirm: 30 * time.Minute, InFlight: 2 * time.Minute}
	var before []execution.Finding
	compare := func(after time.Duration, booked, pending int64, state execution.ReportedState) string {
		s := sentOrder(t, booked)
		s.Open, s.Pending, s.Changed = pending == 0, units(pending), at.Add(after)
		b := &execution.Books{Sent: []execution.Sent{s}}
		f := &execution.Figures{}
		if state != "" {
			f.Orders = append(f.Orders, atBroker(&s, state, 6))
		}
		found := execution.Compare(b, f)
		now := at.Add(after)
		before = execution.Judge(found, b.StillAbout(before, now, time.Second), 0, now, patience)
		out := make([]string, 0, len(before))
		for i := range before {
			says := string(before[i].Kind) + " " + now.Sub(before[i].Since).String()
			if patience.Ends(&before[i], now) {
				says += " ends"
			}
			out = append(out, says)
		}
		return strings.Join(out, ", ")
	}
	for _, step := range []struct {
		after           time.Duration
		booked, pending int64
		state           execution.ReportedState
		want            string
	}{
		{0, 0, 0, execution.ReportedOpen, "unreported_fill 0s"},
		{10 * time.Minute, 0, 0, execution.ReportedCancelled, "unreported_fill 10m0s, unreported_end 0s"},
		{11 * time.Minute, 2, 0, execution.ReportedCancelled, "unreported_fill 0s, unreported_end 1m0s"},
		{12 * time.Minute, 2, 0, execution.ReportedCancelled, "unreported_fill 1m0s, unreported_end 2m0s ends"},
		{13 * time.Minute, 2, 4, execution.ReportedCancelled, "unreported_fill 2m0s"},
		{14 * time.Minute, 2, 4, "", "missing_fill 3m0s"}, // The broker has forgotten the order.
	} {
		if got := compare(step.after, step.booked, step.pending, step.state); got != step.want {
			t.Errorf("after %s: %q, want %q", step.after, got, step.want)
		}
	}
}

func TestTwoOrdersUnderOneReferenceDiffer(t *testing.T) {
	t.Parallel()
	s := sentOrder(t, 0)
	o := atBroker(&s, execution.ReportedOpen, 0)
	found := execution.Compare(&execution.Books{Sent: []execution.Sent{s}}, &execution.Figures{Orders: []execution.ReportedOrder{o, o}})
	if got := kinds(found); !slices.Equal(got, []execution.DifferenceKind{execution.DiffDuplicateOrder}) {
		t.Errorf("found %v, want the two orders", got)
	}
}

// account is what the broker has: units of the test instrument and cash.
func account(t *testing.T, held int64, cash string, orders ...execution.ReportedOrder) *execution.Figures {
	t.Helper()
	m := pln(t, cash)
	return &execution.Figures{
		Orders: orders, Units: map[ledger.Instrument]kernel.Quantity{instrument(t): units(held)}, Cash: map[kernel.Currency]kernel.Money{m.Currency(): m},
	}
}

// share is a fief's units of the test instrument and unspent cash.
func share(t *testing.T, fief fiefs.ID, held int64, unspent string) execution.Share {
	t.Helper()
	return execution.Share{Fief: fief, Units: map[ledger.Instrument]kernel.Quantity{instrument(t): units(held)}, Unspent: pln(t, unspent)}
}

// TestCompareAccounts checks that only what the account lacks is a difference,
// and what is on its way isn't.
func TestCompareAccounts(t *testing.T) {
	t.Parallel()
	two := []execution.Share{share(t, "fief-1", 6, "500"), share(t, "fief-2", 4, "300")}
	sale := sentOrder(t, 1)
	sale.Side = execution.SideSell
	soldMore := atBroker(&sale, execution.ReportedOpen, 3)
	lateBuy := sentOrder(t, 5)
	lateBuy.Late = units(5)
	lateSale := sentOrder(t, 5)
	lateSale.Side, lateSale.Late, lateSale.Brought = execution.SideSell, units(5), pln(t, "499")
	units2 := []execution.DifferenceKind{execution.DiffMissingUnits, execution.DiffMissingUnits}
	cash2 := []execution.DifferenceKind{execution.DiffMissingCash, execution.DiffMissingCash}
	for name, tt := range map[string]struct {
		sent    []execution.Sent
		figures *execution.Figures
		want    []execution.DifferenceKind
	}{
		"exactly the fiefs'":           {figures: account(t, 10, "800")},
		"the owner's own above":        {figures: account(t, 90, "70000")},
		"units missing":                {figures: account(t, 9, "800"), want: units2},
		"cash missing":                 {figures: account(t, 10, "799.99"), want: cash2},
		"no cash at all":               {figures: &execution.Figures{Units: account(t, 10, "0").Units}, want: cash2},
		"a sale not reported yet":      {sent: []execution.Sent{sale}, figures: account(t, 8, "800", soldMore), want: []execution.DifferenceKind{execution.DiffUnreportedFill}},
		"more gone than the sale sold": {sent: []execution.Sent{sale}, figures: account(t, 7, "800", soldMore), want: append([]execution.DifferenceKind{execution.DiffUnreportedFill}, units2...)},
		"a buy not in the figures yet": {sent: []execution.Sent{lateBuy}, figures: account(t, 5, "800", atBroker(&lateBuy, execution.ReportedOpen, 5))},
		"a sale's cash not there yet":  {sent: []execution.Sent{lateSale}, figures: account(t, 10, "301", atBroker(&lateSale, execution.ReportedOpen, 5))},
		"less than without it":         {sent: []execution.Sent{lateSale}, figures: account(t, 10, "300", atBroker(&lateSale, execution.ReportedOpen, 5)), want: cash2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			found := execution.Compare(&execution.Books{Shares: two, Sent: tt.sent}, tt.figures)
			if got := kinds(found); !slices.Equal(got, tt.want) {
				t.Errorf("found %v, want %v", got, tt.want)
			}
		})
	}
}

// TestFiefWithNothingInTheAccountLacksNothing checks that a shortage is only of
// the fiefs that have what is short.
func TestFiefWithNothingInTheAccountLacksNothing(t *testing.T) {
	t.Parallel()
	b := &execution.Books{Shares: []execution.Share{share(t, "fief-1", 6, "0"), {Fief: "fief-2", Unspent: pln(t, "300")}}}
	for _, d := range execution.Compare(b, account(t, 0, "0")) {
		if want := map[execution.DifferenceKind]fiefs.ID{execution.DiffMissingUnits: "fief-1", execution.DiffMissingCash: "fief-2"}[d.Kind]; d.Fief != want {
			t.Errorf("%s is %s's, want %s's", d.Kind, d.Fief, want)
		}
	}
}

func TestJudgeConfirmsWhatStays(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	patience := execution.Patience{Confirm: 20 * time.Second, InFlight: 2 * time.Minute}
	missing := func(has, broker int64) execution.Difference {
		return execution.Difference{Kind: execution.DiffMissingUnits, Fief: "fief-1", Ledger: units(has).Decimal(), Broker: units(broker).Decimal()}
	}
	other := missing(10, 6)
	other.Fief = "fief-2"
	late := execution.Difference{Kind: execution.DiffUnreportedFill, Fief: "fief-1", Intent: "i", Ledger: units(2).Decimal(), Broker: units(3).Decimal()}
	more := late
	more.Broker = units(9).Decimal()
	booked := late
	booked.Ledger = units(3).Decimal()
	for name, tt := range map[string]struct {
		first, then execution.Difference
		after       time.Duration
		confirmed   bool
	}{
		"too soon":                        {missing(10, 6), missing(10, 6), 19 * time.Second, false},
		"long enough":                     {missing(10, 6), missing(10, 6), 20 * time.Second, true},
		"the same lack of other figures":  {missing(10, 6), missing(12, 8), time.Hour, true},
		"a lack that grows":               {missing(10, 6), missing(10, 5), 20 * time.Second, true},
		"a lack that shrinks":             {missing(10, 6), missing(10, 9), 20 * time.Second, true},
		"another fief's lack":             {missing(10, 6), other, time.Hour, false},
		"a late fill, in time":            {late, late, 119 * time.Second, false},
		"a late fill, too late":           {late, late, 2 * time.Minute, true},
		"a late fill, and another behind": {late, more, 2 * time.Minute, true},
		"a late fill, and one booked":     {late, booked, time.Hour, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			first := execution.Judge([]execution.Difference{tt.first}, nil, 0, at, patience)
			if len(first) != 1 || first[0].Confirmed || !first[0].Since.Equal(at) {
				t.Fatalf("seen once: %+v", first)
			}
			then := execution.Judge([]execution.Difference{tt.then}, first, 0, at.Add(tt.after), patience)
			if then[0].Confirmed != tt.confirmed {
				t.Errorf("confirmed: %t, want %t", then[0].Confirmed, tt.confirmed)
			}
			if then[0].ConfirmedIn(first) || then[0].ConfirmedIn(then) != tt.confirmed {
				t.Error("it isn't confirmed where it was")
			}
		})
	}
}

// TestNothingSuspendsSoonerThanTheOwnerSet checks that a difference something on its way
// explains counts after the longer of the two durations, whichever that is.
func TestNothingSuspendsSoonerThanTheOwnerSet(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	patience := execution.Patience{Confirm: 30 * time.Minute, InFlight: 2 * time.Minute}
	for _, kind := range execution.DifferenceKinds() {
		found := []execution.Difference{{Kind: kind, Fief: "fief-1", Intent: "i"}}
		first := execution.Judge(found, nil, 0, at, patience)
		counts := 30 * time.Minute
		if kind == execution.DiffUnreportedEnd { // The gateway ends that order by itself after InFlight.
			counts = 32 * time.Minute
		}
		if execution.Judge(found, first, 0, at.Add(counts-time.Second), patience)[0].Confirmed {
			t.Errorf("%s counts before %s are over", kind, counts)
		}
		if !execution.Judge(found, first, 0, at.Add(counts), patience)[0].Confirmed {
			t.Errorf("%s doesn't count after %s", kind, counts)
		}
	}
}

// TestTimeNobodyComparedDoesntConfirm checks that a difference seen at both ends of
// an outage is confirmed only by the time it was seen in, and that one confirmed
// before stays so.
func TestTimeNobodyComparedDoesntConfirm(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 3, 2, 10, 0, 0, 0, time.UTC)
	patience := execution.Patience{Confirm: 20 * time.Second, InFlight: 2 * time.Minute}
	found := []execution.Difference{{Kind: execution.DiffMissingUnits, Fief: "fief-1"}}
	outage := time.Hour
	before := execution.Judge(found, nil, 0, at, patience)
	at = at.Add(outage + 19*time.Second)
	after := execution.Judge(found, before, outage, at, patience)
	if after[0].Confirmed {
		t.Error("an outage confirmed it")
	}
	at = at.Add(time.Second)
	confirmed := execution.Judge(found, after, 0, at, patience)
	if !confirmed[0].Confirmed {
		t.Error("it isn't confirmed though it was seen for as long as patience asks")
	}
	if again := execution.Judge(found, confirmed, outage, at.Add(outage), patience); !again[0].Confirmed {
		t.Error("an outage made a confirmed one unconfirmed")
	}
}

// TestUnspentNeedsWhatReservationsMaySpend checks that what open orders hold
// isn't expected in the account.
func TestUnspentNeedsWhatReservationsMaySpend(t *testing.T) {
	t.Parallel()
	f := activeFief(t)
	lease, used := f.Budget.Lease().Amount(), f.Budget.Usage()
	want := lease.Amount().Sub(used.Reserved.Amount()).Sub(used.Cost.Amount()).Sub(used.Shortfall.Amount())
	if got := execution.UnspentOf(&f.Budget); got.Amount().Cmp(want) != 0 || !got.Currency().Equal(lease.Currency()) {
		t.Errorf("unspent is %s, want %s", got.Amount(), want)
	}
}

func TestExplainedKinds(t *testing.T) {
	t.Parallel()
	var explained []execution.DifferenceKind
	for _, k := range execution.DifferenceKinds() {
		if k.Explained() {
			explained = append(explained, k)
		}
	}
	if want := []execution.DifferenceKind{execution.DiffUnreportedFill, execution.DiffMissingFill, execution.DiffUnreportedEnd}; !slices.Equal(explained, want) {
		t.Errorf("explained: %v, want %v", explained, want)
	}
}

// TestMayHaveFilled has the owner settle an order of an account whose fief holds 10
// units: only units that add up say that nothing more of it was filled.
func TestMayHaveFilled(t *testing.T) {
	t.Parallel()
	sale := func(s *execution.Sent) { s.Side = execution.SideSell }
	for name, tt := range map[string]struct {
		order       func(*execution.Sent)
		other       func(*execution.Sent) // Nil for no other order.
		own, holds  int64
		unbooked    int64
		want, noRef bool
	}{
		"adds up":                             {holds: 10},
		"adds up with the owner's":            {own: 3, holds: 13},
		"adds up, a sale":                     {order: sale, holds: 10},
		"more than the ledger knows":          {holds: 14, want: true},
		"more, and the owner says fewer":      {own: 3, holds: 14, want: true},
		"what the broker says is filled":      {unbooked: 4, holds: 14},
		"more than the broker says":           {unbooked: 4, holds: 15, want: true},
		"what the broker says is sold":        {order: sale, unbooked: 4, holds: 6},
		"more sold than the broker says":      {order: sale, unbooked: 4, holds: 5, want: true},
		"fewer after a sale":                  {order: sale, holds: 8, want: true},
		"fewer than the ledger has":           {holds: 8, want: true},
		"fewer than the owner says":           {own: 3, holds: 12, want: true},
		"units booked lately":                 {order: func(s *execution.Sent) { s.Late = units(2) }, holds: 10, want: true},
		"another's units booked lately":       {other: func(s *execution.Sent) { s.Open, s.Late = false, units(2) }, holds: 10, want: true},
		"another open buy":                    {other: func(*execution.Sent) {}, holds: 10},
		"another open sale":                   {other: sale, holds: 10, want: true},
		"another sale that lacks fills":       {other: func(s *execution.Sent) { sale(s); s.Open, s.Pending = false, units(2) }, holds: 10, want: true},
		"another sale the owner settled":      {other: func(s *execution.Sent) { sale(s); s.Open, s.Pending, s.Settled = false, units(2), true }, holds: 10},
		"another sale that is done":           {other: func(s *execution.Sent) { sale(s); s.Open = false }, holds: 10},
		"another instrument's open sale":      {other: func(s *execution.Sent) { sale(s); s.Instrument = ledger.Instrument{Symbol: "OTHER"} }, holds: 10},
		"an order that isn't among the books": {holds: 10, noRef: true, want: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			order, ref := sentOrder(t, 0), execution.ClientRef("ref-1")
			if tt.order != nil {
				tt.order(&order)
			}
			b := &execution.Books{Shares: []execution.Share{share(t, "fief-1", 4, "0"), share(t, "fief-2", 6, "0")}, Sent: []execution.Sent{order}}
			if tt.other != nil {
				other := sentOrder(t, 0)
				other.Ref = "ref-2"
				tt.other(&other)
				b.Sent = append(b.Sent, other)
			}
			if tt.noRef {
				ref = "ref-3"
			}
			if got := b.MayHaveFilled(ref, account(t, tt.holds, "0"), units(tt.own), units(tt.unbooked)); got != tt.want {
				t.Errorf("it may have filled: %t, want %t", got, tt.want)
			}
		})
	}
}

// TestStillAbout checks that what a comparison found of an order counts no more once
// something may have happened to the order since, and that all else does.
func TestStillAbout(t *testing.T) {
	t.Parallel()
	then := time.Date(2026, 3, 2, 10, 0, 0, 0, time.UTC)
	found := []execution.Finding{
		{Difference: execution.Difference{Kind: execution.DiffUnknownOrder, Ref: "one"}},
		{Difference: execution.Difference{Kind: execution.DiffStillOpen, Ref: "stray"}},
		{Difference: execution.Difference{Kind: execution.DiffUnreportedEnd, Ref: "one"}},
		{Difference: execution.Difference{Kind: execution.DiffMissingUnits}},
	}
	for name, tt := range map[string]struct {
		changed time.Duration
		want    int
	}{
		"long before":             {changed: -time.Hour, want: 4},
		"before, on any clock":    {changed: -10 * time.Second, want: 4},
		"since, on another clock": {changed: -9 * time.Second, want: 3},
		"at the same time":        {want: 3},
		"since":                   {changed: time.Second, want: 3},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := &execution.Books{Sent: []execution.Sent{{Ref: "one", Changed: then.Add(tt.changed)}}}
			got := b.StillAbout(found, then, 10*time.Second)
			if len(got) != tt.want || got[len(got)-1].Kind != execution.DiffMissingUnits || (got[0].Ref == "one") != (tt.want == 4) {
				t.Errorf("still about the orders: %+v, want %d", got, tt.want)
			}
		})
	}
}
