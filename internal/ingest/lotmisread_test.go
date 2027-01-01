package ingest_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/ingest"
)

// What the lines of these tests say.
const (
	saysNumber = "The number of bonds can't be read. Write it between the series and the date, such as EDO0127 100 2017-01-09."
	saysValue  = "The number of bonds can't be worked out from the order's value. Instead, write the lot as a series, a number of bonds and a purchase date."
	saysStatus = "The order's status is missing, so nothing says whether you hold these bonds. Copy the whole row, or write the lot as a series, a number of bonds and a purchase date."
	saysUnpaid = "Its status is “Oczekuje na opłacenie”. Only orders with the status “Zrealizowana” are added."
	saysNoDate = "The purchase date can't be read. Enter a date such as 2026-01-31."
)

// TestReadGroupedNumbers checks that a number whose dot or comma may group its
// thousands is never read as a smaller number of bonds, that an amount is one
// amount however it is written, and that rates and times count no bonds.
func TestReadGroupedNumbers(t *testing.T) {
	t.Parallel()
	const forty, thousand = "EDO0536 40 2026-05-04 cash", "EDO0536 1000 2026-05-04 cash"
	tests := []struct{ text, lot, says string }{
		{"EDO0536 1.000 2026-05-04", "", saysNumber},
		{"EDO0536;1.000;2026-05-04", "", saysNumber},
		{"EDO0536,1.000,2026-05-04", "", saysNumber},
		{"EDO0536\t1.000\t2026-05-04", "", saysNumber},
		{"EDO0536\n1.000\n2026-05-04", "", saysNumber},
		{"EDO0536 1.000.000 2026-05-04", "", saysNumber},
		{"EDO0536 1.0000 2026-05-04", "", saysNumber},
		{"EDO0536 1'000 2026-05-04", "", saysNumber},
		{"EDO0536 1.000 40 2026-05-04", "", saysNumber},
		{"EDO0536 40szt 5 2026-05-04", "", saysNumber},
		{"EDO0536 1,000 2026-05-04", "", "More than one number here could be the number of bonds: 1 and 000. Keep only the right one, without spaces in it."},
		{"EDO0536\t1 000\t2026-05-04", thousand, ""},
		{"EDO0536\t1.000,00 PLN\t2036-05-04", "", saysNumber},
		{"EDO0536\t4.000,00\t2036-05-04", "", saysNumber},
		{"EDO0536 4.000,00 2036-05-04", "", saysNumber},
		{"EDO0536 4 000,00 2036-05-04", "", saysNumber},
		{"EDO0536 4.000 PLN 2036-05-04", "", saysNumber},
		{"EDO0536 4,000.00 PLN 2036-05-04", "", saysNumber},
		{"EDO0536 4,000.00 2036-05-04", "", saysNumber},
		{"EDO0536 100.00 2036-05-04", "", saysNumber},
		{"EDO0536 4000 zl 2036-05-04", "", saysNumber},
		{"EDO0536 4000 pln 2036-05-04", "", saysNumber},
		{"EDO0536 PLN 4000 2036-05-04", "", saysNumber},
		{"EDO0536 PLN 4 000,00 2036-05-04", "", saysNumber},
		{"EDO0536 4000 PLN 40 2036-05-04", "", saysNumber},
		{"EDO0536\t40\t4.000,00 PLN\t2036-05-04", forty + " matures 2036-05-04", ""},
		{"EDO0536 40 4.000,00 PLN 2,00 PLN 2036-05-04", forty + " matures 2036-05-04", ""},
		{"EDO0536\t40\t4,000.00 PLN\t2036-05-04", forty + " matures 2036-05-04", ""},
		{"EDO0536,40,4000,00 PLN,2036-05-04", forty + " matures 2036-05-04", ""},
		{"EDO0536 4000 EUR 2036-05-04", "", saysNumber},
		{"EDO0536 4 tys. zł 2036-05-04", "", saysNumber},
		{"EDO0536 wartość 4000 2036-05-04", "", saysNumber},
		{"EDO0536 4 maja 2026-05-04", "", saysNumber},
		{"EDO0536 40 szt. 2026-05-04", forty, ""},
		{"EDO0536 2026-05-04 40 exchange", "EDO0536 40 2026-05-04 exchange", ""},
		{"EDO0536 12345678901234567890 2026-05-04", "", saysNumber},
		{"EDO0536 5,6% 2026-05-04", "", saysNumber},
		{"EDO0536 5 % 2026-05-04", "", saysNumber},
		{"EDO0536 40 5,6% 2026-05-04", forty, ""},
		{"EDO0536 40 2026-05-04 12:30", forty, ""},
		{"EDO0536 2026-05-04 12:30", "", saysNumber},
		{"EDO0536 40 05.05.2026 2036-05-04", "", saysNoDate},
		{"EDO0536 40 2026-05-04.", "", saysNoDate},
		{"EDO0536 40 2026-05-04 2036-05-10", "", "More than one date here could be the purchase date. Keep only the right one."},
		{"EDO0536 40 2026-05-04 (exchange)", "EDO0536 40 2026-05-04 exchange", ""},
		{"EDO0536 40 2026-05-04 zamianą", "", "Write exchange instead of zamiana if you got these bonds by exchanging maturing ones, or remove the word."},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			t.Parallel()
			checkLines(t, tt.text, []readLine{{1, tt.lot, tt.says}})
		})
	}
}

