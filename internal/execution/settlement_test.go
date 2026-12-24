package execution_test

import (
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// TestAddsUp has the owner settle an order of an account whose ledger has 10 units and
// 500 PLN: only an account that has exactly that says that nothing more of it was filled.
func TestAddsUp(t *testing.T) {
	t.Parallel()
	type change = func(*execution.Sent)
	sale := func(s *execution.Sent) { s.Side = execution.SideSell }
	soldLess := func(s *execution.Sent) { s.Side, s.Open, s.Pending = execution.SideSell, false, units(2) }
	for name, tt := range map[string]struct {
		order, other    change // Nil for no other order.
		listed          int64  // What the broker's list says the other filled.
		late            []execution.Amounts
		holds, unbooked int64
		cash            string
		noRef, want     bool
	}{
		"the same":                       {holds: 10, cash: "500", want: true},
		"the same, a sale":               {order: sale, holds: 10, cash: "500", want: true},
		"a unit more":                    {holds: 11, cash: "500"},
		"a unit fewer":                   {holds: 9, cash: "500"},
		"a grosz more":                   {holds: 10, cash: "500.01"},
		"a grosz less":                   {holds: 10, cash: "499.99"},
		"what the broker says it bought": {unbooked: 4, holds: 14, cash: "99", want: true},
		"more than the broker says":      {unbooked: 4, holds: 15, cash: "99"},
		"what the broker says it sold":   {order: sale, unbooked: 4, holds: 6, cash: "899", want: true},
		"more sold than the broker says": {order: sale, unbooked: 4, holds: 5, cash: "899"},
		"a fill booked lately":           {order: func(s *execution.Sent) { s.Late = units(2) }, holds: 10, cash: "500"},
		"another's fill booked lately":   {other: func(s *execution.Sent) { s.Open, s.Late = false, units(2) }, listed: 2, holds: 10, cash: "500"},
		"another instrument's lately": {other: func(s *execution.Sent) {
			s.Open, s.Late, s.Instrument = false, units(2), ledger.Instrument{Symbol: "OTHER"}
		}, listed: 2, holds: 10, cash: "500"},
		"a direct trade booked lately":  {late: []execution.Amounts{amounts(t, 1, "-100")}, holds: 10, cash: "500"},
		"another open buy":              {other: func(*execution.Sent) {}, listed: 0, holds: 10, cash: "500", want: true},
		"another buy filled, unbooked":  {other: func(*execution.Sent) {}, listed: 3, holds: 10, cash: "500"},
		"another sale that lacks fills": {other: soldLess, listed: 0, holds: 10, cash: "500"},
		"another sale the owner settled": {
			other: func(s *execution.Sent) { soldLess(s); s.Settled = true }, holds: 10, cash: "500", want: true,
		},
		"another instrument's sale that lacks fills": {
			other: func(s *execution.Sent) { soldLess(s); s.Instrument = ledger.Instrument{Symbol: "OTHER"} }, holds: 10, cash: "500", want: true,
		},
		"an order that isn't among the books": {holds: 10, cash: "500", noRef: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			order, refs := sentOrder(t, 0), []execution.ClientRef{"ref-1"}
			if tt.order != nil {
				tt.order(&order)
			}
			b, f := &execution.Books{Holds: amounts(t, 10, "500"), Sent: []execution.Sent{order}, Late: tt.late}, account(t, tt.holds, tt.cash)
			if tt.other != nil {
				other := sentOrder(t, tt.listed)
				other.Ref, other.Filled = "ref-2", units(0)
				tt.other(&other)
				b.Sent = append(b.Sent, other)
				f.Orders = []execution.ReportedOrder{atBroker(&other, execution.ReportedOpen, tt.listed)}
			}
			if tt.noRef {
				refs = append(refs, "ref-3")
			}
			if got := b.AddsUp(refs, f, units(tt.unbooked)); got != tt.want {
				t.Errorf("it adds up: %t, want %t", got, tt.want)
			}
		})
	}
}

// TestBeside has the owner settle one of two orders of an instrument: the other has to be
// settled in the same step when nobody can account for it either.
func TestBeside(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		other  func(*execution.Sent)
		listed bool
		want   []execution.IntentID
	}{
		"open and not at the broker": {other: func(*execution.Sent) {}, want: []execution.IntentID{"intent-2"}},
		"open and listed":            {other: func(*execution.Sent) {}, listed: true},
		"lacks fills":                {other: func(s *execution.Sent) { s.Open, s.Pending = false, units(2) }, want: []execution.IntentID{"intent-2"}},
		"lacks fills, settled":       {other: func(s *execution.Sent) { s.Open, s.Pending, s.Settled = false, units(2), true }},
		"on its way":                 {other: func(s *execution.Sent) { s.Sending = true }},
		"just sent":                  {other: func(s *execution.Sent) { s.Recent = true }},
		"done":                       {other: func(s *execution.Sent) { s.Open = false }},
		"of another instrument":      {other: func(s *execution.Sent) { s.Instrument = ledger.Instrument{Symbol: "OTHER"} }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			one, other := sentOrder(t, 0), sentOrder(t, 0)
			other.Ref, other.Intent, other.Side = "ref-2", "intent-2", execution.SideSell
			tt.other(&other)
			b, f := &execution.Books{Sent: []execution.Sent{one, other}}, &execution.Figures{}
			if tt.listed {
				f.Orders = []execution.ReportedOrder{atBroker(&other, execution.ReportedOpen, 0)}
			}
			if got := b.Beside([]execution.ClientRef{"ref-1"}, f); !slices.Equal(got, tt.want) {
				t.Errorf("beside it are %q, want %q", got, tt.want)
			}
			if got := b.Beside([]execution.ClientRef{"ref-1", "ref-2"}, f); len(got) != 0 {
				t.Errorf("beside both are %q", got)
			}
		})
	}
}
