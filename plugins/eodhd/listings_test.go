package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"

	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
)

// keptListing is a watermark that marks FAKEW on 2025-01-02 and keeps its listing as code
// on exchange, found on found.
func keptListing(code, exchange, found string) string {
	return fmt.Sprintf(`{"prices":{%q:"2025-01-02"},"listings":{%q:{"code":%q,"exchange":%q,"currency":"PLN","found":%q}}}`,
		fakewISIN, fakewISIN, code, exchange, found)
}

// quietListing is a watermark that marks FAKEW on last and keeps its listing found on found.
func quietListing(last, found string) string {
	return strings.Replace(keptListing("FAKEW", "WAR", found), "2025-01-02", last, 1)
}

// TestAKeptListingSavesARequest checks when a sync takes the listing the watermark keeps,
// which saves one of the day's requests, and when it asks EODHD's search again.
func TestAKeptListingSavesARequest(t *testing.T) {
	t.Parallel()
	const search, closes = "search " + fakewISIN, "eod FAKEW.WAR 2025-01-02..2025-01-03"
	for _, tt := range []struct {
		name, watermark, exchange string
		want                      []string
		found                     string
		missing                   string
	}{
		{name: "found last month", watermark: keptListing("FAKEW", "WAR", "2024-12-04"), want: []string{closes}, found: "2024-12-04"},
		{name: "on the exchange the config names", watermark: keptListing("FAKEW", "WAR", "2025-01-02"), exchange: "WAR", want: []string{closes}, found: "2025-01-02"},
		{name: "found more than thirty days ago", watermark: keptListing("FAKEW", "WAR", "2024-12-03"), want: []string{search, closes}, found: "2025-01-03"},
		{name: "quiet for eight days", watermark: quietListing("2024-12-26", "2024-12-26"), want: []string{search, "eod FAKEW.WAR 2024-12-26..2025-01-03"}, found: "2025-01-03"},
		{name: "quiet for seven days", watermark: quietListing("2024-12-27", "2024-12-26"), want: []string{"eod FAKEW.WAR 2024-12-27..2025-01-03"}, found: "2024-12-26"},
		{name: "quiet, and looked for again seven days ago", watermark: quietListing("2024-12-01", "2024-12-27"), want: []string{"eod FAKEW.WAR 2024-12-01..2025-01-03"}, found: "2024-12-27"},
		{name: "found after today", watermark: keptListing("FAKEW", "WAR", "2025-02-03"), want: []string{search, closes}, found: "2025-01-03"},
		{name: "without a day", watermark: keptListing("FAKEW", "WAR", ""), want: []string{search, closes}, found: "2025-01-03"},
		{name: "on an exchange that isn't supported", watermark: keptListing("FAKEW", "NOWHERE", "2025-01-02"), want: []string{search, closes}, found: "2025-01-03"},
		{
			name: "under a ticker EODHD doesn't know any more", watermark: keptListing("GONE", "WAR", "2025-01-02"),
			want: []string{"eod GONE.WAR 2025-01-02..2025-01-03", search, closes}, found: "2025-01-03",
		},
		{
			name: "the config names another exchange now", watermark: keptListing("FAKEW", "WAR", "2025-01-02"), exchange: "XETRA",
			want: []string{search}, missing: "not-listed 1",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, src, err := syncWith(t, &syncCase{
				instruments: []rawInstrument{{ISIN: fakewISIN, Exchange: tt.exchange}}, watermark: tt.watermark, today: "2025-01-03",
			})
			if err != nil {
				t.Fatalf("Sync: %v", err)
			}
			if diff := cmp.Diff(tt.want, src.asked); diff != "" {
				t.Errorf("requests (-want +got):\n%s", diff)
			}
			marks, err := parseWatermark(got.GetWatermark())
			if found := marks.Listings[fakewISIN].Found; err != nil || found != tt.found {
				t.Errorf("the watermark keeps a listing found on %q, %v; want %q", found, err, tt.found)
			}
			if missing := missingText(got.GetDelivery().GetMissingPrices()); missing != tt.missing {
				t.Errorf("missing prices %q, want %q", missing, tt.missing)
			}
		})
	}
}

// TestATickerEODHDNeverKnowsIsLookedForOnce checks that a listing the search finds and the
// closes don't is missing prices, and isn't kept or looked for again in the same sync.
func TestATickerEODHDNeverKnowsIsLookedForOnce(t *testing.T) {
	t.Parallel()
	src, today := newFakeEODHD(fakeKey), day(t, "2025-01-03")
	delete(src.closes, "FAKEW.WAR")
	c := &connector{
		secrets: secretsDir(t, fakeKey), now: func() time.Time { return endOf(today) }, source: func(string) marketData { return src },
	}
	resp, err := c.Sync(t.Context(), connect.NewRequest(&connectorv1.SyncRequest{
		BatchId: "b-1", Instruments: []*connectorv1.Instrument{{Isin: fakewISIN, Symbol: "FAKEW"}},
	}))
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if diff := cmp.Diff([]string{"search " + fakewISIN, "eod FAKEW.WAR start..2025-01-03"}, src.asked); diff != "" {
		t.Errorf("requests (-want +got):\n%s", diff)
	}
	if missing := missingText(resp.Msg.GetDelivery().GetMissingPrices()); resp.Msg.GetWatermark() != "" || missing != "not-listed 1" {
		t.Errorf("watermark %q, missing prices %q, want none and not-listed 1", resp.Msg.GetWatermark(), missing)
	}
}