// TestReadNumberedOrders checks that an order stays one whatever numbers its row
// has: a redemption, a sale and an unpaid order never become a lot, and one that
// was carried out needs a fix when a number may be its bonds.
func TestReadNumberedOrders(t *testing.T) {
	t.Parallel()
	const (
		done   = "EDO0536 40 2026-05-12 cash ordered"
		redeem = "An order of the kind “Wykup” adds no lot. If you no longer hold the bonds bought in another line, remove that line."
		write  = "Remove the line, or write the lot as a series, a number of bonds and a purchase date."
	)
	tests := []struct{ text, lot, says string }{
		{"1\tZakup\t2026-05-12\tEDO0536\t4 000,00 PLN\tOczekuje na opłacenie", "", saysUnpaid},
		{"1 Zakup 2026-05-12 EDO0536 4 000,00 PLN Oczekuje na opłacenie", "", saysUnpaid},
		{"12345\tZakup\t2026-05-12\tEDO0536\t4 000,00 PLN\tZrealizowana", "", saysValue},
		{"1.\tZakup\t2026-05-12\tEDO0536\t4 000,00 PLN\tZrealizowana", "", saysValue},
		{"Zakup\t2026-05-12\tEDO0536\t40\t4 000,00 PLN\tZrealizowana", "", saysValue},
		{"1\nZakup\n2026-05-12\nEDO0536\n4 000,00 PLN\nZrealizowana", "", saysValue},
		{"Zakup EDO0536 40 2026-05-04", "", saysStatus},
		{"Zamiana EDO0536 40 2026-05-04", "", saysStatus},
		{"Wykup EDO0536 40 2026-05-04", "", redeem},
		{"7\tWykup\t2026-05-12\tEDO0536\t4 000,00 PLN\tZrealizowana", "", redeem},
		{"Sprzedaż EDO0536 40 2026-05-04", "", "OpenFief doesn't know orders of the kind “Sprzedaż”. " + write},
		{"EDO0536 40 2026-05-04 sprzedaż", "", "OpenFief doesn't know orders of the kind “sprzedaż”. " + write},
		{"EDO0536 40 2026-05-04 wykupione", "", "An order of the kind “wykupione” adds no lot. If you no longer hold the bonds bought in another line, remove that line."},
		{"Zakup: EDO0536 40 2026-05-04", "", "OpenFief doesn't know orders of the kind “Zakup:”. " + write},
		{"EDO0536 40 2026-05-04 Zrealizowana częściowo", "", saysNumber},
		{"EDO0536 40 2026-05-04 Odrzucona", "", "Its status is “Odrzucona”. Only orders with the status “Zrealizowana” are added."},
		{"EDO0536 40 2026-05-04 Oczekuje na opłacenie", "", saysUnpaid},
		{"Transfer\t2026-05-12\tEDO0536\t40\t4 000,00 PLN\tZrealizowana", "", "OpenFief doesn't know orders of the kind “Transfer”. " + write},
		{"Zakup\t2026-05-12\tEDO0536\t4 000,00 PLN\tZrealizowana częściowo", "", saysValue},
		{"Zakup\t2026-05-12\tEDO0536\t4 000,00 PLN\tZrealizowana\tczęściowo", "", saysValue},
		{"Zakup\t2026-05-12\tEDO0536\t4 000,00 PLN\tNiezrealizowana", "", "Its status is “Niezrealizowana”. Only orders with the status “Zrealizowana” are added."},
		{"Zakup\t2026-05-12\tEDO0536\t4.000,00 PLN\tZrealizowana", done, ""},
		{"Zakup\t2026-05-12\tEDO0536\t4,000.00 PLN\tZrealizowana", done, ""},
		{"Zakup\t2026-05-12\tEDO0536\t4.000 PLN\tZrealizowana", "", saysValue},
		{"Zakup\t2026-05-12\tEDO0536\tPLN 4000\tZrealizowana", done, ""},
		{"Przedterminowy wykup dostępny\nEDO0536\t40\t2036-05-04", "", ""},
		{"Stan na\n2026-10-28\nEDO0536\n40\n4 012,00 PLN\n2036-05-04", "EDO0536 40 2026-05-04 cash matures 2036-05-04", ""},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			t.Parallel()
			if strings.HasPrefix(tt.text, "Przedterminowy") { // a text above the table is no order
				checkLines(t, tt.text, []readLine{{2, "EDO0536 40 2026-05-04 cash matures 2036-05-04", ""}})
				return
			}
			checkLines(t, tt.text, []readLine{{1, tt.lot, tt.says}})
		})
	}
}

