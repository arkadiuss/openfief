package ingest

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// A list of bond lots comes as the owner typed it or as a browser copied it
// from the bond service's pages (D-315). There a table's cells arrive with a
// tab or several spaces between them, or each on a line of its own. This file
// turns such a text into rows of cells; lotlines.go says what a row means.

// cellKind is what a cell of a pasted row holds.
type cellKind int

const (
	// cellWord is any text that is none of the others.
	cellWord cellKind = iota
	// cellSeries is a series code, or what looks like one.
	cellSeries
	// cellPurchase is the name of a purchase that isn't paid, a series code and
	// a number: "DOR1128 / 1733".
	cellPurchase
	// cellDate is a date, "YYYY-MM-DD".
	cellDate
	// cellAmount is an amount of money, "2 000,00 PLN".
	cellAmount
	// cellNumber is a number without a currency.
	cellNumber
)

// cell is one cell of a pasted row.
type cell struct {
	kind cellKind
	text string
}

// lotRow is what the text says of one lot.
type lotRow struct {
	// number is the text's line it starts on, from 1.
	number int
	// text is the row as pasted, its cells on one line.
	text  string
	cells []cell
}

// cellPatterns are the patterns of the cells. A space that groups a number's
// digits may be a no-break one, which never separates cells.
type cellPatterns struct {
	series, purchase, date, amount, cents, number, grouped *regexp.Regexp
	// gap separates cells.
	gap *regexp.Regexp
}

