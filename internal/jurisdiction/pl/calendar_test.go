package pl_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
)

func TestMaturity(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		series    string
		purchased string
		want      string
		wantErr   error
	}{
		{name: "EDO bought 2026-05-12 matures 10 years later", series: "EDO0536", purchased: "2026-05-12", want: "2036-05-12"},
		{name: "OTS term is 3 months", series: "OTS0825", purchased: "2025-05-05", want: "2025-08-05"},
		{name: "leap-day TOS matures on Feb 28", series: "TOS0227", purchased: "2024-02-29", want: "2027-02-28"},
		{name: "ROR from Jan 31", series: "ROR0126", purchased: "2025-01-31", want: "2026-01-31"},
		{name: "bought outside the series' sale month", series: "EDO0536", purchased: "2026-06-01", wantErr: pl.ErrSeriesMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := pl.Maturity(series(t, tt.series), date(t, tt.purchased))
			if diff := cmp.Diff(tt.wantErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Fatalf("error (-want +got):\n%s", diff)
			}
			if err != nil {
				return
			}
			if diff := cmp.Diff(date(t, tt.want), got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

func TestPeriodStart(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		typ       pl.BondType
		purchased string
		n         int
		want      string
	}{
		{name: "period 1 starts on the purchase date", typ: pl.EDO, purchased: "2024-03-15", n: 1, want: "2024-03-15"},
		{name: "yearly period 2", typ: pl.EDO, purchased: "2024-03-15", n: 2, want: "2025-03-15"},
		{name: "monthly period from Jan 31 ends Feb 28", typ: pl.ROR, purchased: "2025-01-31", n: 2, want: "2025-02-28"},
		{name: "monthly period 3 goes back to the 31st", typ: pl.ROR, purchased: "2025-01-31", n: 3, want: "2025-03-31"},
		// ROR1027 issue letter, Załącznik nr 3, row "31.10.2026".
		{name: "ROR1027 letter: bought 31.10.2026, period 2 starts 30.11.2026", typ: pl.ROR, purchased: "2026-10-31", n: 2, want: "2026-11-30"},
		{name: "ROR1027 letter: bought 31.10.2026, period 5 starts 28.02.2027", typ: pl.ROR, purchased: "2026-10-31", n: 5, want: "2027-02-28"},
		{name: "ROR1027 letter: bought 31.10.2026, period 6 starts 31.03.2027", typ: pl.ROR, purchased: "2026-10-31", n: 6, want: "2027-03-31"},
		{name: "ROR1027 letter: bought 30.10.2026, period 6 starts 30.03.2027", typ: pl.ROR, purchased: "2026-10-30", n: 6, want: "2027-03-30"},
		{name: "leap-day purchase, next year Feb 28", typ: pl.TOS, purchased: "2024-02-29", n: 2, want: "2025-02-28"},
		{name: "leap-day purchase, 4 years later Feb 29", typ: pl.EDO, purchased: "2024-02-29", n: 5, want: "2028-02-29"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := pl.PeriodStart(tt.typ, date(t, tt.purchased), tt.n)
			if err != nil {
				t.Fatalf("PeriodStart: %v", err)
			}
			if diff := cmp.Diff(date(t, tt.want), got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

func TestCPIMonth(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		start     string
		wantYear  int
		wantMonth time.Month
	}{
		{name: "period from March uses January CPI", start: "2025-03-15", wantYear: 2025, wantMonth: time.January},
		{name: "period from January uses November CPI of the year before", start: "2025-01-10", wantYear: 2024, wantMonth: time.November},
		{name: "period from February uses December CPI", start: "2026-02-01", wantYear: 2025, wantMonth: time.December},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			y, m := pl.CPIMonth(date(t, tt.start))
			if y != tt.wantYear || m != tt.wantMonth {
				t.Errorf("CPIMonth(%s) = %d-%s, want %d-%s", tt.start, y, m, tt.wantYear, tt.wantMonth)
			}
		})
	}
}

// TestPurchaseDates checks the days bonds that mature on a date can have been
// bought, for every bond type: one, except at the end of a maturity month
// shorter than the sale month, and none for a date no purchase leads to.
func TestPurchaseDates(t *testing.T) {
	t.Parallel()
	tests := []struct{ series, matured, want string }{
		{"OTS0127", "2027-01-31", "2026-10-31"},
		{"OTS0227", "2027-02-28", "2026-11-28 2026-11-29 2026-11-30"},
		{"OTS1126", "2026-11-30", "2026-08-30 2026-08-31"},
		{"ROR0327", "2027-03-15", "2026-03-15"},
		{"DOR1128", "2028-11-30", "2026-11-30"},
		{"TOS0229", "2029-02-28", "2026-02-28"},
		{"COI0230", "2030-02-28", "2026-02-28"},
		{"COI0232", "2032-02-29", "2028-02-29"},
		{"EDO0230", "2030-02-28", "2020-02-28 2020-02-29"},
		{"EDO0230", "2030-02-27", "2020-02-27"},
		{"EDO0232", "2032-02-29", ""},
		{"ROS1231", "2031-12-31", "2025-12-31"},
		{"ROD0138", "2038-01-01", "2026-01-01"},
		{"EDO0536", "2036-06-04", ""},
	}
	for _, tt := range tests {
		days, err := pl.PurchaseDates(series(t, tt.series), date(t, tt.matured))
		if err != nil {
			t.Fatalf("%s: %v", tt.series, err)
		}
		texts := make([]string, len(days))
		for i, d := range days {
			texts[i] = d.String()
		}
		if got := strings.Join(texts, " "); got != tt.want {
			t.Errorf("%s maturing on %s was bought on %q, want %q", tt.series, tt.matured, got, tt.want)
		}
	}
	if _, err := pl.PurchaseDates(pl.Series{}, date(t, "2030-01-01")); !errors.Is(err, pl.ErrUnknownBondType) {
		t.Errorf("no series: %v, want ErrUnknownBondType", err)
	}
}
