package ingest_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/ingest"
)

func TestSumMissingPrices(t *testing.T) {
	t.Parallel()
	quota := func(n int) ingest.MissingPrices {
		return ingest.MissingPrices{Kind: ingest.MissingQuotaUsedUp, Count: n}
	}
	some := func(count, secondary int) ingest.MissingPrices {
		return ingest.MissingPrices{Kind: ingest.MissingQuotaUsedUp, Count: count, Secondary: secondary}
	}
	for _, tt := range []struct {
		name string
		in   []ingest.MissingPrices
		want []ingest.MissingPrices
	}{
		{name: "none"},
		{
			name: "one entry per kind, in the kinds' order",
			in:   []ingest.MissingPrices{{Kind: ingest.MissingNotListed, Count: 1}, quota(2), {Kind: ingest.MissingNotListed, Count: 3}},
			want: []ingest.MissingPrices{quota(2), {Kind: ingest.MissingNotListed, Count: 4}},
		},
		{name: "an entry without a positive count is left out", in: []ingest.MissingPrices{quota(0), quota(-4)}},
		{
			name: "a kind that isn't one is another reason",
			in:   []ingest.MissingPrices{{Count: 1}, {Kind: 99, Count: 2}, {Kind: -1, Count: 3}},
			want: []ingest.MissingPrices{{Kind: ingest.MissingOther, Count: 6}},
		},
		{name: "a count is capped", in: []ingest.MissingPrices{quota(1 << 40)}, want: []ingest.MissingPrices{quota(ingest.MaxMissingPricesCount)}},
		{
			name: "so is the sum of a kind's counts", in: []ingest.MissingPrices{quota(ingest.MaxMissingPricesCount), quota(1)},
			want: []ingest.MissingPrices{quota(ingest.MaxMissingPricesCount)},
		},
		{
			name: "entries above the limit don't count", in: slices.Repeat([]ingest.MissingPrices{quota(1)}, ingest.MaxMissingPricesEntries+5),
			want: []ingest.MissingPrices{quota(ingest.MaxMissingPricesEntries)},
		},
		{name: "secondary ones are summed too", in: []ingest.MissingPrices{some(3, 1), some(2, 2)}, want: []ingest.MissingPrices{some(5, 3)}},
		{name: "a wrong number of secondary ones counts as none", in: []ingest.MissingPrices{some(3, 4), some(2, -1)}, want: []ingest.MissingPrices{quota(5)}},
		{
			name: "the cap never hides one that isn't secondary", in: []ingest.MissingPrices{some(ingest.MaxMissingPricesCount, ingest.MaxMissingPricesCount), quota(1)},
			want: []ingest.MissingPrices{some(ingest.MaxMissingPricesCount, ingest.MaxMissingPricesCount-1)},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, ingest.SumMissingPrices(tt.in)); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

func TestMissingPricesKindNames(t *testing.T) {
	t.Parallel()
	for kind := ingest.MissingOther; kind <= ingest.MissingCurrency; kind++ {
		if got, err := ingest.ParseMissingPricesKind(kind.String()); err != nil || got != kind {
			t.Errorf("ParseMissingPricesKind(%q) = %v, %v; want %v", kind, got, err, kind)
		}
	}
	if got := ingest.MissingPricesKind(0).String(); got != "MissingPricesKind(0)" {
		t.Errorf("the zero kind is %q", got)
	}
	for _, name := range []string{"", "MissingPricesKind(0)", "Other"} {
		if _, err := ingest.ParseMissingPricesKind(name); !errors.Is(err, ingest.ErrUnknownMissingPricesKind) {
			t.Errorf("ParseMissingPricesKind(%q): %v, want ErrUnknownMissingPricesKind", name, err)
		}
	}
}

func TestBroughtNoPrices(t *testing.T) {
	t.Parallel()
	last := time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
	missed := func(at time.Time) []ingest.StandingMissingPrices {
		return []ingest.StandingMissingPrices{{Kind: ingest.MissingNotListed, Count: 1, Last: last.Add(-time.Hour)}, {Kind: ingest.MissingQuotaUsedUp, Count: 5, Last: at}}
	}
	for _, tt := range []struct {
		name   string
		status ingest.SyncStatus
		want   bool
	}{
		{name: "never synced"},
		{name: "a connector that has no prices to bring", status: ingest.SyncStatus{LastSuccess: last}},
		{name: "none in the last sync, some before", status: ingest.SyncStatus{LastSuccess: last, LastPrices: last.Add(-time.Hour), MissingPrices: missed(last)}, want: true},
		{name: "none ever", status: ingest.SyncStatus{LastSuccess: last, MissingPrices: missed(last)}, want: true},
		{name: "some of them", status: ingest.SyncStatus{LastSuccess: last, LastPrices: last, MissingPrices: missed(last)}},
		{name: "nothing was new, and only an earlier sync missed some", status: ingest.SyncStatus{LastSuccess: last, LastPrices: last.Add(-time.Hour), MissingPrices: missed(last.Add(-time.Hour))}},
	} {
		if got := tt.status.BroughtNoPrices(); got != tt.want {
			t.Errorf("%s: BroughtNoPrices = %v, want %v", tt.name, got, tt.want)
		}
	}
}
