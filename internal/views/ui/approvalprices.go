package ui

import (
	"context"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// approvalPriceDays is how far back a request's page looks for a close and a volume.
const approvalPriceDays = 60

// approvalPrices say of each instrument that a request names whether OpenFief has a close
// and a volume of it. They are for the owner to read (D-244): none of it is signed, and
// one without a price can be approved.
type approvalPrices struct {
	Listed []listedPrice
	// Lacking says that at least one has no close or no volume, Unread that one couldn't
	// be asked for, and Days how far back was looked.
	Lacking, Unread bool
	Days            int
}

// priceState is whether OpenFief has a close or a volume, and why not.
type priceState string

// The states of a close or a volume. The template has words for each.
const (
	priceExists  priceState = "exists"
	priceMissing priceState = "missing"
	// priceUnread is one that couldn't be asked for, so nobody knows.
	priceUnread priceState = "unread"
)

// latestPrice is the latest close or volume of a listing: its state, and its day when it
// exists.
type latestPrice struct {
	State priceState
	Day   string
}

// listedPrice is one listing with its latest close and its latest volume.
type listedPrice struct {
	approvals.Listed

	Close, Volume latestPrice
}

// pricesOf looks up the stored prices of all, of the source each listing is
// valued at. What isn't known when ctx ends is said to be unread.
func (s *server) pricesOf(ctx context.Context, sess session, all []approvals.Listed) *approvalPrices {
	out := &approvalPrices{Listed: make([]listedPrice, 0, len(all)), Days: approvalPriceDays}
	read, today := map[string][]*viewsv1.InstrumentPrice{}, s.today()
	for _, l := range all {
		prices, done := read[l.ISIN]
		if !done && ctx.Err() == nil {
			got, err := s.read.ListInstrumentPrices(ctx, bearer(&viewsv1.ListInstrumentPricesRequest{
				Isin: l.ISIN, From: today.AddDays(-approvalPriceDays).String(), To: today.String(),
			}, sess))
			if done = err == nil; done {
				prices = got.Msg.GetPrices()
				read[l.ISIN] = prices
			} else {
				s.log.WarnContext(ctx, "reading the prices of an instrument for an approval", "code", connect.CodeOf(err).String())
			}
		}
		p := listedPrice{Listed: l, Close: latestPrice{State: priceUnread}, Volume: latestPrice{State: priceUnread}}
		if done {
			p = latestOf(l, prices)
		}
		out.Unread = out.Unread || !done
		out.Lacking = out.Lacking || p.Close.State == priceMissing || p.Volume.State == priceMissing
		out.Listed = append(out.Listed, p)
	}
	return out
}

// latestOf returns the latest close and the latest volume of the listing l among prices, of
// the source it is valued at. A price of another listing of the same ISIN is none
// of its.
func latestOf(l approvals.Listed, prices []*viewsv1.InstrumentPrice) listedPrice {
	var closed, traded string
	for _, p := range prices {
		if !p.GetPrimary() || p.GetInstrument().GetIsin() != l.ISIN || p.GetInstrument().GetSymbol() != l.Symbol {
			continue
		}
		closed = max(closed, p.GetDate())
		if p.GetVolume() != "" {
			traded = max(traded, p.GetDate())
		}
	}
	return listedPrice{Listed: l, Close: latestOn(closed), Volume: latestOn(traded)}
}

// latestOn is what exists on day, or what is missing for an empty one.
func latestOn(day string) latestPrice {
	if day == "" {
		return latestPrice{State: priceMissing}
	}
	return latestPrice{State: priceExists, Day: day}
}
