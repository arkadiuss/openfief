package demo

import (
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation"
)

// flaggedMarkPermille is how far above the demo's price the one flagged
// cross-check price lies, in thousandths: 3%, beyond the 1% threshold
// (D-110).
const flaggedMarkPermille = 1030

// permille is one in thousandths.
const permille = 1000

// crossCheckPrices returns IBKR's synthetic mark prices (D-22): for every
// monthly statement, each instrument held at its end marked at the demo's
// latest close on or before the statement's last day, so a check of a
// month that ends on a weekend compares with Friday's close (D-111). The
// latest statement's first instrument is marked 3% above it, so the demo
// shows a flagged price check (docs/dev/demo.md). They come from the IBKR
// institution and value nothing.
func crossCheckPrices(m *market, h *ibkrHistory) []valuation.CrossCheckPrice {
	var out []valuation.CrossCheckPrice
	for i := range h.statements {
		st := &h.statements[i]
		for j, in := range sortedInstruments(st.end.units) {
			day, permilles := st.to, int64(permille)
			if i == len(h.statements)-1 && j == 0 {
				day, permilles = flaggedDay(st.to), flaggedMarkPermille
			}
			c, ok := closeOnOrBefore(m.paths[in], day)
			if !ok {
				continue
			}
			out = append(out, valuation.CrossCheckPrice{
				Instrument: in.Instrument.String(), Date: day, Close: kernel.NewMoney(cents(c*permilles/permille), in.Currency), Source: IBKRInstitution,
			})
		}
	}
	return out
}

// flaggedDay returns the day of the flagged mark in a dataset whose latest
// statement ends on day: that day, or the one before when it is its month's
// last. Every later dataset has an unflagged mark on a month's last day, and
// none on another, so no dataset changes a mark another one shows.
func flaggedDay(day kernel.Date) kernel.Date {
	if day.Equal(lastOfMonth(day)) {
		return day.AddDays(-1)
	}
	return day
}

// closeOnOrBefore returns path's latest close dated on or before day,
// looking back a week at most.
func closeOnOrBefore(path pricePath, day kernel.Date) (int64, bool) {
	const week = 7
	for d := day; !d.Before(day.AddDays(-week)); d = d.AddDays(-1) {
		if c, ok := path[d]; ok {
			return c, true
		}
	}
	return 0, false
}
