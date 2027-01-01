package ingest_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// onDay parses a synthetic date.
func onDay(t *testing.T, s string) kernel.Date {
	t.Helper()
	d, err := kernel.ParseDate(s)
	if err != nil {
		t.Fatalf("ParseDate: %v", err)
	}
	return d
}

// readLine is what a test compares of a line.
type readLine struct {
	Number int
	Lot    string
	// Says is its problem or why it is skipped.
	Says string
}

// readLines returns what a test compares of lines, and checks that each lot
// leaves its terms to the connector.
func readLines(t *testing.T, lines []ingest.BondLotLine) []readLine {
	t.Helper()
	got := make([]readLine, len(lines))
	for i := range lines {
		l := &lines[i]
		got[i] = readLine{Number: l.Number, Says: string(l.Problem) + string(l.Skipped)}
		if !l.Read() {
			continue
		}
		got[i].Lot = strings.Join([]string{l.Lot.Series().String(), l.Lot.Quantity.Decimal().String(), l.Lot.Purchased.String(), l.Lot.Purchase.String()}, " ")
		if !l.Matures.IsZero() {
			got[i].Lot += " matures " + l.Matures.String()
		}
		if l.Ordered {
			got[i].Lot += " ordered"
		}
		if !l.Lot.PublishedRates || !l.Lot.ReviewedFee {
			t.Errorf("line %d is %+v, want its terms left to the connector", l.Number, l.Lot)
		}
	}
	return got
}

// checkLines checks what text reads as, as of 2026-10-29.
func checkLines(t *testing.T, text string, want []readLine) {
	t.Helper()
	list, err := ingest.ReadBondLotLines(text, onDay(t, "2026-10-29"))
	if err != nil {
		t.Fatalf("ReadBondLotLines: %v", err)
	}
	if diff := cmp.Diff(want, readLines(t, list.Lines)); diff != "" {
		t.Errorf("lines of %q (-want +got):\n%s", text, diff)
	}
}

// copies returns a table as a browser copies it: its cells with a tab or several
// spaces between them, each on its own line, or each under its column's header,
// as where every row is a card.
func copies(header []string, rows [][]string) map[string]string {
	all := append([][]string{header}, rows...)
	lines := func(rows [][]string, cells, ends string) string {
		out := make([]string, len(rows))
		for i, r := range rows {
			out[i] = strings.Join(r, cells)
		}
		return strings.Join(out, ends)
	}
	var cards []string
	for _, r := range rows {
		for i, c := range r {
			if i < len(header) {
				cards = append(cards, header[i])
			}
			cards = append(cards, c)
		}
	}
	return map[string]string{
		"tabs": lines(all, "\t", "\r\n"), "spaces": lines(all, "   ", "\n"), "single spaces": lines(rows, " ", "\n"),
		"a cell a line": lines(all, "\n", "\n"), "a cell a line with empty ones": lines(all, "\n\n", "\n\n"),
		"cards": strings.Join(cards, "\n"),
	}
}

// checkTable checks that a table reads the same however it was copied, with the
// title and the total around it left out.
func checkTable(t *testing.T, header []string, rows [][]string, want []readLine) {
	t.Helper()
	for name, text := range copies(header, rows) {
		list, err := ingest.ReadBondLotLines("Konto\n"+text+"\nRazem\npozycji: 3", onDay(t, "2026-10-29"))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		got := readLines(t, list.Lines)
		for i := range got {
			got[i].Number = i + 1 // the line depends on how the table was copied
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("%s (-want +got):\n%s", name, diff)
		}
		if n := len(list.LeftOut); n < 3 || list.LeftOut[0] != (ingest.TextLine{Number: 1, Text: "Konto"}) || list.LeftOut[n-1].Text != "pozycji: 3" {
			t.Errorf("%s: left out %v, want the title and the total", name, list.LeftOut)
		}
	}
}

