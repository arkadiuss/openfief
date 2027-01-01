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
	// cellUnclear is a number that can't be told from a larger or smaller one,
	// such as "1.000", or what else starts with a digit and is none of the
	// others.
	cellUnclear
	// cellOddDate is a date written another way than "YYYY-MM-DD".
	cellOddDate
	// cellOther is a number that never counts bonds: a rate or a time.
	cellOther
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
	// shifted says that the row comes from a table that may give each number of
	// bonds before its series, so the number in the row may be the next one's.
	shifted bool
	// headers is how many column headers stand right before the row's first cell.
	headers int
}

// cellPatterns are the patterns of the cells. A space that groups a number's
// digits may be a no-break one, which never separates cells.
type cellPatterns struct {
	series, date, cents, number, grouped, rate, timeOfDay, oddDate, digits *regexp.Regexp
	// purchase, amount, prefixed, sum and rated find a cell with a space in it,
	// their group, in a longer text: a purchase that isn't paid, an amount with
	// its currency after or before it, one without a currency whose digits are
	// grouped, and a rate.
	purchase, amount, prefixed, sum, rated *regexp.Regexp
	// next is a value right after an amount, which may be the number of bonds,
	// or, before a currency, the next amount.
	next, nextAmount *regexp.Regexp
	// gap separates cells.
	gap *regexp.Regexp
}

