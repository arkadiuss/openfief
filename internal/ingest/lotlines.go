package ingest

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// MaxBondLotLines is how many lots one list may hold (D-315): a purchase every
// month for over sixteen years, longer than the longest bond runs. The whole
// list is one call to the connector and one transaction, so it needs a bound.
const MaxBondLotLines = 200

// exchangeWord marks a lot bought by exchange (D-100).
const exchangeWord = "exchange"

// How the bond service names the orders that bring bonds, and the status of one
// that was carried out.
const (
	orderPurchase = "zakup"
	orderExchange = "zamiana"
	orderRedeem   = "wykup"
	orderSale     = "sprzeda"
	orderDone     = "zrealizowana"
)

// ErrBondLotLines reports a list of bond lots that can't be booked as it is:
// one of its lines is wrong, or it holds none or more than MaxBondLotLines.
var ErrBondLotLines error = &kernel.RefusalError{
	Text:   "invalid list of bond lots",
	Public: "At least one line needs a fix, so no lot was added. Correct it in the box and check again.",
}

// ErrBondLotEntered reports a lot whose series and purchase date the account
// already has a lot of, with another number of bonds or bought another way:
// booking it changes that one (D-98), which the owner has to confirm (D-315).
var ErrBondLotEntered error = &kernel.RefusalError{
	Text:   "a lot of this series and day is entered already",
	Public: "The account already has a lot of the same series bought on the same day, so nothing was changed. Confirm that it is replaced.",
}

// errLotLine reports a line that isn't a series, a number of bonds and a date.
var errLotLine error = &kernel.RefusalError{
	Text:   "unreadable bond lot line",
	Public: "This line can't be read. Write a series, a number of bonds and a purchase date, such as EDO0127 100 2017-01-09.",
}

// TextLine is a line of a pasted text with its number, from 1.
type TextLine struct {
	Number int
	Text   string
}

// BondLotList is a list of bond lots as read (D-315).
type BondLotList struct {
	Lines []BondLotLine
	// LeftOut are the lines that name no lot, such as a table's title or total.
	LeftOut []TextLine
}

// BondLotLine is one lot of a list, or what looks like one.
type BondLotLine struct {
	// Number is the place in the text of the line it starts on, from 1, empty
	// lines counted, so the owner finds it.
	Number int
	// Text is the line as the owner wrote it, without spaces around it, or the
	// lines of one table row on one.
	Text string
	// Lot is the lot it names, also when a rule keeps it out, and zero when the
	// line can't be read or is skipped.
	Lot BondLot
	// Matures is the maturity date the lot's purchase date was worked out from,
	// zero when the line gives the purchase date.
	Matures kernel.Date
	// Ordered says that the line is an order, whose value gives the number of
	// bonds and whose date is the day it was placed.
	Ordered bool
	// Skipped says why the line adds no lot although nothing is wrong with it,
	// such as an order that isn't paid; empty for every other line.
	Skipped kernel.PublicText
	// Problem says why the line can't be booked, and is empty for one that can.
	Problem kernel.PublicText
}

// Read reports whether the line could be read as a lot.
func (l *BondLotLine) Read() bool { return !l.Lot.Purchased.IsZero() }

// Books reports whether booking the list books the line's lot.
func (l *BondLotLine) Books() bool { return l.Problem == "" && l.Skipped == "" }