// TestReadHeldBonds checks the bond service's table of the bonds the owner may
// redeem early: the purchase date is worked out from the maturity date, the day
// interest accrued to is ignored, also in the month the bonds were bought or
// mature, and one of the days that lead to one maturity date is never guessed.
func TestReadHeldBonds(t *testing.T) {
	t.Parallel()
	checkTable(t, []string{"Emisja", "Liczba", "Data wykupu", "Odsetki naliczone do", "Opłata (1 szt.)"}, [][]string{
		{"EDO0333", "13", "2033-03-17", "2026-10-28", "2,00 PLN", "Przedterminowy wykup"},
		{"COI1030", "3", "2030-10-05", "2026-10-28", "2,00 PLN", "Przedterminowy wykup"},
		{"TOS1026", "8", "2026-10-30", "2026-10-28", "1,00 PLN", "Przedterminowy wykup"},
		{"EDO0230", "4", "2030-02-28", "2026-10-28", "2,00 PLN", "Przedterminowy wykup"},
	}, []readLine{
		{1, "EDO0333 13 2023-03-17 cash matures 2033-03-17", ""},
		{2, "COI1030 3 2026-10-05 cash matures 2030-10-05", ""},
		{3, "TOS1026 8 2023-10-30 cash matures 2026-10-30", ""},
		{4, "", "Bonds that mature on 2030-02-28 were bought on 2020-02-28 or 2020-02-29. Write the purchase date in place of the maturity date."},
	})
	const row = "ROD0436  1 250  2036-04-09  2026-10-28  3,00 PLN  Przedterminowy wykup"
	checkLines(t, row+" exchange", []readLine{{1, "ROD0436 1250 2024-04-09 exchange matures 2036-04-09", ""}})
	checkLines(t, strings.ReplaceAll(row, "  ", "\n")+"\nexchange", []readLine{{1, "ROD0436 1250 2024-04-09 exchange matures 2036-04-09", ""}})
	checkLines(t, "ROD0436\n1 250\n2036-04-09\nROD0536\n2\n2036-05-09", []readLine{
		{1, "ROD0436 1250 2024-04-09 cash matures 2036-04-09", ""}, {4, "ROD0536 2 2024-05-09 cash matures 2036-05-09", ""},
	})
}

// TestReadBondsByIssue checks the bond service's table of every bond held: a
// series of which none is left is skipped, and the value, which includes
// interest, says neither the number of bonds nor what they cost.
func TestReadBondsByIssue(t *testing.T) {
	t.Parallel()
	const none = "No bonds of this series are left: they matured or were redeemed."
	header := []string{"Emisja", "Liczba", "Wartość", "Data wykupu"}
	checkTable(t, header, [][]string{
		{"DOR1026", "0", "401,20 PLN", "2026-10-28"},
		{"OTS0127", "12", "1 200,00 PLN", "2027-01-05"},
		{"COI0827", "31", "3 311,42 PLN", "2027-08-17"},
		{"ROR0927", "14", "1 402,24 PLN", "2027-09-09"},
	}, []readLine{
		{1, "", none},
		{2, "OTS0127 12 2026-10-05 cash matures 2027-01-05", ""},
		{3, "COI0827 31 2023-08-17 cash matures 2027-08-17", ""},
		{4, "ROR0927 14 2026-09-09 cash matures 2027-09-09", ""},
	})
	checkLines(t, "EDO0536 0 2026-05-04", []readLine{{1, "EDO0536 0 2026-05-04 cash", "The number of bonds must be a whole number above zero."}})
	// With single spaces the number runs into the value, so neither is guessed.
	checkLines(t, "OTS0127 1 100,00 PLN 2027-01-05", []readLine{{1, "", "The number of bonds can't be read. Write it between the series and the date, such as EDO0127 100 2017-01-09."}})
}

