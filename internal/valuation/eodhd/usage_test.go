package eodhd_test

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/valuation/eodhd"
)

func TestUsage(t *testing.T) {
	t.Parallel()
	c := eodhd.New(recordingClient(t), eodhd.DefaultBaseURL, fakeKey)
	got, err := c.Usage(t.Context(), date(t, "2025-01-07"))
	if want := (eodhd.Usage{Requests: 15, DailyLimit: 20}); err != nil || got != want {
		t.Errorf("Usage = %+v, %v, want %+v", got, err, want)
	}
}

// TestNothingIsUsedBeforeTheDaysFirstRequest checks the answers that name no day yet,
// or an earlier one: nothing of the limit is used today.
func TestNothingIsUsedBeforeTheDaysFirstRequest(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"before the key's first request": `{"apiRequests":0,"apiRequestsDate":null,"dailyRateLimit":20}`,
		"before the day's first request": `{"apiRequests":17,"apiRequestsDate":"2025-01-06","dailyRateLimit":20}`,
		"a use above the limit then":     `{"apiRequests":25,"apiRequestsDate":"2024-12-31","dailyRateLimit":20}`,
	} {
		got, err := eodhd.New(stubClient(http.StatusOK, body), eodhd.DefaultBaseURL, fakeKey).Usage(t.Context(), date(t, "2025-01-07"))
		if want := (eodhd.Usage{DailyLimit: 20}); err != nil || got != want {
			t.Errorf("%s: Usage = %+v, %v, want %+v", name, got, err, want)
		}
	}
}

// TestAnOddUsageIsNone checks every answer that can't be used: it is ErrNoUsage, and the
// error holds neither the key nor anything of the account.
func TestAnOddUsageIsNone(t *testing.T) {
	t.Parallel()
	const account = `"name":"Made-Up Name","email":"made-up@example.invalid"`
	for _, tt := range []struct {
		name, body string
		status     int
	}{
		{name: "no numbers", body: `{` + account + `,"apiRequestsDate":"2025-01-07"}`},
		{name: "no limit", body: `{` + account + `,"apiRequests":3,"apiRequestsDate":"2025-01-07"}`},
		{name: "a limit of zero", body: `{` + account + `,"apiRequests":0,"apiRequestsDate":"2025-01-07","dailyRateLimit":0}`},
		{name: "a negative use", body: `{` + account + `,"apiRequests":-1,"apiRequestsDate":"2025-01-07","dailyRateLimit":20}`},
		{name: "a use above the limit", body: `{` + account + `,"apiRequests":21,"apiRequestsDate":"2025-01-07","dailyRateLimit":20}`},
		{name: "a fraction", body: `{` + account + `,"apiRequests":1.5,"apiRequestsDate":"2025-01-07","dailyRateLimit":20}`},
		{name: "a number too large", body: `{` + account + `,"apiRequests":1,"apiRequestsDate":"2025-01-07","dailyRateLimit":99999999999999999999}`},
		{name: "a text for a number", body: `{` + account + `,"apiRequests":"Made-Up Name","apiRequestsDate":"2025-01-07","dailyRateLimit":20}`},
		{name: "tomorrow's", body: `{` + account + `,"apiRequests":3,"apiRequestsDate":"2025-01-08","dailyRateLimit":20}`},
		{name: "a day written otherwise", body: `{` + account + `,"apiRequests":3,"apiRequestsDate":"06-01-2025","dailyRateLimit":20}`},
		{name: "a number for a day", body: `{` + account + `,"apiRequests":3,"apiRequestsDate":20250107,"dailyRateLimit":20}`},
		{name: "an empty day", body: `{` + account + `,"apiRequests":3,"apiRequestsDate":"","dailyRateLimit":20}`},
		{name: "no day yet and no limit", body: `{` + account + `,"apiRequests":0,"apiRequestsDate":null}`},
		{name: "an earlier day and a limit of zero", body: `{` + account + `,"apiRequests":0,"apiRequestsDate":"2025-01-06","dailyRateLimit":0}`},
		{name: "without a day", body: `{` + account + `,"apiRequests":3,"dailyRateLimit":20}`},
		{name: "a list", body: `[{` + account + `}]`},
		{name: "no JSON", body: `Made-Up Name`},
		{name: "a wrong key", body: `{` + account + `}`, status: http.StatusUnauthorized},
		{name: "not found", body: `{` + account + `}`, status: http.StatusNotFound},
		{name: "the quota used up", body: `{` + account + `}`, status: http.StatusPaymentRequired},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			status := tt.status
			if status == 0 {
				status = http.StatusOK
			}
			got, err := eodhd.New(stubClient(status, tt.body), eodhd.DefaultBaseURL, fakeKey).Usage(t.Context(), date(t, "2025-01-07"))
			checkNoUsage(t, got, err)
		})
	}
}

// checkNoUsage checks that got and err are no usage and give nothing away.
func checkNoUsage(t *testing.T, got eodhd.Usage, err error) {
	t.Helper()
	if !errors.Is(err, eodhd.ErrNoUsage) || got != (eodhd.Usage{}) {
		t.Errorf("Usage = %+v, %v, want none and ErrNoUsage", got, err)
	}
	for _, private := range []string{fakeKey, "Made-Up", "made-up", "api_token"} {
		if strings.Contains(fmt.Sprint(err), private) {
			t.Errorf("the error %q holds %q", err, private)
		}
	}
}

// redirecting answers every request with a redirect to another host, and counts them.
type redirecting struct{ asked int }

func (r *redirecting) RoundTrip(req *http.Request) (*http.Response, error) {
	r.asked++
	return &http.Response{
		StatusCode: http.StatusFound, Header: http.Header{"Location": {"https://elsewhere.invalid/user?" + req.URL.RawQuery}},
		Body: io.NopCloser(strings.NewReader("")), Request: req,
	}, nil
}

// TestUsageFollowsNoRedirect checks that the key, which is in the URL, is sent nowhere else.
func TestUsageFollowsNoRedirect(t *testing.T) {
	t.Parallel()
	rt := &redirecting{}
	got, err := eodhd.New(&http.Client{Transport: rt}, eodhd.DefaultBaseURL, fakeKey).Usage(t.Context(), date(t, "2025-01-07"))
	checkNoUsage(t, got, err)
	if rt.asked != 1 {
		t.Errorf("%d requests, want the redirect not followed", rt.asked)
	}
}
