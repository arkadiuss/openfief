package ui

import (
	"net/http"
	"slices"
	"testing"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// lacking is a missing input of the instrument symbol on 2023-09-01.
func lacking(symbol, reason, index, month string) *viewsv1.MissingInput {
	return &viewsv1.MissingInput{
		Instrument: &viewsv1.Instrument{Isin: pendingBond, Symbol: symbol}, Date: "2023-09-01", Reason: reason, Index: index, Month: month,
	}
}

// TestShortfall checks the sentence that says why an account is valued only
// through an earlier day, for each input a holding can lack.
func TestShortfall(t *testing.T) {
	t.Parallel()
	cpi := lacking("EDO0932", "index_reading", "cpi", "2023-07")
	loading := func(symbol, index, month string) *viewsv1.MissingInput {
		m := lacking(symbol, "index_reading", index, month)
		m.Loading = true
		return m
	}
	tests := []struct {
		name    string
		missing []*viewsv1.MissingInput
		want    string
	}{
		{name: "nothing missing"},
		{
			name: "inflation", missing: []*viewsv1.MissingInput{cpi},
			want: "EDO0932 has no inflation reading for July 2023 yet, so the account is valued through 31 August 2023.",
		},
		{
			name: "reference rate and price", missing: []*viewsv1.MissingInput{
				lacking("ROR0924", "index_reading", "reference_rate", "2023-09"), lacking("SYN", "price", "", ""),
			},
			want: "ROR0924 has no NBP reference rate for September 2023 yet, SYN has no price for 1 September 2023 yet, so the account is valued through 31 August 2023.",
		},
		{
			name: "an index reading stored without its month", missing: []*viewsv1.MissingInput{lacking("EDO0932", "index_reading", "", "")},
			want: "EDO0932 has no index reading for 1 September 2023 yet, so the account is valued through 31 August 2023.",
		},
		{
			name: "inflation still loading", missing: []*viewsv1.MissingInput{loading("EDO0932", "cpi", "2023-07"), loading("EDO1032", "cpi", "2023-07")},
			want: "Inflation data is still loading, so this account is valued through 31 August 2023 for now. It has no reading for July 2023 yet.",
		},
		{
			name: "both indices still loading", missing: []*viewsv1.MissingInput{loading("EDO0932", "cpi", "2023-07"), loading("ROR0924", "reference_rate", "2023-09")},
			want: "Inflation data and NBP reference rates are still loading, so this account is valued through 31 August 2023 for now. " +
				"EDO0932 has no inflation reading for July 2023 yet, ROR0924 has no NBP reference rate for September 2023 yet.",
		},
		{
			name: "the reference rate still loading, a price missing", missing: []*viewsv1.MissingInput{loading("ROR0924", "reference_rate", "2023-09"), lacking("SYN", "price", "", "")},
			want: "NBP reference rate data is still loading, so this account is valued through 31 August 2023 for now. " +
				"ROR0924 has no NBP reference rate for September 2023 yet, SYN has no price for 1 September 2023 yet.",
		},
		{
			name: "more than three", missing: []*viewsv1.MissingInput{cpi, lacking("SYN", "fx_rate", "", ""), cpi, cpi, cpi},
			want: "EDO0932 has no inflation reading for July 2023 yet, SYN has no exchange rate for 1 September 2023 yet, " +
				"EDO0932 has no inflation reading for July 2023 yet, and 2 more can't be valued either, so the account is valued through 31 August 2023.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := shortfall(&viewsv1.ValuationStatus{ValuedThrough: "2023-08-31", MissingInputs: tt.missing}); got != tt.want {
				t.Errorf("shortfall =\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

// TestAccountSaysWhyItIsBehind checks that the account's page shows that
// sentence, the one about loading data while its connector catches up, and
// none when nothing is missing.
func TestAccountSaysWhyItIsBehind(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	page := func() *http.Request {
		return withSession(request(http.MethodGet, "/accounts/"+accountID, ""), readSession)
	}
	wantNoBody(t, h.serve(t, page()), "so the account is valued through")
	h.read.locked(func() {
		h.read.missing = []*viewsv1.MissingInput{lacking("EDO0932", "index_reading", "cpi", "2023-07")}
	})
	wantBody(t, h.serve(t, page()),
		`role="status">EDO0932 has no inflation reading for July 2023 yet, so the account is valued through 31 March 2026.</p>`)
	h.read.locked(func() { h.read.missing[0].Loading = true })
	wantBody(t, h.serve(t, page()),
		`role="status">Inflation data is still loading, so this account is valued through 31 March 2026 for now. It has no reading for July 2023 yet.</p>`)
}

// TestLotsTabShowsToday checks that the lots tab of an account valued only
// through an earlier day lists every lot open today, a lot opened later
// with its delete button among them, and one day's lots only when the
// reader picked it.
func TestLotsTabShowsToday(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	rec := h.serve(t, withSession(request(http.MethodGet, "/accounts/"+accountID+"?tab=lots", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, `<h2 id="lots-title">Open lots today</h2>`, `aria-label="Delete the COI1130 lot bought on 2026-03-02"`)
	rec = h.serve(t, withSession(request(http.MethodGet, "/accounts/"+accountID+"?tab=lots&date=2026-02-01", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, `<h2 id="lots-title">Open lots on 2026-02-01</h2>`)
	// The harness's today is 2026-04-01 in UTC, a day after the valued one.
	dates := seen(h.read, func() []string { return h.read.lotDates })
	if want := []string{"2026-04-02", "2026-02-01"}; !slices.Equal(dates, want) {
		t.Errorf("lots asked for %v, want %v", dates, want)
	}
}
