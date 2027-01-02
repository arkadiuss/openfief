package app

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// TestEveryUnknownFigureHasItsReason settles records as read: none is left without why, and a price that
// lacks has its day.
func TestEveryUnknownFigureHasItsReason(t *testing.T) {
	t.Parallel()
	today, err := kernel.ParseDate("2026-03-09")
	if err != nil {
		t.Fatal(err)
	}
	in := Instrument{Symbol: "AAA"}
	why := func(w string) Unknown { return Unknown{Why: w} }
	value, fall := &RecordedValue{}, &kernel.Decimal{}
	for name, c := range map[string]struct {
		read     bool
		in, want ReviewRecords
	}{
		"nothing read": {false, ReviewRecords{}, ReviewRecords{
			ValueUnknown: why(RecordFailed), FallUnknown: why(RecordFailed), LimitUnknown: why(RecordFailed), HoldingsUnknown: why(RecordFailed),
		}},
		"not open": {true, ReviewRecords{}, ReviewRecords{ValueUnknown: why(RecordNotOpen), FallUnknown: why(RecordNotOpen)}},
		"no price": {true, ReviewRecords{ValueUnknown: Unknown{Why: "no_price", Instrument: in}}, ReviewRecords{
			ValueUnknown: Unknown{Why: "no_price", Instrument: in, Day: today}, FallUnknown: Unknown{Why: "no_price", Instrument: in, Day: today},
		}},
		"valuing failed": {false, ReviewRecords{ValueUnknown: why(RecordFailed)}, ReviewRecords{ValueUnknown: why(RecordFailed), FallUnknown: why(RecordFailed)}},
		"known":          {true, ReviewRecords{Value: value, Fall: fall}, ReviewRecords{Value: value, Fall: fall}},
		"no fall":        {true, ReviewRecords{Value: value}, ReviewRecords{Value: value, FallUnknown: why(RecordFailed)}},
	} {
		got := c.in
		got.settle(c.read, today)
		if diff := cmp.Diff(c.want, got, cmp.Comparer(func(a, b kernel.Decimal) bool { return a.Cmp(b) == 0 })); diff != "" {
			t.Errorf("%s (-want +got):\n%s", name, diff)
		}
	}
}
