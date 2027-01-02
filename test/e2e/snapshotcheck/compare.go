package snapshotcheck

import (
	"fmt"
	"strings"
)

// Rows is a table's rows: how many there are of each key, a row's hash, or for a table with days Dated(day, hash).
type Rows map[string]int

// Days says how a table's rows relate to days.
type Days int

const (
	// Undated is a table whose rows are compared whatever the day.
	Undated Days = iota
	// RowPerDay is a table with rows of each day: rows of days after the newest of before may be added.
	RowPerDay
	// DayReached is a table whose rows each name the last day reached: a row may name a later day than the newest of
	// before, and is then compared as naming that newest day.
	DayReached
)

// Dated is the key of a row of a table with days: its day, as YYYY-MM-DD, and its hash.
func Dated(day, hash string) string { return day + " " + hash }

// Newest is the latest day of the rows' keys, or "" when they hold none.
func Newest(rows ...Rows) string {
	newest := ""
	for _, r := range rows {
		for key := range r {
			day, _, dated := strings.Cut(key, " ")
			if dated && day > newest {
				newest = day
			}
		}
	}
	return newest
}

// upTo returns now as it is compared with rows stored up to newest: without the rows of later days of a table with
// rows per day, and with a later day reached read as newest.
func upTo(now Rows, days Days, newest string) Rows {
	if days == Undated || newest == "" {
		return now
	}
	out := Rows{}
	for key, n := range now {
		day, hash, _ := strings.Cut(key, " ")
		switch {
		case day <= newest:
			out[key] += n
		case days == DayReached:
			out[Dated(newest, hash)] += n
		}
	}
	return out
}

// surplus returns how many rows of a have no equal row in b: the rows a holds more of than b.
func surplus(a, b Rows) int {
	n := 0
	for key, count := range a {
		if d := count - b[key]; d > 0 {
			n += d
		}
	}
	return n
}

// Count is the number of rows.
func (r Rows) Count() int {
	n := 0
	for _, c := range r {
		n += c
	}
	return n
}

// Table is how one table is compared.
type Table struct {
	Name string
	Days Days
	// Grows says that rows may be added, whatever their day.
	Grows bool
}

// Compare returns what differs between was, taken before, and now: rows of was that are gone or changed and, unless
// the table grows, rows that were added or changed, but for those of days after newest. It prints counts only.
func (t Table) Compare(was, now Rows, newest string) []string {
	var diffs []string
	seen := upTo(now, t.Days, newest)
	if lost := surplus(was, seen); lost > 0 {
		diffs = append(diffs, fmt.Sprintf("%s: %d of %d rows are gone or changed", t.Name, lost, was.Count()))
	}
	if added := surplus(seen, was); added > 0 && !t.Grows {
		diffs = append(diffs, fmt.Sprintf("%s: %d rows were added or changed (%d before, %d after)", t.Name, added, was.Count(), now.Count()))
	}
	return diffs
}