// ReadBondLotLines reads a list of lots (D-315), typed one a line or copied from
// one of the bond service's tables of what the owner holds, or of the orders
// they placed, with the text around it:
//
//   - A series, a number of bonds and a date make a lot. The date is the
//     purchase date when it lies in the month the series was sold, and the
//     maturity date when it lies in the month the series matures, from which the
//     purchase date is worked out (pl.PurchaseDates). Other dates, amounts of
//     money, such as what the bonds are worth today, and texts are ignored; the
//     word "exchange" says how the bonds were bought. A row of a table that
//     counts no bonds any more is skipped.
//   - An order to buy or exchange bonds that was carried out makes a lot of as
//     many bonds as its value pays for. Any other order is skipped, with the
//     reason.
//
// Every lot leaves its series' terms to the connector (D-97). A line that can't
// be read with certainty, breaks a rule of BondLot.Validate as of today, or
// names the series and day of a line above, which would replace that lot (D-98),
// says so in its Problem. The error, wrapping ErrBondLotLines, reports a text
// without a lot, with too many, or too long.
func ReadBondLotLines(text string, today kernel.Date) (BondLotList, error) {
	if err := checkLotText(text); err != nil {
		return BondLotList{}, err
	}
	rows, leftOut := splitLotRows(text)
	switch {
	case len(rows) == 0 && len(leftOut) == 0:
		return BondLotList{}, fmt.Errorf("%w: no lines", kernel.Refuse(ErrBondLotLines, "The list is empty, so no lot was added. Enter one lot a line."))
	case len(rows) == 0:
		return BondLotList{}, fmt.Errorf("%w: no lot", kernel.Refuse(ErrBondLotLines,
			"The text names no bond series, so no lot was added. Write one lot a line, such as EDO0127 100 2017-01-09, or copy the whole table."))
	case len(rows) > MaxBondLotLines:
		return BondLotList{}, fmt.Errorf("%w: more than %d lines", kernel.Refuse(ErrBondLotLines, kernel.PublicText(fmt.Sprintf(
			"The list has more than %d lots, so none was added. Enter it in parts.", MaxBondLotLines))), MaxBondLotLines)
	}
	first := map[BondLotKey]int{}
	out := BondLotList{Lines: make([]BondLotLine, len(rows)), LeftOut: leftOut}
	for i := range rows {
		l := &out.Lines[i]
		l.Number, l.Text = rows[i].number, rows[i].text
		err := l.read(&rows[i])
		if err == nil && l.Skipped == "" {
			err = l.check(first, today)
		}
		if err != nil {
			l.Problem = lineProblem(err)
		}
	}
	return out, nil
}

// The most bytes of a text with lots and of one of its lines: many times what the
// bond service's tables need, since reading a line takes the square of its length.
const (
	maxLotText = 128 << 10
	maxLotLine = 2 << 10
)

// checkLotText refuses a text that is too long to read.
func checkLotText(text string) error {
	if len(text) > maxLotText {
		return fmt.Errorf("%w: %d bytes", kernel.Refuse(ErrBondLotLines, "The text is too long, so no lot was added. Paste only the table, or enter it in parts."), len(text))
	}
	number := 0
	for line := range strings.Lines(text) {
		number++
		if len(line) > maxLotLine {
			return fmt.Errorf("%w: a line of %d bytes", kernel.Refuse(ErrBondLotLines, kernel.PublicText(fmt.Sprintf(
				"Line %d is too long to be one lot, so no lot was added. Write one lot a line, or copy the whole table.", number))), len(line))
		}
	}
	return nil
}

// check reports whether l's lot can be booked beside those of the lines above,
// whose numbers first holds, and adds it to them.
func (l *BondLotLine) check(first map[BondLotKey]int, today kernel.Date) error {
	if n, ok := first[l.Lot.Key()]; ok {
		return fmt.Errorf("%w: named twice", kernel.Refuse(ErrInvalidBondLot, kernel.PublicText(fmt.Sprintf(
			"Line %d has the same series and day. Bonds of one series bought on one day are one lot: write their total on one line.", n))))
	}
	first[l.Lot.Key()] = l.Number
	return l.Lot.Validate(today)
}

// read fills in l from the row r.
func (l *BondLotLine) read(r *lotRow) error {
	if r.has(cellPurchase) {
		l.Skipped = "Not paid yet, so you don't hold these bonds."
		return nil
	}
	codes := slices.Compact(r.of(cellSeries))
	switch {
	case len(codes) == 0:
		return badLine("This line names no bond series. Start it with one, such as EDO0127.")
	case len(codes) > 1:
		return badLine("This line names more than one series. Write one lot a line.")
	}
	if kind := r.orderKind(); kind != "" {
		return l.readOrder(r, codes[0], kind)
	}
	if status := r.unpaid(); status != "" {
		l.Skipped = notDone(status)
		return nil
	}
	if r.noneLeft() {
		l.Skipped = "No bonds of this series are left: they matured or were redeemed."
		return nil
	}
	return l.readLot(r, codes[0])
}

// badLine refuses a line with a text for the owner.
func badLine(text kernel.PublicText) error {
	return fmt.Errorf("reading a line: %w", kernel.Refuse(errLotLine, text))
}

// seriesAt is the place of r's series among its cells.
func (r *lotRow) seriesAt() int {
	return slices.IndexFunc(r.cells, func(c cell) bool { return c.kind == cellSeries })
}