// TestReadCountsBeforeSeries checks a table copied one cell a line whose bonds'
// number comes before the series: no line takes the number of the next one, so
// each needs a fix, and so does the first line below a number that belongs to
// none.
func TestReadCountsBeforeSeries(t *testing.T) {
	t.Parallel()
	two := func(a, b string) string {
		return "More than one number here could be the number of bonds: " + a + " and " + b + ". Keep only the right one, without spaces in it."
	}
	tests := []struct {
		cells string
		want  []readLine
	}{
		{"40/EDO0536/2026-05-04/30/EDO0636/2026-06-01/70", []readLine{{1, "", two("40", "30")}, {5, "", saysNumber}}},
		{"Konto/40/EDO0536/2026-05-04/30/EDO0636/2026-06-01/70", []readLine{{2, "", two("40", "30")}, {6, "", saysNumber}}},
		{"40/EDO0536/2026-05-04", []readLine{{1, "", saysNumber}}},
		{"40/2026-05-04/EDO0536/30/2026-05-05/EDO0536/70", []readLine{{2, "", saysNumber}, {6, "", saysNoDate}}},
		{"40/cash/EDO0536/2026-05-04/30/cash/EDO0636/2026-06-01/70/cash", []readLine{{3, "", saysNumber}, {7, "", saysNumber}}},
		{"3/EDO0536/40/2026-05-04", []readLine{{1, "", two("3", "40")}}},
		{"2026-05-04/EDO0536/40/2026-05-05/EDO0536/30", []readLine{
			{1, "", "More than one date here could be the purchase date. Keep only the right one."}, {5, "", saysNoDate},
		}},
		{"EDO0536/2026-05-04/40/EDO0636/2026-06-01/30", []readLine{{1, "EDO0536 40 2026-05-04 cash", ""}, {4, "EDO0636 30 2026-06-01 cash", ""}}},
	}
	for _, tt := range tests {
		t.Run(tt.cells, func(t *testing.T) {
			t.Parallel()
			checkLines(t, strings.ReplaceAll(tt.cells, "/", "\n"), tt.want)
		})
	}
	if list, err := ingest.ReadBondLotLines("40\nEDO0536\n2026-05-04", onDay(t, "2026-10-29")); err != nil || list.Lines[0].Text != "40 EDO0536 2026-05-04" {
		t.Errorf("the line reads %+v, %v; want the number in it", list, err)
	}
}

