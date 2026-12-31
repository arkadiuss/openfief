package ingest_test

import (
	"strings"
	"testing"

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
		redeem = "An order of the kind “Wykup” adds no lot."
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
		{"EDO0536 40 2026-05-04 wykupione", "", "An order of the kind “wykupione” adds no lot."},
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
