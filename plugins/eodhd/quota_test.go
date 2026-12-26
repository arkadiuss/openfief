package main

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation/eodhd"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
)

// meteredEODHD lists every ISIN on Warsaw, but those of unlisted, with one close on the
// day asked up to, and refuses with refusal once it answered left requests.
type meteredEODHD struct {
	marketData

	left     int
	refusal  error
	unlisted []string
	asked    int
}

func (m *meteredEODHD) Listings(_ context.Context, isin ledger.ISIN) ([]eodhd.Listing, error) {
	if err := m.take(); err != nil {
		return nil, err
	}
	if slices.Contains(m.unlisted, isin.String()) {
		return nil, nil
	}
	return []eodhd.Listing{{ISIN: isin, Code: isin.String(), Exchange: "WAR", Currency: "PLN"}}, nil
}

func (m *meteredEODHD) Closes(_ context.Context, _ string, _, to kernel.Date) ([]eodhd.Close, error) {
	if err := m.take(); err != nil {
		return nil, err
	}
	return []eodhd.Close{{Date: to, Close: kernel.NewDecimal(42, 0)}}, nil
}

// take counts a request and refuses it when none is left.
func (m *meteredEODHD) take() error {
	m.asked++
	if m.left == 0 {
		return m.refusal
	}
	m.left--
	return nil
}

// syntheticISINs returns n synthetic ISINs in order, each with a valid check digit.
func syntheticISINs(t *testing.T, n int) []string {
	t.Helper()
	var out []string
	for i := range n {
		for digit := range 10 {
			s := fmt.Sprintf("XX0000QTA%02d%d", i, digit)
			if _, err := ledger.ParseISIN(s); err == nil {
				out = append(out, s)
				break
			}
		}
	}
	if len(out) != n {
		t.Fatalf("%d synthetic ISINs, want %d", len(out), n)
	}
	return out
}

// meteredSyncs syncs one connector day after day as the core does: each sync gets the
// watermark the last one that succeeded returned.
type meteredSyncs struct {
	src       *meteredEODHD
	indices   []string
	watermark string
	log       *slog.Logger
}

// syncOn syncs isins on date with left requests, and returns the ISINs and indices that
// got a value, in the order they were fetched, and the missing prices (missingText).
func (m *meteredSyncs) syncOn(t *testing.T, date string, left int, isins []string) ([]string, []*connectorv1.MissingPrices, error) {
	t.Helper()
	today := day(t, date)
	c := &connector{
		secrets: secretsDir(t, fakeKey), now: func() time.Time { return endOf(today) },
		source: func(string) marketData { return m.src }, log: m.log,
	}
	m.src.left, m.src.asked = left, 0
	req := &connectorv1.SyncRequest{BatchId: "b-1", Watermark: m.watermark, Indices: m.indices}
	for _, isin := range isins {
		req.Instruments = append(req.Instruments, &connectorv1.Instrument{Isin: isin, Symbol: "S"})
	}
	resp, err := c.Sync(t.Context(), connect.NewRequest(req))
	if err != nil {
		return nil, nil, err
	}
	m.watermark = resp.Msg.GetWatermark()
	var priced []string
	for _, p := range resp.Msg.GetDelivery().GetPrices() {
		priced = append(priced, p.GetInstrument().GetIsin())
	}
	for _, l := range resp.Msg.GetDelivery().GetIndexLevels() {
		priced = append(priced, l.GetIndex())
	}
	if problems := resp.Msg.GetDelivery().GetProblems(); len(problems) > 0 {
		t.Errorf("%s: problems %v, want none: an instrument without a price isn't a row left out", date, problems)
	}
	return priced, resp.Msg.GetDelivery().GetMissingPrices(), nil
}

// missingText writes missing prices as their kinds and counts, "quota-used-up 2".
func missingText(in []*connectorv1.MissingPrices) string {
	out := make([]string, 0, len(in))
	for _, m := range in {
		kind := strings.TrimPrefix(m.GetKind().String(), "MISSING_PRICES_KIND_")
		out = append(out, fmt.Sprintf("%s %d", strings.ReplaceAll(strings.ToLower(kind), "_", "-"), m.GetCount()))
	}
	return strings.Join(out, ", ")
}