// TestReadTablesBelowNumbers checks that a count, a page size or a date above
// either of the bond service's tables changes none of its rows, however they were
// copied.
func TestReadTablesBelowNumbers(t *testing.T) {
	t.Parallel()
	held := copies([]string{"Emisja", "Liczba", "Wartość", "Data wykupu"}, [][]string{
		{"EDO0536", "40", "4 012,00 PLN", "2036-05-04"}, {"COI0827", "31", "3 311,42 PLN", "2027-08-17"},
	})
	orders := copies([]string{"Rodzaj dyspozycji", "Data złożenia", "Emisja", "Wartość", "Status"}, [][]string{
		{"Zakup", "2026-05-12", "EDO0536", "4 000,00 PLN", "Zrealizowana"}, {"Przedterminowy wykup", "2026-10-12", "COI0530", "104,20 PLN", "Zrealizowana"},
	})
	tests := []struct {
		tables map[string]string
		want   []readLine
	}{
		{held, []readLine{{1, "EDO0536 40 2026-05-04 cash matures 2036-05-04", ""}, {2, "COI0827 31 2023-08-17 cash matures 2027-08-17", ""}}},
		{orders, []readLine{{1, "EDO0536 40 2026-05-12 cash ordered", ""}, {2, "", "An order of the kind “Przedterminowy wykup” adds no lot. If you no longer hold the bonds bought in another line, remove that line."}}},
	}
	for _, above := range []string{
		"Moje obligacje\n4", "Pokaż\n10", "Pokaż\n10\nwierszy", "1.000", "Stan na\n2026-10-28", "Stan na\n2026-05-20", "2026-10-28",
		"4\n2026-10-28", "Stan na\n2026-10-28\n4", "Wykup\n2026-10-28",
	} {
		for _, tt := range tests {
			for name, table := range tt.tables {
				t.Run(above+" "+name, func(t *testing.T) {
					t.Parallel()
					checkRows(t, above+"\n"+table, tt.want)
				})
			}
		}
	}
	checkLines(t, "Liczba\n4\nEmisja\nLiczba\nWartość\nData wykupu\nEDO0536\n40\n4 012,00 PLN\n2036-05-04", []readLine{{7, "EDO0536 40 2026-05-04 cash matures 2036-05-04", ""}})
}

// checkRows is checkLines with the rows numbered from 1, since the line a row
// starts on depends on how its table was copied.
func checkRows(t *testing.T, text string, want []readLine) {
	t.Helper()
	list, err := ingest.ReadBondLotLines(text, onDay(t, "2026-10-29"))
	if err != nil {
		t.Fatalf("ReadBondLotLines: %v", err)
	}
	got := readLines(t, list.Lines)
	for i := range got {
		got[i].Number = i + 1
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("rows of %q (-want +got):\n%s", text, diff)
	}
}