// newCellPatterns returns the patterns, compiled.
func newCellPatterns() *cellPatterns {
	return &cellPatterns{
		series:   regexp.MustCompile(`^[A-Za-z]{3}\d{4}$`),
		purchase: regexp.MustCompile(`(?:^|[\s;,"])([A-Za-z]{3}\d{4}\s*/\s*\d+)`),
		date:     regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`),
		amount:   regexp.MustCompile(`(?:^|[\s;,"])(-?(?:[1-9]\d{0,2}(?:[ \x{A0}\x{202F}]\d{3})+|\d+)(?:[.,]\d{1,2})?[ \x{A0}\x{202F}]?(?:PLN|zł))`),
		cents:    regexp.MustCompile(`^-?(?:\d{1,3}(?:[ \x{A0}\x{202F}]\d{3})+|\d+),\d{2}$`),
		number:   regexp.MustCompile(`^-?\d+(?:\.\d+)?$`),
		grouped:  regexp.MustCompile(`^[1-9]\d{0,2}(?:[ \x{A0}\x{202F}]\d{3})+$`),
		gap:      regexp.MustCompile(`\t+| {2,}`),
	}
}

// isTableHeader reports whether text heads a column of the bond service's
// tables, or labels a cell where a small screen shows each row as a card.
func isTableHeader(text string) bool {
	switch strings.ToLower(text) {
	case "emisja", "liczba", "data wykupu", "odsetki naliczone do", "opłata (1 szt.)",
		"rodzaj dyspozycji", "data złożenia", "wartość", "status",
		"nazwa zakupu", "data", "kwota operacji", "liczba obligacji":
		return true
	}
	return false
}

// splitLotRows returns the rows of text that name a bond series or that look
// like a lot without one, and the lines that are neither: headings, totals and
// what else was copied with a table. Empty lines and column headers are in
// neither.
func splitLotRows(text string) ([]lotRow, []TextLine) {
	s := &rowSplitter{patterns: newCellPatterns()}
	number := 0
	for line := range strings.Lines(text) {
		number++
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		s.take(number, line)
	}
	s.endColumn()
	return s.rows, s.leftOut
}

// rowSplitter splits a text into rows. column holds the lines of one cell each
// that aren't part of a row yet.
type rowSplitter struct {
	patterns *cellPatterns
	rows     []lotRow
	leftOut  []TextLine
	column   []lotRow
}

// take adds one line that isn't empty: a cell of a row that comes one cell a
// line, or a row of its own.
func (s *rowSplitter) take(number int, line string) {
	cells := s.patterns.lineCells(line)
	if len(cells) == 0 {
		return
	}
	r := lotRow{number: number, text: s.patterns.gap.ReplaceAllString(line, " "), cells: cells}
	if len(cells) == 1 {
		s.column = append(s.column, r)
		return
	}
	s.endColumn()
	if r.has(cellSeries) || r.has(cellPurchase) || r.has(cellDate) && r.has(cellNumber) {
		s.rows = append(s.rows, r)
		return
	}
	s.leaveOut(&r)
}

// leaveOut keeps a line that names no lot.
func (s *rowSplitter) leaveOut(r *lotRow) {
	s.leftOut = append(s.leftOut, TextLine{Number: r.number, Text: r.text})
}

// endColumn turns the lines of one cell each into rows. A row starts at its
// series, or two cells before it at the kind of an order and its date, and ends
// before the next one, or at its last column (ended).
func (s *rowSplitter) endColumn() {
	column := s.column
	s.column = nil
	starts := columnStarts(column)
	for i := 0; i < len(column); {
		if !slices.Contains(starts, i) {
			s.leaveOut(&column[i])
			i++
			continue
		}
		end := i + 1
		for end < len(column) && !slices.Contains(starts, end) && !ended(column[i:end]) {
			end++
		}
		if end < len(column) && column[end].isWord(exchangeWord) {
			end++
		}
		s.rows = append(s.rows, joined(column[i:end]))
		i = end
	}
}

// columnStarts returns where the rows of column start.
func columnStarts(column []lotRow) []int {
	var out []int
	for i := range column {
		if !column[i].has(cellSeries) && !column[i].has(cellPurchase) {
			continue
		}
		const orderCells = 2 // an order's kind and date come before its series
		if i >= orderCells && column[i-1].has(cellDate) && column[i-orderCells].has(cellWord) {
			i -= orderCells
		}
		out = append(out, i)
	}
	return out
}

// ended reports whether the lines of a row reach its last column: the maturity
// date after the bonds' number and value, or the text, a link or a status, after
// the series and a date. What follows is no part of the row, such as what a page
// shows under a row the owner opened.
func ended(row []lotRow) bool {
	r := joined(row)
	if r.has(cellSeries) && r.has(cellNumber) && r.has(cellAmount) && row[len(row)-1].has(cellDate) {
		return true
	}
	return r.has(cellDate) && (r.has(cellSeries) || r.has(cellPurchase)) && len(row) > 1 && row[len(row)-1].has(cellWord)
}

// joined is the row whose cells lines are.
func joined(lines []lotRow) lotRow {
	out := lotRow{number: lines[0].number}
	texts := make([]string, len(lines))
	for i := range lines {
		texts[i] = lines[i].text
		out.cells = append(out.cells, lines[i].cells...)
	}
	out.text = strings.Join(texts, " ")
	return out
}

// has reports whether r has a cell of kind.
func (r *lotRow) has(kind cellKind) bool { return len(r.of(kind)) > 0 }

// of returns the texts of r's cells of kind.
func (r *lotRow) of(kind cellKind) []string {
	var out []string
	for _, c := range r.cells {
		if c.kind == kind {
			out = append(out, c.text)
		}
	}
	return out
}

// isWord reports whether r is the one word w.
func (r *lotRow) isWord(w string) bool {
	return len(r.cells) == 1 && r.cells[0].kind == cellWord && strings.EqualFold(r.cells[0].text, w)
}

// lineCells returns line's cells, without column headers.
func (p *cellPatterns) lineCells(line string) []cell {
	var out []cell
	for _, part := range p.gap.Split(line, -1) {
		if part = strings.TrimSpace(part); part != "" && !isTableHeader(part) {
			out = append(out, p.partCells(part)...)
		}
	}
	return out
}

// partCells returns the cells of a part of a line with no tab and no two spaces
// in a row: usually one, but a line typed by hand, or copied with single spaces,
// holds all of a row's.
func (p *cellPatterns) partCells(part string) []cell {
	switch {
	case p.grouped.MatchString(part):
		return []cell{{cellNumber, digitsOf(part)}}
	case p.cents.MatchString(part):
		return []cell{{cellAmount, part}}
	}
	var out []cell
	for rest := part; rest != ""; {
		kind, at := cellPurchase, p.purchase.FindStringSubmatchIndex(rest)
		if at == nil {
			kind, at = cellAmount, p.amount.FindStringSubmatchIndex(rest)
		}
		if at == nil {
			out = append(out, p.wordCells(rest)...)
			break
		}
		start, end := at[2], at[3] // the pattern's group
		out = append(append(out, p.wordCells(rest[:start])...), cell{kind, rest[start:end]})
		rest = rest[end:]
	}
	if isText(out) {
		return []cell{{cellWord, part}}
	}
	return out
}

// isText reports whether cells are words with numbers among them at most, such
// as "Page 1 of 3", and not a number alone.
func isText(cells []cell) bool {
	words := false
	for _, c := range cells {
		switch c.kind { //nolint:exhaustive // every other kind is no text
		case cellWord:
			words = true
		case cellNumber:
		default:
			return false
		}
	}
	return words
}

// wordCells returns the cells of a text without amounts, each its own word:
// spaces, commas, semicolons and quotation marks separate them. Words that are
// nothing else, side by side, are one cell.
func (p *cellPatterns) wordCells(text string) []cell {
	var out []cell
	for _, field := range strings.FieldsFunc(text, func(r rune) bool { return r == ';' || r == '"' || isGap(r) }) {
		for _, w := range p.fieldCells(field) {
			if last := len(out) - 1; w.kind == cellWord && last >= 0 && out[last].kind == cellWord {
				out[last].text += " " + w.text
				continue
			}
			out = append(out, w)
		}
	}
	return out
}

// isGap reports whether r is a space that separates words, which a no-break
// space doesn't.
func isGap(r rune) bool { return unicode.IsSpace(r) && r != '\u00a0' && r != '\u202f' }

// fieldCells returns the cells of a text without spaces.
func (p *cellPatterns) fieldCells(field string) []cell {
	if p.cents.MatchString(field) {
		return []cell{{cellAmount, field}}
	}
	var out []cell
	for w := range strings.SplitSeq(field, ",") {
		if w = strings.TrimSpace(w); w != "" {
			out = append(out, p.wordCell(w))
		}
	}
	return out
}

// wordCell returns the cell a word without separators is.
func (p *cellPatterns) wordCell(w string) cell {
	switch {
	case p.series.MatchString(w):
		return cell{cellSeries, strings.ToUpper(w)}
	case p.date.MatchString(w):
		return cell{cellDate, w}
	case p.number.MatchString(w), p.grouped.MatchString(w):
		return cell{cellNumber, digitsOf(w)}
	}
	return cell{cellWord, w}
}

// digitsOf is number without the spaces that group its digits.
func digitsOf(number string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, number)
}
