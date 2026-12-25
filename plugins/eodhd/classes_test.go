package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation/eodhd"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
)

// classes are the ISINs of a sync by why it asks for them: watched are those only the
// config lists.
type classes struct{ held, fiefs, watched []string }

// syncClasses syncs c's instruments and the index FAKE20, which the config lists too and
// the request names when indexAsked, on 2025-01-02 with left requests, where waiting were
// refused in the last sync. It returns what got a value in the order it was fetched, and
// the missing prices.
func syncClasses(t *testing.T, c classes, indexAsked bool, left int, waiting ...string) ([]string, []*connectorv1.MissingPrices) {
	t.Helper()
	raw := rawConfig{Indices: []rawIndex{{Name: "FAKE20", Ticker: "FAKE20.INDX"}}}
	// The config lists one of each class, so that being listed there makes no difference.
	for _, isin := range slices.Concat(c.watched, c.fiefs[:1], c.held[:1]) {
		raw.Instruments = append(raw.Instruments, rawInstrument{ISIN: isin})
	}
	cfg, err := raw.parse()
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	today := day(t, "2025-01-02")
	con := &connector{
		cfg: cfg, secrets: secretsDir(t, fakeKey), today: func() kernel.Date { return today },
		source: func(string) marketData { return &meteredEODHD{left: left, refusal: eodhd.ErrQuotaUsedUp} },
	}
	marks := watermark{Waiting: waiting}
	req := &connectorv1.SyncRequest{BatchId: "b-1", Watermark: marks.String(), FiefIsins: c.fiefs}
	for _, isin := range slices.Concat(c.fiefs, c.held) {
		req.Instruments = append(req.Instruments, &connectorv1.Instrument{Isin: isin, Symbol: "S"})
	}
	if indexAsked {
		req.Indices = []string{"FAKE20"}
	}
	resp, err := con.Sync(t.Context(), connect.NewRequest(req))
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	var priced []string
	for _, p := range resp.Msg.GetDelivery().GetPrices() {
		if isin := p.GetInstrument().GetIsin(); !slices.Contains(priced, isin) {
			priced = append(priced, isin)
		}
	}
	for _, l := range resp.Msg.GetDelivery().GetIndexLevels() {
		priced = append(priced, l.GetIndex())
	}
	return priced, resp.Msg.GetDelivery().GetMissingPrices()
}

// TestHoldingsComeFirst has a quota run short: what the owner holds or targets is priced
// before what a fief may trade, and that before what only the config lists, whoever was
// refused last time; and the counts say how many of the missing ones the owner neither
// holds nor targets.
func TestHoldingsComeFirst(t *testing.T) {
	t.Parallel()
	isins := syntheticISINs(t, 6)
	all := classes{held: isins[4:], fiefs: isins[2:4], watched: isins[:2]}
	for _, tt := range []struct {
		name       string
		left       int
		indexAsked bool
		waiting    []string
		want       []string
		missing    string
	}{
		{name: "enough for one holding", left: 3, want: isins[4:5], missing: "6 secondary 5"},
		{name: "exactly the holdings", left: 4, want: isins[4:], missing: "5 secondary 5"},
		{name: "exactly the holdings and a target index", left: 5, indexAsked: true, want: append(slices.Clone(isins[4:]), "FAKE20"), missing: "4 secondary 4"},
		{name: "the holdings and a fief's", left: 6, want: []string{isins[4], isins[5], isins[2]}, missing: "4 secondary 4"},
		{
			name: "the others waited since the last sync", left: 6, waiting: []string{isins[0], isins[3], isins[5]},
			want: []string{isins[5], isins[4], isins[3]}, missing: "4 secondary 4",
		},
		{name: "enough for all but the watched", left: 8, want: []string{isins[4], isins[5], isins[2], isins[3]}, missing: "3 secondary 3"},
		{name: "enough for all", left: 13, want: []string{isins[4], isins[5], isins[2], isins[3], isins[0], isins[1], "FAKE20"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			priced, missing := syncClasses(t, all, tt.indexAsked, tt.left, tt.waiting...)
			if diff := cmp.Diff(tt.want, priced); diff != "" {
				t.Errorf("priced (-want +got):\n%s", diff)
			}
			got := make([]string, 0, 1)
			for _, m := range missing {
				got = append(got, fmt.Sprintf("%d secondary %d", m.GetCount(), m.GetSecondary()))
			}
			if s := strings.Join(got, ", "); s != tt.missing {
				t.Errorf("missing prices %q, want %q", s, tt.missing)
			}
		})
	}
}

// TestAnOlderCoreMarksNothing checks that all a request without marks names comes first,
// as a holding or target, before what only the config lists.
func TestAnOlderCoreMarksNothing(t *testing.T) {
	t.Parallel()
	isins := syntheticISINs(t, 4)
	cfg, err := (&rawConfig{Instruments: []rawInstrument{{ISIN: isins[0]}, {ISIN: isins[3]}}}).parse()
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	req := &connectorv1.SyncRequest{Instruments: []*connectorv1.Instrument{{Isin: isins[2], Symbol: "C"}, {Isin: isins[3], Symbol: "D"}}}
	got, err := cfg.targetsFor(req)
	if err != nil {
		t.Fatalf("targetsFor: %v", err)
	}
	want := map[string]class{isins[0]: watched, isins[2]: held, isins[3]: held}
	for i := range got.instruments {
		if isin := got.instruments[i].isin.String(); got.instruments[i].class != want[isin] {
			t.Errorf("%s is of class %d, want %d", isin, got.instruments[i].class, want[isin])
		}
	}
}