// TestReadLabelledCountsBeforeSeries checks that a header between a number and the
// series below it doesn't hide that each number belongs to the series after it.
func TestReadLabelledCountsBeforeSeries(t *testing.T) {
	t.Parallel()
	for _, text := range []string{
		"Liczba/40/Emisja/EDO0536/Data wykupu/2036-05-04/Liczba/30/Emisja/EDO0636/Data wykupu/2036-06-04/Liczba/70",
		"40/Emisja/EDO0536/Data wykupu/2036-05-04/30/Emisja/EDO0636/Data wykupu/2036-06-04/70",
		"Liczba\t40/Emisja\tEDO0536/Data wykupu\t2036-05-04/Liczba\t30/Emisja\tEDO0636/Data wykupu\t2036-06-04/Liczba\t70",
		"Liczba/Emisja/Data wykupu/40/EDO0536/2036-05-04/30/EDO0636/2036-06-04/70",
		"4/Liczba/Emisja/Data wykupu/40/EDO0536/2036-05-04/30/EDO0636/2036-06-04/70",
		"2026-05-04/Emisja/EDO0536/40/2026-05-05/Emisja/EDO0536/30",
		"Liczba/40/Status/Opłata (1 szt.)/Emisja/EDO0536/Data wykupu/2036-05-04/Liczba/30/Status/Opłata (1 szt.)/Emisja/EDO0636/Data wykupu/2036-06-04",
		"40/Emisja/EDO0536/Data wykupu/2036-05-04/Liczba/30/Emisja/EDO0636/Data wykupu/2036-06-04",
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			list, err := ingest.ReadBondLotLines(strings.ReplaceAll(text, "/", "\n"), onDay(t, "2026-10-29"))
			if err != nil {
				t.Fatalf("ReadBondLotLines: %v", err)
			}
			for i := range list.Lines {
				if l := &list.Lines[i]; l.Books() {
					t.Errorf("line %d reads as %s bonds of %s, want it to need a fix", l.Number, l.Lot.Quantity.Decimal(), l.Lot.Series())
				}
			}
		})
	}
}

// TestReadOrderStatus checks that what a page shows beside the status of an order
// that was carried out doesn't hide it, and that only what may say how much of it
// was needs a fix.
func TestReadOrderStatus(t *testing.T) {
	t.Parallel()
	const done = "EDO0536 40 2026-05-12 cash ordered"
	for status, lot := range map[string]string{
		"Zrealizowana w całości": done, "Zrealizowana (2026-05-14)": done, "Zrealizowana.": done, "Zrealizowana Szczegóły": done,
		"Zrealizowana 2026-05-14": done, "Zrealizowana (14.05.2026)": done, "Zrealizowana 14.05.2026": done, "Zrealizowana (2026-05-14 12:30)": done,
		"Zrealizowana - w całości, 2026-05-14 Szczegóły": done, "ZREALIZOWANA": done, "Zrealizowana Pobierz potwierdzenie": done,
		"Zrealizowana częściowo": "", "Zrealizowana (częściowo)": "", "Zrealizowana w części": "", "Zrealizowana w 50%": "", "Zrealizowana 50%": "",
		"Zrealizowana nie w całości": "", "Zrealizowana (20)": "", "Zrealizowana 20 z 40": "", "Zrealizowana (20 z 40)": "", "Zrealizowana/20": "",
		"Zrealizowana Szczegóły, pobierz potwierdzenie": done, "Zrealizowana 20:40": done, "Zrealizowana 23:59:59": done,
		"Zrealizowana Szczegóły 20 z 40": "", "Zrealizowana, zobacz: anulowano 20": "", "Zrealizowana 24:40": "", "Zrealizowana 20:60": "",
		"Zrealizowana Szczegóły częściowo": "", "Zrealizowana w połowie": "", "Zrealizowana w": "",
	} {
		for _, gap := range []string{"\t", " ", "\n"} {
			t.Run(status+gap, func(t *testing.T) {
				t.Parallel()
				says := ""
				if lot == "" {
					says = saysValue
				}
				checkLines(t, strings.Join([]string{"Zakup", "2026-05-12", "EDO0536", "4 000,00 PLN", status}, gap), []readLine{{1, lot, says}})
			})
		}
	}
}