// before and after are what r has before and after its series.
func (r *lotRow) before() *lotRow { return &lotRow{cells: r.cells[:r.seriesAt()]} }
func (r *lotRow) after() *lotRow  { return &lotRow{cells: r.cells[r.seriesAt():]} }

// orderKind is the kind of the order r is, or empty when r is none. A text
// before its series that names an order makes it one, whatever numbers the row
// has, and so does one after it that says the bonds were sold or redeemed. Any
// other text before the series does when the row counts no bonds, or when it has
// a status and only the date before the series, as an order does.
func (r *lotRow) orderKind() string {
	before, after := r.before().of(cellWord), r.after().of(cellWord)
	for _, text := range before {
		if namesOrder(text) {
			return text
		}
	}
	for _, text := range after {
		if lower := strings.ToLower(text); strings.Contains(lower, orderSale) || strings.Contains(lower, "wykupion") {
			return text
		}
	}
	if len(before) == 0 || r.counts() && (len(after) == 0 || !r.datedBefore()) {
		return ""
	}
	return before[0]
}

// namesOrder reports whether text names a kind of order OpenFief knows, or says
// that bonds were sold.
func namesOrder(text string) bool {
	for word := range strings.FieldsSeq(strings.ToLower(text)) {
		word = strings.TrimFunc(word, unicode.IsPunct)
		if word == orderPurchase || word == orderExchange || word == orderRedeem || strings.HasPrefix(word, orderSale) {
			return true
		}
	}
	return false
}

// datedBefore reports whether r has a date, and every one before its series.
func (r *lotRow) datedBefore() bool { return r.before().has(cellDate) && !r.after().has(cellDate) }

// unpaid is the status of r that says its bonds aren't paid, or were never
// bought, empty without one.
func (r *lotRow) unpaid() string {
	for _, text := range r.of(cellWord) {
		if lower := strings.ToLower(text); strings.Contains(lower, "oczekuj") || strings.Contains(lower, "anulow") || strings.Contains(lower, "odrzuc") {
			return text
		}
	}
	return ""
}

// notDone says that an order with status adds no lot.
func notDone(status string) kernel.PublicText {
	return kernel.PublicText("Its status is “" + status + "”. Only orders with the status “Zrealizowana” are added.")
}

// noneLeft reports whether r is a table's row that counts no bonds any more: it
// stays while their money isn't paid out, which is the amount it shows.
func (r *lotRow) noneLeft() bool {
	numbers := r.of(cellNumber)
	if len(numbers) != 1 || !r.has(cellAmount) || r.has(cellUnclear) || r.shifted {
		return false
	}
	n, err := kernel.ParseDecimal(numbers[0])
	return err == nil && n.IsZero()
}

// asLot tells the owner how to write a lot that a copied row doesn't give.
const asLot = "write the lot as a series, a number of bonds and a purchase date."

// noOrderValue refuses an order that doesn't say for certain how many bonds it
// brought: its value isn't a number of them, only a part was carried out, or
// the row has another number too, which may be theirs.
const noOrderValue = "The number of bonds can't be worked out from the order's value. Instead, " + asLot

// readOrder fills in l from an order of the series code.
func (l *BondLotLine) readOrder(r *lotRow, code, kind string) error {
	purchase, skipped, err := orderPurpose(kind, r.after().of(cellWord))
	if err != nil || skipped != "" {
		l.Skipped = skipped
		return err
	}
	dates := r.orderDates()
	if len(dates) != 1 {
		return badLine("The order's date is missing. Copy the whole row, or " + asLot)
	}
	lot, err := ParseBondLot(code, "1", dates[0])
	if err != nil {
		return err
	}
	sold, err := pl.SaleMonth(lot.Series())
	if err != nil {
		return fmt.Errorf("the month %s was sold: %w", lot.Series(), err)
	}
	if !sameMonth(lot.Purchased, sold) {
		return badLine("The order's date isn't in the month this series was sold, so it isn't the purchase date. Instead, " + asLot)
	}
	lot.Purchase, lot.PublishedRates, lot.ReviewedFee = purchase, true, true
	n, ok := bondsFor(r.of(cellAmount), &lot)
	if !ok || r.counts() || slices.ContainsFunc(r.of(cellOther), isShare) {
		return badLine(noOrderValue)
	}
	lot.Quantity = n
	l.Lot, l.Ordered = lot, true
	return nil
}

