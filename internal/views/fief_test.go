package views_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views"
)

func TestAFiefsUsageInPercentOfItsLease(t *testing.T) {
	t.Parallel()
	eur := func(a string) kernel.Money { return money(t, a, "EUR") }
	u := views.FiefUsage{Reserved: eur("100"), Cost: eur("800"), ExitReserve: eur("1"), Shortfall: eur("0"), Total: eur("901"), Left: eur("0")}
	got, err := u.Shares(eur("900"))
	if err != nil {
		t.Fatal(err)
	}
	// Rounded to two places; a breach takes the total past 100.
	for _, c := range []struct{ name, got, want string }{
		{"reserved", got.Reserved.String(), "11.11"},
		{"cost", got.Cost.String(), "88.89"},
		{"exit reserve", got.ExitReserve.String(), "0.11"},
		{"shortfall", got.Shortfall.String(), "0"},
		{"total", got.Total.String(), "100.11"},
	} {
		if c.got != c.want {
			t.Errorf("%s: %s%%, want %s%%", c.name, c.got, c.want)
		}
	}
	var mismatch *kernel.CurrencyMismatchError
	if _, err := u.Shares(money(t, "900", "USD")); !errors.As(err, &mismatch) {
		t.Errorf("a lease in another currency: %v", err)
	}
	if _, err := u.Shares(eur("0")); !errors.Is(err, views.ErrNoLease) {
		t.Errorf("a share of a lease of nothing: %v", err)
	}
}

func TestWhichVersionOfItsThesisAFiefShows(t *testing.T) {
	t.Parallel()
	one, two := views.FiefThesisVersion{Version: 1, Statement: "one"}, views.FiefThesisVersion{Version: 2, Statement: "two"}
	for name, tt := range map[string]struct {
		versions []views.FiefThesisVersion
		approved int
		want     views.FiefThesis
	}{
		"the approved one, though a newer exists": {[]views.FiefThesisVersion{one, two}, 1, views.FiefThesis{ID: "t", Text: one, Approved: 1, Latest: 2}},
		"the latest when none is recorded":        {[]views.FiefThesisVersion{one, two}, 0, views.FiefThesis{ID: "t", Text: two, Latest: 2}},
		"no text rather than another version's":   {[]views.FiefThesisVersion{two}, 1, views.FiefThesis{ID: "t", Approved: 1, Latest: 2}},
		"no text when it can't be read":           {nil, 1, views.FiefThesis{ID: "t", Approved: 1}},
	} {
		if diff := cmp.Diff(tt.want, views.NewFiefThesis("t", tt.versions, tt.approved)); diff != "" {
			t.Errorf("%s (-want +got):\n%s", name, diff)
		}
	}
}

func TestWhichFiefsAKillReaches(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		kill views.FiefKill
		want bool
	}{
		{views.FiefKill{}, true},
		{views.FiefKill{Agent: "a"}, true},
		{views.FiefKill{Agent: "b"}, false},
		{views.FiefKill{Sleeve: "s"}, true},
		{views.FiefKill{Sleeve: "r"}, false},
	} {
		if got := tt.kill.Reaches("a", "s"); got != tt.want {
			t.Errorf("%+v reaches: %t", tt.kill, got)
		}
	}
}

func TestFiefPageSizes(t *testing.T) {
	t.Parallel()
	for size, want := range map[int]int{0: views.DefaultFiefPageSize, 1: 1, views.MaxFiefPageSize: views.MaxFiefPageSize} {
		if got, err := views.FiefPageSize(size); err != nil || got != want {
			t.Errorf("%d: %d, %v", size, got, err)
		}
	}
	for _, size := range []int{-1, views.MaxFiefPageSize + 1} {
		if _, err := views.FiefPageSize(size); !errors.Is(err, views.ErrInvalidPageSize) {
			t.Errorf("%d: %v", size, err)
		}
	}
}

func TestFiefCursors(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"", "fief-1", "intent/ż"} {
		if got, err := views.ParseFiefCursor(views.EncodeFiefCursor(id)); err != nil || got != id {
			t.Errorf("%q: %q, %v", id, got, err)
		}
	}
	for name, s := range map[string]string{
		"not base64": "!", "a NUL": views.EncodeFiefCursor("a\x00b"), "not UTF-8": views.EncodeFiefCursor("\xff"), "too long": views.EncodeFiefCursor(strings.Repeat("a", 513)),
	} {
		if _, err := views.ParseFiefCursor(s); !errors.Is(err, views.ErrInvalidCursor) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestFiefHistoryCursors(t *testing.T) {
	t.Parallel()
	c := views.FiefHistoryCursor{At: time.Date(2026, 3, 2, 9, 0, 0, 123000, time.UTC), Kind: "transition", Seq: 7}
	got, err := views.ParseFiefHistoryCursor(c.Encode())
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(&c, got); diff != "" {
		t.Errorf("history cursor (-want +got):\n%s", diff)
	}
	if got, err := views.ParseFiefHistoryCursor(""); got != nil || err != nil {
		t.Errorf("the first page: %v, %v", got, err)
	}
	for name, s := range map[string]string{"not base64": "!", "not JSON": views.EncodeFiefCursor("x"), "no entry": views.EncodeFiefCursor("{}")} {
		if _, err := views.ParseFiefHistoryCursor(s); !errors.Is(err, views.ErrInvalidCursor) {
			t.Errorf("history, %s: %v", name, err)
		}
	}
}
