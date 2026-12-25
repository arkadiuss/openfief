package eodhd_test

import (
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation/eodhd"
)

// traded returns c with the units traded that day.
func traded(t *testing.T, c eodhd.Close, volume string) eodhd.Close {
	t.Helper()
	q, err := kernel.ParseQuantity(volume)
	if err != nil {
		t.Fatalf("ParseQuantity(%q): %v", volume, err)
	}
	c.Volume = &q
	return c
}

// TestClosesVolume checks which days have a volume (D-273): those EODHD gives one for,
// zero included, unless a later split was taken out of it and not out of the close.
func TestClosesVolume(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct{ bar, want string }{
		"traded":                     {`"close":100,"adjusted_close":100,"volume":15595900`, "15595900"},
		"more than a float holds":    {`"close":100,"adjusted_close":100,"volume":90071992547409931`, "90071992547409931"},
		"nothing traded":             {`"close":100,"adjusted_close":100,"volume":0`, "0"},
		"no volume":                  {`"close":100,"adjusted_close":100`, ""},
		"a null volume":              {`"close":100,"adjusted_close":100,"volume":null`, ""},
		"a negative volume":          {`"close":100,"adjusted_close":100,"volume":-1`, ""},
		"a volume in words":          {`"close":100,"adjusted_close":100,"volume":"n/a"`, ""},
		"an empty volume":            {`"close":100,"adjusted_close":100,"volume":""`, ""},
		"a volume that is a list":    {`"close":100,"adjusted_close":100,"volume":[10]`, ""},
		"a volume as text":           {`"close":100,"adjusted_close":100,"volume":"10"`, "10"},
		"an empty adjusted close":    {`"close":100,"adjusted_close":"","volume":10`, ""},
		"an adjusted close in words": {`"close":100,"adjusted_close":"n/a","volume":10`, ""},
		"no adjusted close":          {`"close":100,"volume":10`, ""},
		"before a dividend":          {`"close":100,"adjusted_close":97.5,"volume":10`, "10"},
		"just under a 5-for-4 split": {`"close":100,"adjusted_close":80.01,"volume":10`, "10"},
		"before a 5-for-4 split":     {`"close":100,"adjusted_close":80,"volume":10`, ""},
		"before a 2-for-1 split":     {`"close":100,"adjusted_close":49.5,"volume":10`, ""},
		"before a 1-for-10 split":    {`"close":10,"adjusted_close":100,"volume":10`, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := eodhd.New(stubClient(http.StatusOK, `[{"date":"2025-01-02",`+tt.bar+`}]`), eodhd.DefaultBaseURL, fakeKey)
			got, err := c.Closes(t.Context(), "SYNT.XETRA", date(t, "2025-01-02"), date(t, "2025-01-02"))
			if err != nil || len(got) != 1 {
				t.Fatalf("Closes = %v, %v; want one", got, err)
			}
			want := got[0]
			want.Volume = nil
			if tt.want != "" {
				want = traded(t, want, tt.want)
			}
			if diff := cmp.Diff(want, got[0]); diff != "" {
				t.Errorf("Closes (-want +got):\n%s", diff)
			}
		})
	}
}