// orderDates are the dates of r that may be the order's: those before its series,
// since one after it may be the day of the status, or else every one.
func (r *lotRow) orderDates() []string {
	if dates := r.before().of(cellDate); len(dates) > 0 {
		return dates
	}
	return r.of(cellDate)
}

// orderPurpose returns how an order of kind bought its bonds, or why it adds no
// lot, by its kind and by its status, the first text after its series.
func orderPurpose(kind string, after []string) (BondPurchase, kernel.PublicText, error) {
	purchase := PurchaseCash
	switch lower := strings.ToLower(kind); {
	case strings.Contains(lower, orderRedeem):
		return 0, kernel.PublicText("An order of the kind “" + kind + "” adds no lot. If you no longer hold the bonds bought in another line, remove that line."), nil
	case lower == orderExchange:
		purchase = PurchaseExchange
	case lower != orderPurchase:
		return 0, "", badLine(kernel.PublicText("OpenFief doesn't know orders of the kind “" + kind + "”. Remove the line, or " + asLot))
	}
	if len(after) == 0 {
		return 0, "", badLine("The order's status is missing, so nothing says whether you hold these bonds. Copy the whole row, or " + asLot)
	}
	status := strings.ToLower(after[0])
	switch {
	case !strings.HasPrefix(status, orderDone):
		return 0, notDone(after[0]), nil
	case !doneWhole(status), slices.ContainsFunc(after, isPart):
		return 0, "", badLine(noOrderValue)
	}
	return purchase, "", nil
}

// doneWhole reports whether status, in lower case, says that an order was
// carried out and nothing that may take a part of that back: after it come only
// "w całości", days, times and the links a page shows beside it.
func doneWhole(status string) bool {
	var words []string
	for word := range strings.FieldsSeq(status) {
		if word = strings.TrimFunc(word, unicode.IsPunct); word != "" && !isMoment(word) {
			words = append(words, word)
		}
	}
	if len(words) == 0 || words[0] != orderDone {
		return false
	}
	words = words[1:]
	if len(words) > 1 && words[0] == "w" && words[1] == "całości" {
		words = words[2:]
	}
	links := []string{"szczegóły", "pobierz", "pokaż", "zobacz", "więcej", "potwierdzenie", "drukuj"}
	return !slices.ContainsFunc(words, func(w string) bool { return !slices.Contains(links, w) })
}

// isMoment reports whether word looks like a date or a time, however written.
func isMoment(word string) bool {
	for _, layout := range []string{"15:04", "15:04:05"} {
		if _, err := time.Parse(layout, word); err == nil {
			return true
		}
	}
	parts := strings.FieldsFunc(word, func(r rune) bool { return strings.ContainsRune("-./", r) })
	const dateParts = 3
	if len(parts) != dateParts {
		return false
	}
	return !slices.ContainsFunc(parts, func(p string) bool {
		n, err := strconv.Atoi(p)
		const year = 4
		return err != nil || n < 0 || len(p) > 2 && len(p) != year
	})
}

// isShare reports whether text is a percentage.
func isShare(text string) bool { return strings.HasSuffix(text, "%") }

// isPart reports whether text says that an order was carried out in part.
func isPart(text string) bool {
	lower := strings.ToLower(text)
	return strings.Contains(lower, "część") || strings.Contains(lower, "części") || strings.Contains(lower, "czesci")
}

// bondsFor returns how many bonds at lot's price the one amount of amounts pays
// for, or false when that isn't a whole number.
func bondsFor(amounts []string, lot *BondLot) (kernel.Quantity, bool) {
	price, ok := lot.Price()
	if len(amounts) != 1 || !ok {
		return kernel.Quantity{}, false
	}
	text, ok := plainAmount(amounts[0])
	if !ok {
		return kernel.Quantity{}, false
	}
	value, ok := inGrosze(text)
	if !ok {
		return kernel.Quantity{}, false
	}
	each, ok := inGrosze(price.Amount().String())
	if !ok || each == 0 || value <= 0 || value%each != 0 {
		return kernel.Quantity{}, false
	}
	return kernel.NewQuantity(kernel.NewDecimal(value/each, 0)), true
}