// TestReadWordsBesideNumbers checks that a dash and the plain words people write
// between a number of bonds and a date leave the number one, and that nothing that
// may measure it does.
func TestReadWordsBesideNumbers(t *testing.T) {
	t.Parallel()
	const forty = "EDO0536 40 2026-05-04 cash"
	for text, lot := range map[string]string{
		"EDO0536 - 40 - 2026-05-04": forty, "EDO0536 – 40 – 2026-05-04": forty, "EDO0536 | 40 | 2026-05-04": forty,
		"EDO0536 qty 40 2026-05-04": forty, "EDO0536 qty: 40 2026-05-04": forty, "EDO0536 40 qty 2026-05-04": forty,
		"EDO0536 szt. 40 2026-05-04": forty, "EDO0536 40 szt 2026-05-04": forty, "EDO0536 40 szt. z dnia 2026-05-04": forty,
		"EDO0536 40 on 2026-05-04": forty, "EDO0536 40 dnia 2026-05-04": forty, "EDO0536 40 z dnia 2026-05-04": forty,
		"- EDO0536 40 2026-05-04": forty, "EDO0536 - 40 szt. - 2026-05-04": forty,
		"EDO0536 wartość - 4000 2026-05-04": "", "EDO0536 4000 - EUR 2026-05-04": "", "EDO0536 on 4 2026-05-04": "", "EDO0536 dnia 4 2026-05-04": "",
		"EDO0536 4 - tys. 2026-05-04": "", "EDO0536 40 on hold 2026-05-04": "", "EDO0536 40 z 2026-05-04": "",
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			says := ""
			if lot == "" {
				says = saysNumber
			}
			checkLines(t, text, []readLine{{1, lot, says}})
		})
	}
}

// TestReadOrderAboveSeries checks that the kind of an order right above the first
// series, in a text copied one cell a line, makes that row an order, and that
// "Zakup" and a page's title, also one above the table's headers, don't.
func TestReadOrderAboveSeries(t *testing.T) {
	t.Parallel()
	const (
		row   = "/EDO0536/40/2026-05-04"
		write = "Remove the line, or write the lot as a series, a number of bonds and a purchase date."
	)
	tests := []struct {
		cells string
		want  []readLine
	}{
		{"Przedterminowy wykup" + row, []readLine{{1, "", "An order of the kind “Przedterminowy wykup” adds no lot. If you no longer hold the bonds bought in another line, remove that line."}}},
		{"Zamiana" + row, []readLine{{1, "", saysStatus}}},
		{"Sprzedaż" + row, []readLine{{1, "", "OpenFief doesn't know orders of the kind “Sprzedaż”. " + write}}},
		{"Konto/ZAKUP" + row, []readLine{{3, "EDO0536 40 2026-05-04 cash", ""}}},
		{"Wykup" + row, []readLine{{2, "EDO0536 40 2026-05-04 cash", ""}}},
		{"Przedterminowy wykup/Emisja/Liczba/Data wykupu/EDO0536/40/2036-05-04/Przedterminowy wykup/EDO0636/30/2036-06-04", []readLine{
			{5, "EDO0536 40 2026-05-04 cash matures 2036-05-04", ""}, {9, "EDO0636 30 2026-06-04 cash matures 2036-06-04", ""},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.cells, func(t *testing.T) {
			t.Parallel()
			checkLines(t, strings.ReplaceAll(tt.cells, "/", "\n"), tt.want)
		})
	}
}

// TestReadOrdersWithKindAboveSeries checks a list of orders copied one cell a line, each with its kind
// right above its series and its date below, after its value, with the columns' names and without them:
// no order takes the next one's value.
func TestReadOrdersWithKindAboveSeries(t *testing.T) {
	t.Parallel()
	for name, order := range map[string]string{
		"with names":    "Wartość/%s PLN/Zakup/Emisja/%s/Status/Zrealizowana/Data złożenia/%s",
		"without names": "%s PLN/Zakup/%s/Zrealizowana/%s",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			text := fmt.Sprintf(order, "4 000,00", "EDO0536", "2026-05-12") + "/" + fmt.Sprintf(order, "3 000,00", "EDO0636", "2026-06-12")
			list, err := ingest.ReadBondLotLines(strings.ReplaceAll(text, "/", "\n"), onDay(t, "2026-10-29"))
			if err != nil {
				t.Fatalf("ReadBondLotLines: %v", err)
			}
			for i := range list.Lines {
				if l := &list.Lines[i]; l.Books() && l.Lot.Series().String() == "EDO0536" && l.Lot.Quantity.Decimal().String() != "40" {
					t.Errorf("line %d reads as %s bonds of EDO0536, want 40 or a fix", l.Number, l.Lot.Quantity.Decimal())
				}
			}
		})
	}
}