// TestAUsedUpQuotaKeepsWhatWasFetched has EODHD refuse after the third of five
// instruments, two syncs in a row: each stores what it fetched, and by the second every
// instrument has its price. An instrument whose listing is known costs one request.
func TestAUsedUpQuotaKeepsWhatWasFetched(t *testing.T) {
	t.Parallel()
	m, isins := &meteredSyncs{src: &meteredEODHD{refusal: eodhd.ErrQuotaUsedUp}}, syntheticISINs(t, 5)
	for _, tt := range []struct {
		date string
		left int
		want string
	}{
		{"2025-01-02", 6, strings.Join(isins[:3], " ")},
		{"2025-01-03", 5, strings.Join([]string{isins[3], isins[4], isins[0]}, " ")},
	} {
		priced, missing, err := m.syncOn(t, tt.date, tt.left, isins)
		if err != nil {
			t.Errorf("the sync of %s stored nothing: %v", tt.date, err)
			continue
		}
		if got := strings.Join(priced, " "); got != tt.want {
			t.Errorf("%s: prices of %s, want %s", tt.date, got, tt.want)
		}
		if missingText(missing) != "quota-used-up 2" {
			t.Errorf("%s: missing prices %q, want quota-used-up 2", tt.date, missingText(missing))
		}
		if m.src.asked != tt.left+1 {
			t.Errorf("%s: %d requests, want none after the first refusal", tt.date, m.src.asked)
		}
	}
}

// refusalCase is a sync that EODHD refuses after it answered left requests.
type refusalCase struct {
	name     string
	refusal  error
	unlisted []string
	left     int
	// want are the ones with a value, and waiting those that come first next time.
	want, waiting []string
	// found are the instruments whose listing is kept, when they aren't those of want.
	found   []string
	missing string
}

// TestARefusalKeepsTheRestWaiting has EODHD refuse at other places than between two
// instruments, the very first request among them, and for other reasons.
func TestARefusalKeepsTheRestWaiting(t *testing.T) {
	t.Parallel()
	isins := syntheticISINs(t, 4)
	tests := []refusalCase{
		{
			name: "the search is answered and the closes are not", refusal: eodhd.ErrQuotaUsedUp, left: 5,
			want: isins[:2], waiting: []string{isins[2], isins[3], "WIG20"}, found: isins[:3], missing: "quota-used-up 3",
		},
		{
			name: "at an index", refusal: eodhd.ErrQuotaUsedUp, left: 8,
			want: isins, waiting: []string{"WIG20"}, missing: "quota-used-up 1",
		},
		{
			name: "too many requests in a minute", refusal: eodhd.ErrTooManyRequests, left: 2,
			want: isins[:1], waiting: []string{isins[1], isins[2], isins[3], "WIG20"},
			missing: "too-many-requests 4",
		},
		{
			name: "after an instrument EODHD doesn't list", refusal: eodhd.ErrQuotaUsedUp, unlisted: isins[:1], left: 1,
			waiting: []string{isins[1], isins[2], isins[3], "WIG20"}, missing: "quota-used-up 4, not-listed 1",
		},
		{
			name: "the quota is used up already", refusal: eodhd.ErrQuotaUsedUp, left: 0,
			waiting: []string{isins[0], isins[1], isins[2], isins[3], "WIG20"}, missing: "quota-used-up 5",
		},
		{
			name: "it runs out at the first closes", refusal: eodhd.ErrQuotaUsedUp, left: 1,
			waiting: []string{isins[0], isins[1], isins[2], isins[3], "WIG20"}, found: isins[:1], missing: "quota-used-up 5",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			checkRefusal(t, &tt, isins)
		})
	}
}

// checkRefusal checks one case of TestARefusalKeepsTheRestWaiting.
func checkRefusal(t *testing.T, tt *refusalCase, isins []string) {
	t.Helper()
	// Each has a mark, which only a value may move.
	before := watermark{Prices: map[string]string{}, Indices: map[string]string{"WIG20": "2025-01-01"}, Listings: map[string]foundListing{}}
	for _, isin := range isins {
		before.Prices[isin] = "2025-01-01"
	}
	m := &meteredSyncs{src: &meteredEODHD{refusal: tt.refusal, unlisted: tt.unlisted}, indices: []string{"WIG20"}, watermark: before.String()}
	priced, missing, err := m.syncOn(t, "2025-01-02", tt.left, isins)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if diff := cmp.Diff(tt.want, priced); diff != "" {
		t.Errorf("values (-want +got):\n%s", diff)
	}
	if got := missingText(missing); got != tt.missing {
		t.Errorf("missing prices %q, want %q", got, tt.missing)
	}
	for _, isin := range tt.want {
		before.Prices[isin] = "2025-01-02"
	}
	before.Waiting = tt.waiting
	found := tt.found
	if found == nil {
		found = tt.want
	}
	for _, isin := range found {
		before.keep(&eodhd.Listing{ISIN: mustISIN(isin), Code: isin, Exchange: "WAR", Currency: "PLN"}, day(t, "2025-01-02"))
	}
	if m.watermark != before.String() {
		t.Errorf("watermark %s, want %s", m.watermark, before)
	}
}

