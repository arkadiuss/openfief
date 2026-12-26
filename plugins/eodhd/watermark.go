package main

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation/eodhd"
)

// errBadWatermark reports a watermark this connector never returned.
var errBadWatermark = errors.New("watermark is not this connector's")

// watermark is the connector's watermark: the date of the latest close
// delivered for each instrument, keyed by ISIN, and for each index, keyed
// by its name. It travels as JSON; encoding/json writes map keys sorted, so
// the same marks always give the same text. It also keeps the listing found for each
// instrument, which costs a request of the quota to find.
type watermark struct {
	// Waiting are the ISINs and index names EODHD refused in the last sync, in the
	// order they come first in the next one (inOrder).
	Waiting []string          `json:"waiting,omitempty"`
	Prices  map[string]string `json:"prices,omitempty"`
	Indices map[string]string `json:"indices,omitempty"`
	// Listings are the listings found for instruments, keyed by ISIN (watermark.listing).
	Listings map[string]foundListing `json:"listings,omitempty"`
	// Later is about what the owner neither holds nor targets, nil while a sync has only
	// one of the two.
	Later *laterMarks `json:"later,omitempty"`
}

// foundListing is a listing EODHD's search found, and the day it did.
type foundListing struct {
	Code     string `json:"code"`
	Exchange string `json:"exchange"`
	Currency string `json:"currency"`
	Found    string `json:"found"`
}

// listingDays is how many days a found listing is used before EODHD is asked again, since
// an instrument can move to another exchange or be quoted in another currency.
const listingDays = 30

// quietDays is how many days a found listing may bring no new close before EODHD is asked
// for it again: longer than any holiday of the exchanges.
const quietDays = 7

// parseWatermark reads a watermark; empty is a first sync. Every mark must
// be a date.
func parseWatermark(s string) (watermark, error) {
	w := watermark{Prices: map[string]string{}, Indices: map[string]string{}, Listings: map[string]foundListing{}}
	if s == "" {
		return w, nil
	}
	if err := json.Unmarshal([]byte(s), &w); err != nil {
		return watermark{}, fmt.Errorf("%w: %w", errBadWatermark, err)
	}
	if w.Listings == nil {
		w.Listings = map[string]foundListing{}
	}
	if w.Prices == nil {
		w.Prices = map[string]string{}
	}
	if w.Indices == nil {
		w.Indices = map[string]string{}
	}
	for _, marks := range []map[string]string{w.Prices, w.Indices} {
		for key, mark := range marks {
			if _, err := kernel.ParseDate(mark); err != nil {
				return watermark{}, fmt.Errorf("%w: %s: %w", errBadWatermark, key, err)
			}
		}
	}
	return w, nil
}

// nextFrom is the first day to ask for key, whose marks are in marks: its
// mark, or start without one; and whether that day is due, on or before
// today. The marked day is asked for again, since what EODHD had of it may
// have been a part of the day only, with a volume and a close to correct.
func nextFrom(marks map[string]string, key string, start, today kernel.Date) (kernel.Date, bool) {
	mark, ok := marks[key]
	if !ok {
		return start, !start.After(today)
	}
	last, err := kernel.ParseDate(mark)
	if err != nil { // parseWatermark checked every mark
		return start, !start.After(today)
	}
	return last, !last.After(today)
}

// String is the watermark's text; no marks at all is empty, like a first
// sync's.
func (w watermark) String() string {
	if len(w.Prices) == 0 && len(w.Indices) == 0 && len(w.Waiting) == 0 && len(w.Listings) == 0 && w.Later == nil {
		return ""
	}
	b, err := json.Marshal(w)
	if err != nil { // maps of strings always marshal
		return ""
	}
	return string(b)
}

// listing returns the listing kept for in, and whether there is one to use today: found
// at most listingDays ago, on the exchange the owner named, if any. One that brought no
// new close for quietDays is looked for again after that many, since the instrument may
// trade on another exchange now.
func (w watermark) listing(in *instrument, today kernel.Date) (eodhd.Listing, bool) {
	kept, ok := w.Listings[in.isin.String()]
	if !ok || kept.Code == "" || !eodhd.SupportedExchange(kept.Exchange) || (in.exchange != "" && in.exchange != kept.Exchange) {
		return eodhd.Listing{}, false
	}
	found, err := kernel.ParseDate(kept.Found)
	if err != nil || found.After(today) || today.After(found.AddDays(listingDays)) {
		return eodhd.Listing{}, false
	}
	if w.quiet(in, found, today) {
		return eodhd.Listing{}, false
	}
	return eodhd.Listing{ISIN: in.isin, Code: kept.Code, Exchange: kept.Exchange, Currency: kept.Currency}, true
}

// quiet reports whether the listing found for in then has brought no new close for more
// than quietDays.
func (w watermark) quiet(in *instrument, found, today kernel.Date) bool {
	if !today.After(found.AddDays(quietDays)) {
		return false
	}
	last, err := kernel.ParseDate(w.Prices[in.isin.String()])
	return err != nil || today.After(last.AddDays(quietDays))
}

// keep keeps l, found today.
func (w watermark) keep(l *eodhd.Listing, today kernel.Date) {
	w.Listings[l.ISIN.String()] = foundListing{Code: l.Code, Exchange: l.Exchange, Currency: l.Currency, Found: today.String()}
}