// TestReadOpenedBondRow checks that what a page shows under a row the owner
// opened never changes how that row or the next one reads.
func TestReadOpenedBondRow(t *testing.T) {
	t.Parallel()
	coi, ror := "COI0827 31 2023-08-17 cash matures 2027-08-17", "ROR0927 14 2026-09-09 cash matures 2027-09-09"
	tests := []struct{ name, opened string }{
		{"labels and values on their own lines", "Data zakupu\n2023-08-17\nLiczba\n31\nOdsetki\n211,42 PLN\nZamiana"},
		{"a purchase date last", "Oprocentowanie\n6,80%\nData zakupu\n2023-08-02"},
		{"words with values", "Oprocentowanie: 6,80%\nOdsetki: 211,42 PLN\nWykup dnia 2027-08-17"},
	}
	for _, tt := range tests {
		for _, cells := range []string{"\t", "\n"} {
			list, err := ingest.ReadBondLotLines(strings.Join([]string{"COI0827", "31", "3 311,42 PLN", "2027-08-17"}, cells)+"\n"+tt.opened+"\n"+
				strings.Join([]string{"ROR0927", "14", "1 402,24 PLN", "2027-09-09"}, cells), onDay(t, "2026-10-29"))
			if err != nil {
				t.Fatalf("%s: %v", tt.name, err)
			}
			var got []string
			for _, l := range readLines(t, list.Lines) {
				got = append(got, l.Lot+l.Says)
			}
			if diff := cmp.Diff([]string{coi, ror}, got); diff != "" {
				t.Errorf("%s, cells apart by %q (-want +got):\n%s", tt.name, cells, diff)
			}
		}
	}
	// Details on one line may look like a lot, which then needs a fix.
	checkLines(t, "COI0827\t31\t3 311,42 PLN\t2027-08-17\n2023-08-17\t31\t211,42 PLN", []readLine{
		{1, coi, ""}, {2, "", "This line names no bond series. Start it with one, such as EDO0127."},
	})
}

// TestReadBondOrders checks the bond service's table of orders: one to buy or
// exchange that was carried out is as many bonds as its value pays for, and
// every other one is skipped with the reason.
func TestReadBondOrders(t *testing.T) {
	t.Parallel()
	header := []string{"Rodzaj dyspozycji", "Data złożenia", "Emisja", "Wartość", "Status"}
	const write = "write the lot as a series, a number of bonds and a purchase date."
	checkTable(t, header, [][]string{
		{"Zakup", "2026-05-12", "COI0530", "12 300,00 PLN", "Zrealizowana"},
		{"Zamiana", "2026-05-12", "EDO0536", "699,30 PLN", "Zrealizowana"},
		{"Zakup", "2026-10-12", "DOR1028", "300,00 PLN", "Oczekuje na opłacenie"},
		{"Przedterminowy wykup", "2026-10-12", "COI0530", "104,20 PLN", "Zrealizowana"},
		{"Zakup", "2026-05-13", "COI0530", "250,00 PLN", "Zrealizowana"},
		{"Zakup", "2026-04-29", "COI0530", "200,00 PLN", "Zrealizowana"},
		{"Transfer", "2026-05-12", "COI0530", "200,00 PLN", "Zrealizowana"},
	}, []readLine{
		{1, "COI0530 123 2026-05-12 cash ordered", ""},
		{2, "EDO0536 7 2026-05-12 exchange ordered", ""},
		{3, "", "Its status is “Oczekuje na opłacenie”. Only orders with the status “Zrealizowana” are added."},
		{4, "", "An order of the kind “Przedterminowy wykup” adds no lot. If you no longer hold the bonds bought in another line, remove that line."},
		{5, "", "The number of bonds can't be worked out from the order's value. Instead, " + write},
		{6, "", "The order's date isn't in the month this series was sold, so it isn't the purchase date. Instead, " + write},
		{7, "", "OpenFief doesn't know orders of the kind “Transfer”. Remove the line, or " + write},
	})
	checkLines(t, "Zakup\t2026-05-12\tCOI0530\t300,00 PLN\nZakup\tCOI0530\t300,00 PLN\tZrealizowana", []readLine{
		{1, "", "The order's status is missing, so nothing says whether you hold these bonds. Copy the whole row, or " + write},
		{2, "", "The order's date is missing. Copy the whole row, or " + write},
	})
}

// TestReadUnpaidBonds checks that the bond service's table of purchases that
// aren't paid adds no lot.
func TestReadUnpaidBonds(t *testing.T) {
	t.Parallel()
	const unpaid = "Not paid yet, so you don't hold these bonds."
	checkTable(t, []string{"Nazwa zakupu", "Data", "Kwota operacji", "Liczba obligacji"}, [][]string{
		{"DOR1028 / 41", "2026-10-12", "600 000,00 PLN", "6 000", "Anulowanie zakupu"},
		{"OTS0127 / 42", "2026-10-13", "200,00 PLN", "2", "Anulowanie zakupu"},
	}, []readLine{{1, "", unpaid}, {2, "", unpaid}})
}

