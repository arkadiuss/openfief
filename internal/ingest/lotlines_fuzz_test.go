package ingest_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// FuzzReadBondLotLines: whatever is pasted, the reader doesn't panic, refuses the whole text with
// ErrBondLotLines or returns no more lots than it takes, and every lot it would book passes
// BondLot.Validate. The seeds are made up.
func FuzzReadBondLotLines(f *testing.F) {
	for _, seed := range []string{
		"EDO0536 40 2026-05-04",
		"edo0536;40;2026-05-04\r\nEDO0636\t10\t2026-06-01\ncoi0530,  5, 2026-05-04\n",
		"EDO0536, 40, 2026-05-04, Exchange",
		"EDO0333\t13\t2033-03-17\t2026-10-28\t2,00 PLN\tPrzedterminowy wykup",
		"Zamiana\t2026-05-12\tEDO0536\t699,30 PLN\tZrealizowana",
		"OTS0127 1 100,00 PLN 2027-01-05",
		"EDO0536 1 000 2026-05-04",
		"",
	} {
		f.Add(seed)
	}
	today, err := kernel.ParseDate("2026-10-31")
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, text string) {
		list, err := ingest.ReadBondLotLines(text, today)
		if err != nil {
			if !errors.Is(err, ingest.ErrBondLotLines) {
				t.Fatalf("refused with another error: %v", err)
			}
			return
		}
		if n := len(list.Lines); n == 0 || n > ingest.MaxBondLotLines {
			t.Fatalf("read %d lines", n)
		}
		checkBooked(t, list.Lines, text, today)
	})
}

// checkBooked fails t unless each line is a line of text, and each one that would be booked names
// a lot that validates and that no line above books.
func checkBooked(t *testing.T, lines []ingest.BondLotLine, text string, today kernel.Date) {
	t.Helper()
	ends := strings.Count(text, "\n") + strings.Count(text, "\r")
	seen := map[ingest.BondLotKey]bool{}
	for i := range lines {
		l := &lines[i]
		if len(l.Text) > len(text) || l.Number < 1 || l.Number > ends+1 {
			t.Fatalf("line %d of the list isn't a line of the text", i)
		}
		if !l.Books() {
			continue
		}
		if err := l.Lot.Validate(today); err != nil {
			t.Fatalf("line %d books a lot that doesn't validate: %v", l.Number, err)
		}
		if seen[l.Lot.Key()] {
			t.Fatalf("line %d books a lot that a line above books", l.Number)
		}
		seen[l.Lot.Key()] = true
	}
}