// plainAmount returns an amount as a decimal with a point, without its currency
// and what groups its digits, or false when a separator may do either, as the
// one of "4.000 PLN".
func plainAmount(amount string) (string, bool) {
	const thousand = 3
	text := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsSpace(r) || r == '\'' {
			return -1
		}
		return r
	}, amount)
	last := strings.LastIndexAny(text, ".,")
	if last < 0 {
		return text, true
	}
	whole, part := text[:last], text[last+1:]
	if len(part) == thousand || strings.Contains(whole, text[last:last+1]) {
		return "", false
	}
	return strings.NewReplacer(".", "", ",", "").Replace(whole) + "." + part, true
}

// inGrosze returns amount, a decimal with a point, in grosze, or false when it
// isn't a whole number of them.
func inGrosze(amount string) (int64, bool) {
	const perZloty = 100
	d, err := kernel.ParseDecimal(amount)
	if err != nil {
		return 0, false
	}
	n, err := strconv.ParseInt(d.Mul(kernel.NewDecimal(perZloty, 0)).String(), 10, 64)
	return n, err == nil
}

// readLot fills in l from a row that counts the bonds of the series code.
func (l *BondLotLine) readLot(r *lotRow, code string) error {
	numbers, dates := r.of(cellNumber), r.of(cellDate)
	switch {
	case !r.counts() && len(dates) == 0:
		return fmt.Errorf("%w: a series alone", errLotLine)
	case r.has(cellUnclear), len(numbers) == 0, len(numbers) == 1 && len(dates) > 0 && r.shifted, slices.ContainsFunc(r.of(cellWord), isPart):
		return badLine("The number of bonds can't be read. Write it between the series and the date, such as EDO0127 100 2017-01-09.")
	case len(numbers) > 1:
		return badLine(kernel.PublicText("More than one number here could be the number of bonds: " + strings.Join(numbers[:len(numbers)-1], ", ") + " and " + numbers[len(numbers)-1] + ". Keep only the right one, without spaces in it."))
	case len(dates) == 0, r.has(cellOddDate):
		return BadLotField("purchase date", "a date such as 2026-01-31", errLotLine)
	}
	purchase, err := r.purchase()
	if err != nil {
		return err
	}
	lot, matures, err := datedLot(code, numbers[0], dates)
	if err != nil {
		return err
	}
	lot.Purchase, lot.PublishedRates, lot.ReviewedFee = purchase, true, true
	l.Lot, l.Matures = lot, matures
	return nil
}

// purchase is how r says its bonds were bought: for cash unless it has the word
// "exchange".
func (r *lotRow) purchase() (BondPurchase, error) {
	purchase := PurchaseCash
	for _, words := range r.of(cellWord) {
		lower := strings.ToLower(words)
		if strings.Contains(lower, "zamian") {
			return 0, badLine("Write exchange instead of zamiana if you got these bonds by exchanging maturing ones, or remove the word.")
		}
		if strings.Contains(lower, exchangeWord) {
			purchase = PurchaseExchange
		}
	}
	return purchase, nil
}

// twoDates refuses a line whose dates name more than one purchase date.
const twoDates = "More than one date here could be the purchase date. Keep only the right one."

// datedLot returns the lot of quantity bonds of the series code that dates
// place, and the maturity date its purchase date was worked out from, if any. A
// date in the month the series matures is the maturity date; without one, the
// date in the month the series was sold is the purchase date. A single date in
// neither month is taken as the purchase date, for Validate to refuse.
func datedLot(code, quantity string, dates []string) (BondLot, kernel.Date, error) {
	lot, err := ParseBondLot(code, quantity, dates[0])
	if err != nil {
		return BondLot{}, kernel.Date{}, err
	}
	in, err := datesOf(lot.Series(), dates)
	matures, bought := in.matures, in.bought
	switch {
	case err != nil:
		return BondLot{}, kernel.Date{}, err
	case !matures.IsZero():
		if lot.Purchased, err = boughtBefore(lot.Series(), matures); err != nil {
			return BondLot{}, kernel.Date{}, err
		}
		// Interest accrues to no day before the purchase, so an earlier date
		// says that they were bought on another day.
		if slices.ContainsFunc(bought, func(d kernel.Date) bool { return d.Before(lot.Purchased) }) {
			return BondLot{}, kernel.Date{}, badLine(twoDates)
		}
		return lot, matures, nil
	case len(bought) > 1:
		return BondLot{}, kernel.Date{}, badLine(twoDates)
	case len(bought) == 1:
		lot.Purchased = bought[0]
	case len(dates) > 1:
		return BondLot{}, kernel.Date{}, badLine("None of these dates is in the month this series was sold or matures. Write the purchase date.")
	}
	return lot, kernel.Date{}, nil
}

