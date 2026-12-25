package demo

import (
	"iter"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation"
)

const (
	// ppm is one in millionths.
	ppm = 1_000_000
	// minCents keeps a price path from reaching zero.
	minCents = 100
	// centsExp is the decimal exponent of an amount in hundredths.
	centsExp = -2
)

// pricePath is one instrument's synthetic closes, in hundredths of its
// currency, on the simulated venue's trading days.
type pricePath map[kernel.Date]int64

// firstTradingDay is the calendar date every price walk starts on. It never moves
// with today, so a day's price depends on the seed and the day alone. It is the
// first day of the dataset of 2026-10-28, which the Ask box bench's recorded
// answers are graded on (tools/askbench), so that dataset stays as it was; no
// earlier one can be made (ErrTooEarly).
func firstTradingDay() kernel.Date {
	const year, day = 2025, 21
	return dateOf(time.Date(year, time.October, day, 0, 0, 0, 0, time.UTC))
}

// walk returns in's closes on every trading day from firstTradingDay on, in
// date order and without end: a random walk with drift, in integer arithmetic
// so that every close is an exact number of hundredths. Each day's return is
// driftPPM plus a uniform draw in [-volPPM, volPPM], in millionths. No day's
// close depends on how far the walk is read.
//
// Changing how it walks, firstTradingDay, or an instrument's start, drift,
// volatility or place in the catalog changes prices a demo has already shown,
// so it needs a fresh demo database (docs/dev/demo.md).
func walk(in *Instrument, seed uint64) iter.Seq2[kernel.Date, int64] {
	return func(yield func(kernel.Date, int64) bool) {
		r, cents := newRNG(seed), in.startCents
		for d := firstTradingDay(); ; d = d.AddDays(1) {
			if !execution.SimulatedTradingDay(d) {
				continue
			}
			if !yield(d, cents) {
				return
			}
			step := in.driftPPM + r.between(-in.volPPM, in.volPPM)
			cents = max(cents+cents*step/ppm, minCents)
		}
	}
}

// walkOf returns seed's walk of in, the i-th instrument of the catalog.
func walkOf(seed uint64, i int, in *Instrument) iter.Seq2[kernel.Date, int64] {
	return walk(in, seed^streamWalk^uint64(i+1)) //nolint:gosec // an index of the catalog
}

// cut returns the closes of w from first to last.
func cut(w iter.Seq2[kernel.Date, int64], first, last kernel.Date) pricePath {
	path := pricePath{}
	for d, c := range w {
		if d.After(last) {
			break
		}
		if !d.Before(first) {
			path[d] = c
		}
	}
	return path
}

// Prices returns seed's price of every instrument of the demo on each trading
// day from first to last, Monday to Friday, by instrument and then by date. A
// day's price is the same whatever the range and whenever it is asked for, and
// the one in a dataset of the seed, so a new trading day adds a price without a
// new dataset. There are none before firstTradingDay.
func Prices(seed uint64, first, last kernel.Date) ([]valuation.Price, error) {
	ins, err := Instruments()
	if err != nil {
		return nil, err
	}
	var out []valuation.Price
	for i := range ins {
		out = append(out, prices(seed, i, &ins[i], cut(walkOf(seed, i, &ins[i]), first, last), first, last)...)
	}
	return out, nil
}

// cents returns an amount in hundredths as a decimal.
func cents(n int64) kernel.Decimal { return kernel.NewDecimal(n, centsExp) }

// The units of an instrument a synthetic trading day sees traded, at least and
// at most.
const (
	minVolume = 20_000
	maxVolume = 200_000
)

// volumeOf returns the synthetic volume of the i-th instrument of the catalog on
// day d (D-273). Like a close, it depends on the seed and the day alone, and it
// is drawn apart from the closes, so it changes none of them.
func volumeOf(seed uint64, i int, d kernel.Date) kernel.Quantity {
	const dayShift = 32
	day := uint64(firstTradingDay().DaysUntil(d)) << dayShift //nolint:gosec // no price is before the first trading day
	r := newRNG(seed ^ streamVolume ^ uint64(i+1) ^ day)      //nolint:gosec // an index of the catalog
	return kernel.NewQuantity(kernel.NewDecimal(r.between(minVolume, maxVolume), 0))
}

// prices returns path as end-of-day prices of in, the i-th instrument of the
// catalog (D-21), each with its day's volume, in date order from first to last.
func prices(seed uint64, i int, in *Instrument, path pricePath, first, last kernel.Date) []valuation.Price {
	var out []valuation.Price
	for d := first; !d.After(last); d = d.AddDays(1) {
		if c, ok := path[d]; ok {
			volume := volumeOf(seed, i, d)
			out = append(out, valuation.Price{
				Instrument: in.Instrument.String(), Date: d, Close: kernel.NewMoney(cents(c), in.Currency),
				Volume: &volume, Source: PriceSource,
			})
		}
	}
	return out
}
