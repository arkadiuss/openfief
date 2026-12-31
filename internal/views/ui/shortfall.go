package ui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// maxNamedInputs is how many missing inputs a page names; it counts the
// rest.
const maxNamedInputs = 3

// Shortfall says in plain words why the account is valued only through an
// earlier day: what its holdings lack, such as "EDO0932 has no inflation
// reading for July 2023 yet, so the account is valued through 31 August
// 2023.", or that it is still loading; empty when nothing is missing.
func (d *accountData) Shortfall() string { return shortfall(d.Status) }

// shortfall is Shortfall for the valuation status st.
func shortfall(st *viewsv1.ValuationStatus) string {
	missing := st.GetMissingInputs()
	if len(missing) == 0 {
		return ""
	}
	through := dayInWords(st.GetValuedThrough())
	cpi, rate := loadingIndex(missing, "cpi"), loadingIndex(missing, "reference_rate")
	if cpi || rate {
		return answer.LoadingAccount(cpi, rate, through, awaited(missing))
	}
	return lacks(missing) + ", so the account is valued through " + through + "."
}

// loadingIndex reports whether a reading of index among missing is still
// loading.
func loadingIndex(missing []*viewsv1.MissingInput, index string) bool {
	return slices.ContainsFunc(missing, func(m *viewsv1.MissingInput) bool { return m.GetLoading() && m.GetIndex() == index })
}

// awaited says what an account whose data is loading waits for: the month,
// when it is one loading reading, otherwise what each holding lacks.
func awaited(missing []*viewsv1.MissingInput) string {
	first := missing[0]
	if slices.ContainsFunc(missing, func(m *viewsv1.MissingInput) bool {
		return !m.GetLoading() || m.GetIndex() != first.GetIndex() || m.GetMonth() != first.GetMonth()
	}) {
		return lacks(missing)
	}
	return answer.LoadingReading(monthInWords(first.GetMonth()))
}

// lacks names what up to maxNamedInputs holdings lack and counts the rest.
func lacks(missing []*viewsv1.MissingInput) string {
	parts := make([]string, 0, maxNamedInputs)
	for _, m := range missing[:min(len(missing), maxNamedInputs)] {
		parts = append(parts, instrumentName(m.GetInstrument())+" has "+lackOf(m)+" yet")
	}
	what := strings.Join(parts, ", ")
	if more := len(missing) - len(parts); more > 0 {
		what += fmt.Sprintf(", and %d more can't be valued either", more)
	}
	return what
}

// instrumentName is the short name a sentence calls an instrument by: its
// symbol, or without one its label.
func instrumentName(i *viewsv1.Instrument) string {
	if s := i.GetSymbol(); s != "" {
		return s
	}
	return instrumentLabel(i)
}

// lackOf names the input m says is missing, with the month of an index
// reading or the day of a price or exchange rate.
func lackOf(m *viewsv1.MissingInput) string {
	switch m.GetReason() {
	case "price":
		return "no price for " + dayInWords(m.GetDate())
	case "fx_rate":
		return "no exchange rate for " + dayInWords(m.GetDate())
	case reasonIndexReading:
		names := map[string]string{"cpi": "inflation reading", "reference_rate": "NBP reference rate"}
		if name, ok := names[m.GetIndex()]; ok {
			return "no " + name + " for " + monthInWords(m.GetMonth())
		}
		return "no index reading for " + dayInWords(m.GetDate())
	}
	return missingLabel(m.GetReason()) + " for " + dayInWords(m.GetDate())
}

// dayInWords writes a date sent as YYYY-MM-DD as "31 August 2023"; any
// other text stays as sent.
func dayInWords(s string) string {
	d, err := kernel.ParseDate(s)
	if err != nil {
		return s
	}
	return fmt.Sprintf("%d %s %d", d.Day(), d.Month(), d.Year())
}

// monthInWords writes a month sent as YYYY-MM as "July 2023"; any other
// text stays as sent.
func monthInWords(s string) string {
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return s
	}
	return t.Format("January 2006")
}