// seriesDates are the dates of a row that say when its bonds were bought.
type seriesDates struct {
	// matures is the last one in the month the series matures, zero without one:
	// interest never accrues to a day after the maturity date.
	matures kernel.Date
	// bought are those in the month the series was sold, each once.
	bought []kernel.Date
}

// datesOf returns which of dates say when bonds of s were bought.
func datesOf(s pl.Series, dates []string) (seriesDates, error) {
	sold, err := pl.SaleMonth(s)
	if err != nil {
		return seriesDates{}, fmt.Errorf("the month %s was sold: %w", s, err)
	}
	var out seriesDates
	for _, text := range dates {
		d, err := kernel.ParseDate(text)
		if err != nil {
			return seriesDates{}, BadLotField("purchase date", "a date such as 2026-01-31", err)
		}
		switch {
		case d.Year() == s.MaturityYear && d.Month() == s.MaturityMonth:
			if d.After(out.matures) {
				out.matures = d
			}
		case sameMonth(d, sold) && !slices.Contains(out.bought, d):
			out.bought = append(out.bought, d)
		}
	}
	return out, nil
}

// boughtBefore returns the purchase date of bonds of s that mature on matures,
// or why it can't be told.
func boughtBefore(s pl.Series, matures kernel.Date) (kernel.Date, error) {
	days, err := pl.PurchaseDates(s, matures)
	if err != nil {
		return kernel.Date{}, fmt.Errorf("working out the purchase date: %w", err)
	}
	if len(days) == 1 {
		return days[0], nil
	}
	if len(days) == 0 {
		return kernel.Date{}, badLine(kernel.PublicText(fmt.Sprintf("No bond of this series matures on %s. Write the purchase date.", matures)))
	}
	texts := make([]string, len(days))
	for i, d := range days {
		texts[i] = d.String()
	}
	last := len(texts) - 1
	return kernel.Date{}, badLine(kernel.PublicText(fmt.Sprintf("Bonds that mature on %s were bought on %s or %s. Write the purchase date in place of the maturity date.",
		matures, strings.Join(texts[:last], ", "), texts[last])))
}

// sameMonth reports whether a and b are in one month of one year.
func sameMonth(a, b kernel.Date) bool { return a.Year() == b.Year() && a.Month() == b.Month() }

// lineProblem returns the public text of err for one line of a list: the form's
// sentence without what became of the lot, since the page says that once for
// the whole list.
func lineProblem(err error) kernel.PublicText {
	text := string(kernel.PublicTextOf(err))
	for _, outcome := range []string{", so the lot wasn't added", ", so nothing was changed"} {
		text = strings.Replace(text, outcome, "", 1)
	}
	return kernel.PublicText(text)
}

// ParseBondLot reads the three fields every entered lot has (D-9). One that
// doesn't parse is an error wrapping ErrInvalidBondLot that names the field;
// Validate checks the rules.
func ParseBondLot(series, quantity, purchased string) (BondLot, error) {
	s, err := pl.ParseSeries(series)
	if err != nil {
		return BondLot{}, fmt.Errorf("%w: series: %w", ErrInvalidBondLot, err)
	}
	q, err := kernel.ParseQuantity(quantity)
	if err != nil {
		return BondLot{}, BadLotField("quantity", "a number of bonds such as 40", err)
	}
	d, err := kernel.ParseDate(purchased)
	if err != nil {
		return BondLot{}, BadLotField("purchase date", "a date such as 2026-01-31", err)
	}
	return BondLot{Terms: pl.Terms{Series: s}, Quantity: q, Purchased: d}, nil
}

// BadLotField refuses a lot whose field doesn't parse, naming the field and
// what it takes.
func BadLotField(field, want string, err error) error {
	return fmt.Errorf("%w: %s: %w", kernel.Refuse(ErrInvalidBondLot,
		kernel.PublicText("The "+field+" can't be read, so nothing was changed. Enter "+want+".")), field, err)
}

// EnteredBondLot is what an account has under a lot's key.
type EnteredBondLot struct {
	Quantity kernel.Quantity
	Cost     kernel.Money
}

// SameAs reports whether entering l leaves e as it is: as many bonds, bought at
// the same price.
func (e *EnteredBondLot) SameAs(l *BondLot) bool {
	return e.Quantity.Cmp(l.Quantity) == 0 && e.Cost.Equal(l.Cost())
}