// newCellPatterns returns the patterns, compiled.
func newCellPatterns() *cellPatterns {
	const (
		space    = `[ \x{A0}\x{202F}]`
		start    = `(?:^|[\s;,"])`
		end      = `(?:$|[\s;",])`
		currency = `(?i:PLN|zł|zl)`
		// apart is a number whose digits spaces group, points one whose digits
		// points or commas may group.
		apart  = `[1-9]\d{0,2}(?:` + space + `\d{3})+`
		points = `\d{1,3}(?:[.,']\d{3})+`
		value  = `-?(?:` + apart + `|` + points + `|\d+)(?:[.,]\d{1,2})?`
	)
	return &cellPatterns{
		series:     regexp.MustCompile(`^[A-Za-z]{3}\d{4}$`),
		date:       regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`),
		cents:      regexp.MustCompile(`^-?(?:\d{1,3}(?:` + space + `\d{3})+|\d{1,3}(?:\.\d{3})+|\d+),\d{2}$|^-?\d{1,3}(?:,\d{3})*\.\d{2}$|^-?\d+\.\d{2}$`),
		number:     regexp.MustCompile(`^-?\d{1,9}(?:\.\d)?$`),
		grouped:    regexp.MustCompile(`^` + apart + `$`),
		rate:       regexp.MustCompile(`^[-+]?\d+(?:[.,]\d+)?%$`),
		timeOfDay:  regexp.MustCompile(`^(?:[01]?\d|2[0-3]):[0-5]\d(?::[0-5]\d)?$`),
		oddDate:    regexp.MustCompile(`^(?:\d{4}[-./]\d{1,2}[-./]\d{1,2}|\d{1,2}[-./]\d{1,2}[-./]\d{4}|\d{1,2}[-./]\d{1,2}[-./]\d{2}$)`),
		digits:     regexp.MustCompile(`^[-+]?\d`),
		purchase:   regexp.MustCompile(start + `([A-Za-z]{3}\d{4}\s*/\s*\d+)`),
		amount:     regexp.MustCompile(start + `(` + value + space + `?` + currency + `)(?:$|[^\p{L}\d])`),
		prefixed:   regexp.MustCompile(start + `(` + currency + space + `?` + value + `)` + end),
		sum:        regexp.MustCompile(start + `(-?(?:(?:` + apart + `|\d{1,3}(?:\.\d{3})+),\d{2}|\d{1,3}(?:,\d{3})+\.\d{2}))` + end),
		rated:      regexp.MustCompile(start + `(` + value + space + `%)`),
		next:       regexp.MustCompile(`^` + space + `(` + value + `)` + end),
		nextAmount: regexp.MustCompile(`^` + space + value + space + `?` + currency),
		gap:        regexp.MustCompile(`\t+| {2,}`),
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
// that aren't part of a row yet, and headers counts the column headers since the
// last cell.
type rowSplitter struct {
	patterns *cellPatterns
	headers  int
	rows     []lotRow
	leftOut  []TextLine
	column   []lotRow
}

// take adds one line that isn't empty: a cell of a row that comes one cell a
// line, or a row of its own.
func (s *rowSplitter) take(number int, line string) {
	cells := s.patterns.lineCells(line)
	s.headers += s.patterns.headersOf(line)
	if len(cells) == 0 {
		return
	}
	r := lotRow{number: number, text: s.patterns.gap.ReplaceAllString(line, " "), cells: cells, headers: s.headers}
	s.headers = 0
	if len(cells) == 1 {
		s.column = append(s.column, r)
		return
	}
	s.endColumn()
	if r.has(cellSeries) || r.has(cellPurchase) || r.has(cellDate) && r.counts() {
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
	starts, shifted := columnStarts(column)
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
		r := joined(column[i:end])
		r.shifted = shifted
		s.rows = append(s.rows, r)
		i = end
	}
}

// columnStarts returns where the rows of column start, and whether the column
// may give each number of bonds before its series: a number stands alone right
// before the first row, or one line further up. A number or a date right before
// the first row is part of it, so the owner sees what doesn't fit, and so is the
// kind of an order there, unless it stands above the table's headers.
func columnStarts(column []lotRow) ([]int, bool) {
	out := seriesStarts(column)
	if len(out) == 0 {
		return out, false
	}
	const near = 2 // how many cells above the first row a number may belong to it
	first, shifted := out[0], false
	for i := first - 1; i >= max(first-near, 0); i-- {
		if aboveTable(column, i, first) {
			break
		}
		shifted = shifted || column[i].counts()
		if i == first-1 && column[i].hasValue() {
			out[0] = i
		}
	}
	if out[0] == first && titled(column, first) {
		out[0]--
	}
	return out, shifted || endsUncounted(column, out)
}

// titled reports whether the row that starts by its series at first has the kind of
// an order right above it, as its own.
func titled(column []lotRow, first int) bool {
	return first > 0 && column[first].names() && column[first-1].isOrderTitle() && !aboveTable(column, first-1, first)
}

// endsUncounted reports whether column has a number above its rows, which start at
// starts, and none in the last of them although the others count bonds. Then each
// row may have the number of the next one, whatever stands between.
func endsUncounted(column []lotRow, starts []int) bool {
	if !slices.ContainsFunc(column[:starts[0]], func(r lotRow) bool { return r.counts() }) {
		return false
	}
	rows, last := joined(column[starts[0]:]), joined(column[starts[len(starts)-1]:])
	return rows.counts() && !last.counts()
}

// aboveTable reports whether the headers of a table stand between the cell at of
// column and the row that starts at first, so the cell is no part of the row.
// Where every row is a card, a header labels each cell: then a cell with a header
// of its own belongs to a card, and so may one without where a number or a date
// after it has none either.
func aboveTable(column []lotRow, at, first int) bool {
	const tableHeaders = 3 // fewer may be the label of a cell and those of empty ones
	headers := 0
	for i := at + 1; i <= first; i++ {
		headers = max(headers, column[i].headers)
	}
	return headers >= tableHeaders || headers > 0 && column[at].headers == 0 && labelled(column[first:])
}

// labelled reports whether every number and date of the row column starts with
// has a header right before it.
func labelled(column []lotRow) bool {
	named := false
	for i := range column {
		c := &column[i]
		if c.names() {
			if named {
				break
			}
			named = true
		}
		if c.headers == 0 && c.hasValue() {
			return false
		}
	}
	return true
}

// seriesStarts returns where the rows of column start by their series, or by
// the kind of an order and its date before it.
func seriesStarts(column []lotRow) []int {
	var out []int
	for i := range column {
		if !column[i].names() {
			continue
		}
		const orderCells = 2 // an order's kind and date come before its series
		if i >= orderCells && column[i-1].has(cellDate) && column[i-orderCells].has(cellWord) && !aboveTable(column, i-1, i) {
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
	if r.has(cellSeries) && r.counts() && r.has(cellAmount) && row[len(row)-1].has(cellDate) {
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

// names reports whether r names a series.
func (r *lotRow) names() bool { return r.has(cellSeries) || r.has(cellPurchase) }

// counts reports whether r has a number that may count its bonds.
func (r *lotRow) counts() bool { return r.has(cellNumber) || r.has(cellUnclear) }

// hasValue reports whether r has a number that may count bonds, or a date.
func (r *lotRow) hasValue() bool { return r.counts() || r.has(cellDate) }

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

// isOrderTitle reports whether r is nothing but a kind of order that makes the row
// below it one. "Wykup" alone may head a page of the bond service, so it is none,
// and neither is "Zakup": a row of a list that takes the one above it may take the
// next order's value too, and so count the wrong number of bonds.
func (r *lotRow) isOrderTitle() bool {
	return slices.ContainsFunc([]string{"przedterminowy wykup", orderExchange, "sprzedaż"}, r.isWord)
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

// headersOf returns how many column headers line has.
func (p *cellPatterns) headersOf(line string) int {
	n := 0
	for _, part := range p.gap.Split(line, -1) {
		if isTableHeader(strings.TrimSpace(part)) {
			n++
		}
	}
	return n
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
		cut, ok := p.cutSpaced(rest)
		out = append(out, p.wordCells(cut.before)...)
		if !ok {
			break
		}
		out, rest = append(out, cut.found), cut.after
		if at := p.next.FindStringSubmatchIndex(rest); cut.found.kind == cellAmount && at != nil && !p.nextAmount.MatchString(rest) {
			// "4000 PLN 40": either number may be the amount.
			out = append(out, cell{cellUnclear, rest[at[2]:at[3]]})
			rest = rest[at[3]:]
		}
	}
	if isText(out) {
		return []cell{{cellWord, part}}
	}
	markMeasures(out)
	return out
}

// markMeasures makes the numbers of cells, those of one part of a line, unclear
// that stand beside a word that may say what they measure, such as "4000 EUR",
// "4 tys." or "wartość 4000", unless the word counts bonds.
func markMeasures(cells []cell) {
	for i := range cells {
		if cells[i].kind != cellNumber {
			continue
		}
		if i > 0 && cells[i-1].kind == cellWord && measuresAfter(cells[i-1].text) ||
			i+1 < len(cells) && cells[i+1].kind == cellWord && measuresBefore(cells[i+1].text) {
			cells[i].kind = cellUnclear
		}
	}
}

// measuresAfter reports whether text may say what the number after it measures.
func measuresAfter(text string) bool {
	words := measuring(text)
	return len(words) > 0 && !countsBonds(words[len(words)-1])
}

// measuresBefore reports whether text may say what the number before it measures.
// A text that only leads to a date, such as "on", doesn't.
func measuresBefore(text string) bool {
	words := measuring(text)
	switch strings.ToLower(strings.Join(words, " ")) {
	case "", "on", "dnia", "z dnia":
		return false
	}
	return !countsBonds(words[0])
}

// measuring returns the words of text without the lone dashes and bars people
// write between values.
func measuring(text string) []string {
	return slices.DeleteFunc(strings.Fields(text), func(w string) bool { return strings.Trim(w, "-–—|") == "" })
}

// countsBonds reports whether word beside a number leaves it a number of bonds:
// it names them or says how they were bought.
func countsBonds(word string) bool {
	word = strings.ToLower(strings.TrimFunc(word, unicode.IsPunct))
	return word == "szt" || word == "qty" || word == "liczba" || slices.ContainsFunc([]string{"sztuk", "obligacj", "bond", exchangeWord, "zamian"},
		func(start string) bool { return strings.HasPrefix(word, start) })
}

// spacedCut is a text cut around a cell found in it.
type spacedCut struct {
	before string
	found  cell
	after  string
}

// cutSpaced cuts text around the first cell in it that may have a space, or
// returns false, with all of text before the cell, without one.
func (p *cellPatterns) cutSpaced(text string) (spacedCut, bool) {
	kind, start, end := cellWord, len(text), len(text)
	for _, c := range []struct {
		kind    cellKind
		pattern *regexp.Regexp
	}{{cellPurchase, p.purchase}, {cellAmount, p.amount}, {cellAmount, p.prefixed}, {cellAmount, p.sum}, {cellOther, p.rated}} {
		const group = 4 // where the match starts and ends, and where its group does
		if at := c.pattern.FindStringSubmatchIndex(text); len(at) == group && at[2] < start {
			kind, start, end = c.kind, at[2], at[3]
		}
	}
	return spacedCut{before: text[:start], found: cell{kind, text[start:end]}, after: text[end:]}, start < end
}

// isText reports whether cells are words with numbers among them at most, such
// as "Page 1 of 3", and not a number alone. The status of an order may have a date
// too.
func isText(cells []cell) bool {
	words := false
	status := len(cells) > 0 && cells[0].kind == cellWord && strings.HasPrefix(strings.ToLower(cells[0].text), orderDone)
	for _, c := range cells {
		switch c.kind { //nolint:exhaustive // every other kind is no text
		case cellWord:
			words = true
		case cellNumber, cellUnclear, cellOddDate, cellOther:
		case cellDate:
			if !status {
				return false
			}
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
	switch {
	case p.cents.MatchString(field):
		return []cell{{cellAmount, field}}
	case p.rate.MatchString(field):
		return []cell{{cellOther, field}}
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
	case p.cents.MatchString(w):
		return cell{cellAmount, w}
	case p.timeOfDay.MatchString(strings.Trim(w, "()")):
		return cell{cellOther, w}
	case p.oddDate.MatchString(w):
		return cell{cellOddDate, w}
	case p.digits.MatchString(w):
		return cell{cellUnclear, w}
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
