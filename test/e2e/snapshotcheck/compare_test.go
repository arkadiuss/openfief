package snapshotcheck

import "testing"

func TestCompareAllowsOnlyLaterDays(t *testing.T) {
	t.Parallel()
	const day, next, earlier = "2026-12-31", "2027-01-01", "2026-12-30"
	valuations := Table{Name: "valuation.holding_valuations", Days: RowPerDay}
	status := Table{Name: "valuation.account_status", Days: DayReached}
	stored := Rows{Dated(earlier, "a"): 1, Dated(day, "b"): 1}
	reached := Rows{Dated(day, "x"): 1, Dated(day, "y"): 1}
	for _, c := range []struct {
		name     string
		table    Table
		was, now Rows
		differs  bool
	}{
		{"nothing changed", valuations, stored, stored, false},
		{"a later day added", valuations, stored, Rows{Dated(earlier, "a"): 1, Dated(day, "b"): 1, Dated(next, "c"): 3}, false},
		{"an older day added", valuations, stored, Rows{Dated(earlier, "a"): 1, Dated(day, "b"): 1, Dated(earlier, "c"): 1}, true},
		{"the newest day added to", valuations, stored, Rows{Dated(earlier, "a"): 1, Dated(day, "b"): 1, Dated(day, "c"): 1}, true},
		{"an older day changed", valuations, stored, Rows{Dated(earlier, "z"): 1, Dated(day, "b"): 1, Dated(next, "c"): 1}, true},
		{"an older day gone", valuations, stored, Rows{Dated(day, "b"): 1, Dated(next, "c"): 1}, true},
		{"a later day reached", status, reached, Rows{Dated(next, "x"): 1, Dated(next, "y"): 1}, false},
		{"an earlier day reached", status, reached, Rows{Dated(earlier, "x"): 1, Dated(day, "y"): 1}, true},
		{"another account", status, reached, Rows{Dated(next, "x"): 1, Dated(next, "y"): 1, Dated(next, "z"): 1}, true},
		{"an account gone", status, reached, Rows{Dated(next, "x"): 1}, true},
		{"an undated row added", Table{Name: "ledger.accounts"}, Rows{"a": 1}, Rows{"a": 1, "b": 1}, true},
		{"a growing table", Table{Name: "attention.items", Grows: true}, Rows{"a": 1}, Rows{"a": 1, "b": 1}, false},
		{"a growing table that lost a row", Table{Name: "attention.items", Grows: true}, Rows{"a": 1}, Rows{"b": 1}, true},
	} {
		if got := c.table.Compare(c.was, c.now, Newest(c.was)); (len(got) > 0) != c.differs {
			t.Errorf("%s: differences %v, want some: %t", c.name, got, c.differs)
		}
	}
}

func TestNewest(t *testing.T) {
	t.Parallel()
	got := Newest(Rows{Dated("2026-12-30", "a"): 1}, Rows{Dated("2027-01-01", "b"): 2, "undated": 1}, Rows{})
	if got != "2027-01-01" {
		t.Errorf("Newest = %q, want 2027-01-01", got)
	}
	if got := Newest(Rows{"undated": 1}); got != "" {
		t.Errorf("Newest of undated rows = %q, want none", got)
	}
}