// Entered is an account's entered lots by their keys.
type Entered map[BondLotKey]EnteredBondLot

// Replaces names each entered lot that booking lots replaces with another, as it
// is now, so that a confirmation of one never covers another.
func (e Entered) Replaces(lots []BondLot) []string {
	var out []string
	for i := range lots {
		if had, ok := e[lots[i].Key()]; ok && !had.SameAs(&lots[i]) {
			out = append(out, fmt.Sprintf("lot %s %s %s %s", lots[i].Series(), lots[i].Purchased, had.Quantity.Decimal(), had.Cost))
		}
	}
	return out
}

// Keeps returns nil when booking lots leaves every entered lot as it is, or
// else an error wrapping ErrBondLotEntered whose public text names the first one
// that would be replaced and what by.
func (e Entered) Keeps(lots []BondLot) error {
	for i := range lots {
		l := &lots[i]
		had, ok := e[l.Key()]
		if !ok || had.SameAs(l) {
			continue
		}
		by := "of " + bonds(l.Quantity)
		if had.Quantity.Cmp(l.Quantity) == 0 {
			by = "at another price"
		}
		return fmt.Errorf("%w: %s on %s", kernel.Refuse(ErrBondLotEntered, kernel.PublicText(fmt.Sprintf(
			"The account already has a lot of %s bought on %s, of %s, so this one %s wasn't added. If you bought both, enter them as one lot with the bonds added up. Otherwise confirm that this one replaces it.",
			l.Series(), l.Purchased, bonds(had.Quantity), by))), l.Series(), l.Purchased)
	}
	return nil
}

// ReplacedTerms are the terms of a series the owner entered and the published
// ones that booking a lot of it puts in their place (D-97).
type ReplacedTerms struct {
	Series         pl.Series
	Yours, Instead pl.Terms
}

// OwnTerms returns those of stored, the terms the core has, that the owner
// entered for a series of lots whose terms are left to the connector.
func OwnTerms(stored []pl.Terms, lots []BondLot) []pl.Terms {
	var out []pl.Terms
	for i := range stored {
		t := &stored[i]
		if (t.Attribution == nil || t.FeeSource == pl.FeeEntered) &&
			slices.ContainsFunc(lots, func(l BondLot) bool { return l.Pending() && l.Series() == t.Series }) {
			out = append(out, *t)
		}
	}
	return out
}

// Replaced returns which of own, the terms the owner entered, delivered ones
// replace with another value, in order. A term the connector didn't have to look
// up, because the owner entered it with the lot, replaces nothing unasked.
func Replaced(own []pl.Terms, delivered []BondTerms) []ReplacedTerms {
	var out []ReplacedTerms
	for i := range own {
		at := slices.IndexFunc(delivered, func(d BondTerms) bool { return d.Terms.Series == own[i].Series })
		if at < 0 {
			continue
		}
		yours, instead := &own[i], &delivered[at].Terms
		rates := yours.Attribution == nil && instead.Attribution != nil &&
			(!yours.FirstPeriodRate.Equal(instead.FirstPeriodRate) || !yours.Margin.Equal(instead.Margin))
		fee := yours.FeeSource == pl.FeeEntered && instead.FeeSource != pl.FeeEntered && !yours.EarlyRedemptionFee.Equal(instead.EarlyRedemptionFee)
		if rates || fee {
			out = append(out, ReplacedTerms{Series: yours.Series, Yours: *yours, Instead: *instead})
		}
	}
	return out
}

// Name names the terms that are replaced and those put in their place, as
// Entered.Replaces names lots.
func (r *ReplacedTerms) Name() string {
	of := func(t *pl.Terms) string {
		return fmt.Sprintf("%s %s %s", t.FirstPeriodRate, t.Margin, t.EarlyRedemptionFee)
	}
	return fmt.Sprintf("terms %s %s by %s", r.Series, of(&r.Yours), of(&r.Instead))
}