// TestReadBondLotLines checks what each line of a list reads as (D-315), as of
// 2026-10-29: the separators, empty lines counted and left out, and for a wrong
// line what is wrong.
func TestReadBondLotLines(t *testing.T) {
	t.Parallel()
	const (
		unread   = "This line can't be read. Write a series, a number of bonds and a purchase date, such as EDO0127 100 2017-01-09."
		noDate   = "The purchase date can't be read. Enter a date such as 2026-01-31."
		quantity = "The number of bonds must be a whole number above zero."
	)
	tests := []struct {
		name, text string
		want       []readLine
	}{
		{"spaces", "EDO0536 40 2026-05-04", []readLine{{1, "EDO0536 40 2026-05-04 cash", ""}}},
		{"the word for an exchange", "EDO0536, 40, 2026-05-04, Exchange", []readLine{{1, "EDO0536 40 2026-05-04 exchange", ""}}},
		{"semicolons, tabs, commas and lower case", "edo0536;40;2026-05-04\r\nEDO0636\t10\t2026-06-01\ncoi0530,  5, 2026-05-04\n", []readLine{
			{1, "EDO0536 40 2026-05-04 cash", ""},
			{2, "EDO0636 10 2026-06-01 cash", ""},
			{3, "COI0530 5 2026-05-04 cash", ""},
		}},
		{"empty lines are counted", "\n  \nEDO0536 40 2026-05-04\n\nEDO0536 x 2026-05-05", []readLine{
			{3, "EDO0536 40 2026-05-04 cash", ""},
			{5, "", "The number of bonds can't be read. Write it between the series and the date, such as EDO0127 100 2017-01-09."},
		}},
		{"a series alone", "EDO0536", []readLine{{1, "", unread}}},
		{"no date", "EDO0536 40", []readLine{{1, "", noDate}}},
		{"no series", "EDO536 40 2026-05-04", []readLine{{1, "", "This line names no bond series. Start it with one, such as EDO0127."}}},
		{"two series", "EDO0536 EDO0636 40 2026-05-04", []readLine{{1, "", "This line names more than one series. Write one lot a line."}}},
		{"the service's word for an exchange", "EDO0536 40 2026-05-04 zamiana", []readLine{{1, "", "Write exchange instead of zamiana if you got these bonds by exchanging maturing ones, or remove the word."}}},
		{"a number with a space", "EDO0536 1 000 2026-05-04", []readLine{{1, "", "More than one number here could be the number of bonds: 1 and 000. Keep only the right one, without spaces in it."}}},
		{"a number with a no-break space", "EDO0536 1\u00a0000 2026-05-04", []readLine{{1, "EDO0536 1000 2026-05-04 cash", ""}}},
		{"the maturity date", "EDO0536 40 2036-05-04", []readLine{{1, "EDO0536 40 2026-05-04 cash matures 2036-05-04", ""}}},
		{"the purchase date and today's", "EDO0536 40 2026-05-04 2026-10-28", []readLine{{1, "EDO0536 40 2026-05-04 cash", ""}}},
		{"two dates of the sale month", "EDO0536 40 2026-05-04 2026-05-05", []readLine{{1, "", "More than one date here could be the purchase date. Keep only the right one."}}},
		{"two dates of other months", "EDO0536 40 2026-06-04 2026-07-05", []readLine{{1, "", "None of these dates is in the month this series was sold or matures. Write the purchase date."}}},
		{"a day that isn't one", "EDO0536 40 2026-05-32", []readLine{{1, "", noDate}}},
		{"unknown series", "ABC0536 40 2026-05-04", []readLine{{1, "", "This isn't a treasury bond series OpenFief knows. A series is a bond type and its month and year of maturity, such as EDO0136."}}},
		{"date in another order", "EDO0536 40 04.05.2026", []readLine{{1, "", noDate}}},
		{"no bonds", "EDO0536 0 2026-05-04", []readLine{{1, "EDO0536 0 2026-05-04 cash", quantity}}},
		{"part of a bond", "EDO0536 1.5 2026-05-04", []readLine{{1, "EDO0536 1.5 2026-05-04 cash", quantity}}},
		{"another month's series", "EDO0636 40 2026-05-04", []readLine{{
			1, "EDO0636 40 2026-05-04 cash",
			"A bond of this series can't have been bought on this date. Check both: the series names the month and year it matures.",
		}}},
		{"in the future", "EDO1136 40 2026-11-02", []readLine{{1, "EDO1136 40 2026-11-02 cash", "The purchase date is in the future. Enter the day you bought the bonds."}}},
		{"named twice, bought each way", "EDO0536 40 2026-05-04\nEDO0536 2 2026-05-05\nEDO0536 10 2026-05-04 exchange", []readLine{
			{1, "EDO0536 40 2026-05-04 cash", ""},
			{2, "EDO0536 2 2026-05-05 cash", ""},
			{
				3, "EDO0536 10 2026-05-04 exchange",
				"Line 1 has the same series and day. Bonds of one series bought on one day are one lot: write their total on one line.",
			},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			checkLines(t, tt.text, tt.want)
		})
	}
}

