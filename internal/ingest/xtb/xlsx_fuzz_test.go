package xtb

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/ingest/xtb/xtbtest"
)

// fuzzLimits are the reader's limits shrunk, so that a small input can pass each.
func fuzzLimits() limits {
	return limits{sheets: 4, rows: 64, cells: 128, sharedStrings: 32, textBytes: 1 << 10, tokenBytes: 2 << 10, depth: 8}
}

// checkRead fails t unless the reader either refused data with one of its errors or kept no more
// than lim allows.
func checkRead(t *testing.T, data []byte, lim limits) {
	t.Helper()
	wb, err := readWorkbookWithin(data, lim)
	if err != nil {
		if !errors.Is(err, ErrNotWorkbook) && !errors.Is(err, ErrTooLarge) && !errors.Is(err, errCell) {
			t.Fatalf("refused with another error: %v", err)
		}
		return
	}
	checkKept(t, wb, lim)
}

// checkKept fails t unless wb holds no more than lim allows.
func checkKept(t *testing.T, wb *workbook, lim limits) {
	t.Helper()
	if len(wb.sheets) > lim.sheets {
		t.Fatalf("%d sheets", len(wb.sheets))
	}
	cells, text := 0, 0
	for _, s := range wb.sheets {
		if len(s.rows) > lim.rows || s.last > lim.rows {
			t.Fatalf("%d rows, the last %d", len(s.rows), s.last)
		}
		for _, r := range s.rows {
			cells += len(r)
			checkRow(t, r)
			for _, e := range r {
				text += len(e.cell.value)
			}
		}
	}
	if cells > lim.cells {
		t.Fatalf("%d cells", cells)
	}
	// A shared string is counted once and may be in every cell.
	if text > lim.textBytes*max(cells, 1) {
		t.Fatalf("%d bytes of text", text)
	}
}

// checkRow fails t unless r's cells are in columns the reader takes, in order and each once.
func checkRow(t *testing.T, r row) {
	t.Helper()
	last := -1
	for _, e := range r {
		if e.col <= last || e.col >= maxColumns {
			t.Fatalf("a cell in column %d after column %d", e.col, last)
		}
		last = e.col
	}
}

// FuzzReadWorkbook reads files: whatever the bytes, the reader doesn't panic and keeps no more
// than its limits. The seeds are the made-up workbooks of the tests.
func FuzzReadWorkbook(f *testing.F) {
	f.Add(xtbtest.Workbook(xtbtest.Sheet{Name: "S", Rows: [][]xtbtest.Cell{{xtbtest.Text("a"), xtbtest.Num("1.5")}}}))
	f.Add(xtbtest.Workbook(xtbtest.Sheet{Name: "S", Inline: true, Rows: [][]xtbtest.Cell{{xtbtest.Text("a"), {}, xtbtest.Num("2")}}}))
	f.Add([]byte("PK\x05\x06"))
	f.Fuzz(func(t *testing.T, data []byte) {
		checkRead(t, data, fuzzLimits())
	})
}

// FuzzReadWorkbookParts reads workbooks with a sheet's rows and the shared strings as given,
// since bytes changed inside a zip seldom reach its XML.
func FuzzReadWorkbookParts(f *testing.F) {
	f.Add(`<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1"><v>1.5</v></c></row>`, `<si><t>a</t></si>`)
	f.Add(`<row><c t="inlineStr"><is><t>x</t></is></c><c/><c r="XFD1"><v>2</v></c></row>`, ``)
	f.Add(`<row r="2"><c t="str"><v>y</v></c><c t="b"><v>1</v></c><c t="d"><v>2026-01-02</v></c><c t="e"><v>#N/A</v></c></row>`, ``)
	f.Add(`<row><c r="XFD1"><v>1</v></c><c><v>2</v></c></row>`, ``)
	f.Fuzz(func(t *testing.T, rows, shared string) {
		checkRead(t, workbookOf(t, `<sheet name="S" r:id="rId1"/>`, rows, shared), fuzzLimits())
	})
}