// Text tells the owner which terms booking a lot of the series replaces, and
// with what.
func (r *ReplacedTerms) Text() kernel.PublicText {
	var changes []string
	add := func(term, yours, instead string) {
		if yours != instead {
			changes = append(changes, "the "+term+" "+yours+" becomes "+instead)
		}
	}
	add("first-year rate", percent(r.Yours.FirstPeriodRate), percent(r.Instead.FirstPeriodRate))
	add("margin", percent(r.Yours.Margin), percent(r.Instead.Margin))
	add("early-redemption fee", r.Yours.EarlyRedemptionFee.String(), r.Instead.EarlyRedemptionFee.String())
	text := strings.Join(changes, ", ")
	if last := strings.LastIndex(text, ", "); last >= 0 {
		text = text[:last] + " and " + text[last+len(", "):]
	}
	return kernel.PublicText(fmt.Sprintf(
		"You entered the terms of %s yourself. Adding a lot of it replaces them with the published ones: %s.", r.Series, text))
}

// percent writes a fraction as a percentage: 0.068 is "6.8%".
func percent(fraction kernel.Decimal) string {
	const hundred = 100
	return fraction.Mul(kernel.NewDecimal(hundred, 0)).String() + "%"
}

// ErrBondTermsEntered reports a lot whose booking replaces terms of its series
// the owner entered with the published ones (D-97), which the owner has to
// confirm.
var ErrBondTermsEntered error = &kernel.RefusalError{
	Text:   "the owner entered other terms of the series",
	Public: "You entered this series' terms yourself, and adding the lot replaces them with the published ones, so nothing was added. Confirm it, or enter your terms with the lot.",
}

// KeepsTerms returns nil for no replaced terms, or else an error wrapping
// ErrBondTermsEntered whose public text says which ones are.
func KeepsTerms(replaced []ReplacedTerms) error {
	if len(replaced) == 0 {
		return nil
	}
	texts := make([]string, len(replaced))
	for i := range replaced {
		texts[i] = string(replaced[i].Text())
	}
	return fmt.Errorf("%w: %d series", kernel.Refuse(ErrBondTermsEntered, kernel.PublicText(
		strings.Join(texts, " ")+" Nothing was added yet. Confirm it, or enter your terms with the lot.")), len(replaced))
}

// ReplacesError refuses lots that would replace what the owner entered before and
// didn't confirm. It wraps ErrBondLotEntered, ErrBondTermsEntered or both.
type ReplacesError struct {
	// Replaces names everything that would be replaced (Entered.Replaces,
	// ReplacedTerms.Name).
	Replaces []string
	Err      error
}

// Error implements error.
func (e *ReplacesError) Error() string { return "replacing what was entered: " + e.Err.Error() }

// Unwrap returns the refusal.
func (e *ReplacesError) Unwrap() error { return e.Err }

// KeepsAll returns nil when booking lots, which bring terms in place of the
// owner's, replaces nothing but what confirmed names, or else a *ReplacesError
// whose public text says what would be replaced.
func (e Entered) KeepsAll(lots []BondLot, terms []ReplacedTerms, confirmed []string) error {
	replaces := e.Replaces(lots)
	for i := range terms {
		replaces = append(replaces, terms[i].Name())
	}
	if !slices.ContainsFunc(replaces, func(r string) bool { return !slices.Contains(confirmed, r) }) {
		return nil
	}
	lot, own := e.Keeps(lots), KeepsTerms(terms)
	refused := errors.Join(lot, own)
	if lot != nil && own != nil {
		refused = kernel.Refuse(refused, kernel.PublicTextOf(lot)+" "+kernel.PublicTextOf(own))
	}
	return &ReplacesError{Replaces: replaces, Err: refused}
}

// bonds writes q bonds in words.
func bonds(q kernel.Quantity) string {
	if n := q.Decimal().String(); n != "1" {
		return n + " bonds"
	}
	return "1 bond"
}

// EnteredBondLots returns the lots among txs, an account's current
// transactions: the buys and opening lots of instruments whose symbol is a
// series code. A lot redeemed since is among them, because entering its key
// again replaces it too.
func EnteredBondLots(txs []ledger.Transaction) Entered {
	out := Entered{}
	for i := range txs {
		t := &txs[i]
		day := t.Date
		switch t.Kind { //nolint:exhaustive // no other kind opens an entered lot
		case ledger.KindBuy:
		case ledger.KindOpeningLot:
			day = t.LotOpened
		default:
			continue
		}
		for j := range t.Postings {
			p := &t.Postings[j]
			if p.Book.Kind != ledger.BookHolding {
				continue
			}
			if s, err := pl.ParseSeries(p.Book.Instrument.Symbol); err == nil {
				out[BondLotKey{Series: s, Purchased: day}] = EnteredBondLot{Quantity: p.Quantity, Cost: p.Amount}
			}
		}
	}
	return out
}