// TestReadBondLotLinesBounds checks that a list without a lot and one with more
// than MaxBondLotLines are refused, and one with exactly that many is read.
func TestReadBondLotLinesBounds(t *testing.T) {
	t.Parallel()
	const line = "EDO0536 40 2026-05-04\n"
	today := onDay(t, "2026-10-29")
	for name, text := range map[string]string{
		"empty": "", "blank": " \n\t\n", "no series": "Moje obligacje\n2026-10-28", "too long": strings.Repeat(line, ingest.MaxBondLotLines+1),
		"too many bytes": strings.Repeat("Konto\n", 30_000), "a line too long": line + strings.Repeat("1 000,00 PLN ", 200),
	} {
		if got, err := ingest.ReadBondLotLines(text, today); !errors.Is(err, ingest.ErrBondLotLines) || got.Lines != nil {
			t.Errorf("%s: %d lines, %v; want ErrBondLotLines", name, len(got.Lines), err)
		}
	}
	if got, err := ingest.ReadBondLotLines(strings.Repeat(line, ingest.MaxBondLotLines), today); err != nil || len(got.Lines) != ingest.MaxBondLotLines {
		t.Errorf("a full list: %d lines, %v", len(got.Lines), err)
	}
}

// TestEnteredBondLotsKeep checks which lots an account has, from a buy and an
// opening lot, and that only a lot of the same series and day with other bonds
// or another price would replace one, which names both.
func TestEnteredBondLotsKeep(t *testing.T) {
	t.Parallel()
	isin, err0 := ledger.ParseISIN("PLEDO0536000")
	in := ledger.Instrument{ISIN: isin, Symbol: "EDO0536"}
	forty := kernel.NewQuantity(kernel.NewDecimal(40, 0))
	cost := pl.Nominal().Mul(forty.Decimal())
	header := func(id, date string) ledger.TransactionHeader {
		return ledger.TransactionHeader{Key: ledger.TransactionKey{Source: "bonds", ExternalID: id}, Account: "acc-bonds", Date: onDay(t, date)}
	}
	deposit, err1 := ledger.NewDeposit(header("deposit", "2026-05-04"), cost)
	buy, err2 := ledger.NewBuy(header("buy", "2026-05-04"), in, forty, cost, kernel.Money{})
	opening, err3 := ledger.NewOpeningLot(header("opening", "2026-06-01"), in, forty, cost, onDay(t, "2026-05-05"))
	if err := errors.Join(err0, err1, err2, err3); err != nil {
		t.Fatalf("building the transactions: %v", err)
	}
	entered := ingest.EnteredBondLots([]ledger.Transaction{deposit, buy, opening})
	if len(entered) != 2 {
		t.Fatalf("entered lots = %v, want the bought and the opening one", entered)
	}
	const tail = " wasn't added. If you bought both, enter them as one lot with the bonds added up. Otherwise confirm that this one replaces it."
	tests := []struct {
		name, line, want string
	}{
		{"the same", "EDO0536 40 2026-05-04", ""},
		{"another day", "EDO0536 1 2026-05-06", ""},
		{"other bonds", "EDO0536 1 2026-05-04", "The account already has a lot of EDO0536 bought on 2026-05-04, of 40 bonds, so this one of 1 bond" + tail},
		{"other bonds than the opening lot", "EDO0536 60 2026-05-05", "The account already has a lot of EDO0536 bought on 2026-05-05, of 40 bonds, so this one of 60 bonds" + tail},
		{"another price", "EDO0536 40 2026-05-04 exchange", "The account already has a lot of EDO0536 bought on 2026-05-04, of 40 bonds, so this one at another price" + tail},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			list, err := ingest.ReadBondLotLines(tt.line, onDay(t, "2026-10-29"))
			if err != nil || !list.Lines[0].Books() {
				t.Fatalf("ReadBondLotLines = %v, %v", list, err)
			}
			err = entered.Keeps([]ingest.BondLot{list.Lines[0].Lot})
			if errors.Is(err, ingest.ErrBondLotEntered) != (tt.want != "") {
				t.Fatalf("Keeps = %v, want %q", err, tt.want)
			}
			if err != nil && string(kernel.PublicTextOf(err)) != tt.want {
				t.Errorf("the refusal reads %q, want %q", kernel.PublicTextOf(err), tt.want)
			}
		})
	}
}