// TestFailuresOfTheWholeSync checks which failures are the whole sync's: too many requests
// at the first one, which the core's own wait answers, and any status but the two that
// refuse further requests, wherever it comes.
func TestFailuresOfTheWholeSync(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name    string
		refusal error
		left    int
		reason  string
	}{
		{name: "too many requests before the first", refusal: eodhd.ErrTooManyRequests, reason: "EODHD asks for a pause"},
		{name: "a wrong key later on", refusal: fmt.Errorf("%w: 401", eodhd.ErrUnexpectedStatus), left: 4, reason: "unexpected EODHD response status: 401"},
		{name: "a forbidden request later on", refusal: fmt.Errorf("%w: 403", eodhd.ErrUnexpectedStatus), left: 4, reason: "unexpected EODHD response status: 403"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := &meteredSyncs{src: &meteredEODHD{refusal: tt.refusal}}
			_, _, err := m.syncOn(t, "2025-01-02", tt.left, syntheticISINs(t, 4))
			if connect.CodeOf(err) != connect.CodeUnavailable || !strings.Contains(err.Error(), tt.reason) {
				t.Errorf("Sync: %v, want Unavailable with %q", err, tt.reason)
			}
			if m.src.asked != tt.left+1 {
				t.Errorf("%d requests, want none after the refusal", m.src.asked)
			}
		})
	}
}

// TestNobodyWaitsForEver syncs for thirty days with a quota for only two or three of ten
// instruments, two of which EODHD doesn't list, while a new one is bought every third day
// until the twelfth: each one it lists gets a price at least every eighth day, a new one
// too, and the ones that were there first aren't put off by them.
func TestNobodyWaitsForEver(t *testing.T) {
	t.Parallel()
	const start, bought, longest = 10, 4, 8
	isins := syntheticISINs(t, start+bought)
	m := &meteredSyncs{src: &meteredEODHD{refusal: eodhd.ErrQuotaUsedUp, unlisted: isins[:2]}}
	last := map[string]int{}
	for d := 1; d <= 30; d++ {
		held := isins[:start+min(d/3, bought)]
		priced, _, err := m.syncOn(t, fmt.Sprintf("2025-01-%02d", d), 5, held)
		if err != nil {
			t.Fatalf("day %d: %v", d, err)
		}
		for _, isin := range priced {
			last[isin] = d
		}
		for i, isin := range held {
			since := last[isin]
			if i >= start {
				since = max(since, 3*(i-start+1)-1)
			}
			if i >= 2 && d-since > longest {
				t.Errorf("day %d: %s has had no price for %d days", d, isin, d-since)
			}
		}
	}
}

// TestTheLogSaysThatTheQuotaRanOut checks the plugin's log for a sync that prices
// something and one that prices nothing: it names no instrument.
func TestTheLogSaysThatTheQuotaRanOut(t *testing.T) {
	t.Parallel()
	for left, want := range map[int]string{2: "quota_used_up=true waiting=3", 0: "quota_used_up=true waiting=4"} {
		var out strings.Builder
		m := &meteredSyncs{src: &meteredEODHD{refusal: eodhd.ErrQuotaUsedUp}, log: slog.New(slog.NewTextHandler(&out, nil))}
		if _, _, err := m.syncOn(t, "2025-01-02", left, syntheticISINs(t, 4)); err != nil {
			t.Fatalf("with %d requests left: %v", left, err)
		}
		if got := out.String(); !strings.Contains(got, want) || strings.Contains(got, "QTA") {
			t.Errorf("with %d requests left the log is %q, want %q and no instrument", left, got, want)
		}
	}
}

func TestInOrder(t *testing.T) {
	t.Parallel()
	turns := func() []turn {
		return []turn{{key: "new"}, {key: "old", mark: "2025-01-01"}, {key: "older", mark: "2024-12-01"}, {key: "as old", mark: "2025-01-01"}, {key: "another new"}}
	}
	for _, tt := range []struct {
		name    string
		waiting []string
		want    string
	}{
		{name: "none waits: no mark first, then the oldest", want: "new, another new, older, old, as old"},
		{name: "those that wait come first, in their order", waiting: []string{"as old", "sold", "older"}, want: "as old, older, new, another new, old"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := make([]string, 0, 5)
			for _, in := range inOrder(turns(), tt.waiting) {
				got = append(got, in.key)
			}
			if s := strings.Join(got, ", "); s != tt.want {
				t.Errorf("order %s, want %s", s, tt.want)
			}
		})
	}
}