// TestReplacedTerms checks which terms the owner entered a delivery of published
// ones replaces, and the sentence that says so: only those of a series on the
// list whose terms are left to the connector, and only when a value differs.
func TestReplacedTerms(t *testing.T) {
	t.Parallel()
	list, err := ingest.ReadBondLotLines("EDO0536 1 2026-05-04", onDay(t, "2026-10-29"))
	if err != nil {
		t.Fatalf("ReadBondLotLines: %v", err)
	}
	lot := list.Lines[0].Lot
	// terms are EDO0536's with a rate in tenths of a percent and a fee in PLN.
	terms := func(rate, margin, fee int64, a *pl.Attribution, from pl.FeeSource) pl.Terms {
		return pl.Terms{
			Series: lot.Series(), FirstPeriodRate: kernel.NewDecimal(rate, -3), Margin: kernel.NewDecimal(margin, -3),
			EarlyRedemptionFee: kernel.NewMoney(kernel.NewDecimal(fee, 0), pl.Nominal().Currency()), Attribution: a, FeeSource: from,
		}
	}
	read := &pl.Attribution{}
	published := terms(56, 20, 3, read, pl.FeeFromTable)
	const start = "You entered the terms of EDO0536 yourself. Adding a lot of it replaces them with the published ones: "
	tests := []struct {
		name            string
		stored, brought pl.Terms
		want            string
	}{
		{"every term", terms(60, 15, 2, nil, pl.FeeEntered), published, start + "the first-year rate 6% becomes 5.6%, the margin 1.5% becomes 2% and the early-redemption fee 2 PLN becomes 3 PLN."},
		{"the fee alone", terms(56, 20, 2, read, pl.FeeEntered), published, start + "the early-redemption fee 2 PLN becomes 3 PLN."},
		{"as published", terms(56, 20, 3, nil, pl.FeeEntered), published, ""},
		{"published before", terms(50, 20, 2, read, pl.FeeFromTable), published, ""},
		{"entered again", terms(60, 15, 2, nil, pl.FeeEntered), terms(70, 15, 2, nil, pl.FeeEntered), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			own := ingest.OwnTerms([]pl.Terms{tt.stored}, []ingest.BondLot{lot})
			replaced := ingest.Replaced(own, []ingest.BondTerms{{Terms: tt.brought}})
			got := ""
			if len(replaced) == 1 {
				got = string(replaced[0].Text())
			}
			if got != tt.want || len(replaced) > 1 {
				t.Errorf("replaced terms read %q, want %q", got, tt.want)
			}
			if err := ingest.KeepsTerms(replaced); errors.Is(err, ingest.ErrBondTermsEntered) != (tt.want != "") {
				t.Errorf("KeepsTerms = %v", err)
			}
		})
	}
	entered := lot
	entered.PublishedRates, entered.ReviewedFee = false, false
	if own := ingest.OwnTerms([]pl.Terms{terms(60, 15, 2, nil, pl.FeeEntered)}, []ingest.BondLot{entered}); own != nil {
		t.Errorf("a lot with its own terms replaces %v", own)
	}
}
