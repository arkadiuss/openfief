package simbroker

import (
	"errors"
	"maps"
	"slices"
	"strconv"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrBadClose reports a price source whose closes are out of order, outside the
// days asked for, not positive or not in the account's currency.
var ErrBadClose = errors.New("the price source gave a close that can't be used")

// Close is an instrument's one price of a trading day.
type Close struct {
	Day   kernel.Date
	Price kernel.Money
}

// FirstReached returns the first of closes, which are in date order, that a limit
// order fills at: at or under the limit for a buy, at or above it for a sale.
func FirstReached(side execution.Side, limit kernel.Money, closes []Close) (Close, bool) {
	for _, c := range closes {
		beyond := c.Price.Amount().Cmp(limit.Amount())
		if (side == execution.SideBuy && beyond <= 0) || (side == execution.SideSell && beyond >= 0) {
			return c, true
		}
	}
	return Close{}, false
}

// State is an account at the broker, and what one call changed of it. Every working
// order was tried on each day up to Through.
type State struct {
	Book

	Account ledger.AccountID
	// Stream names this account's events and begins its orders' IDs. The store gives
	// each account it opens another, so that nothing of an account that was removed
	// passes for one opened anew.
	Stream string
	// Opening is the cash the account opened with, at Opened.
	Opening kernel.Money
	Opened  time.Time
	// Clock is the latest time the broker has seen. It never goes back, whichever
	// replica asks.
	Clock   time.Time
	Through kernel.Date
	// Orders and Events count the account's orders and events, News not included.
	Orders, Events int64

	// Changed are the orders this call took, filled or cancelled, as they are now,
	// and News what it has to report, in order.
	Changed []Order
	News    []app.BrokerEvent
}

// Clone returns a copy that shares nothing with s.
func (s *State) Clone() *State {
	out := *s
	out.Units, out.Working = maps.Clone(s.Units), slices.Clone(s.Working)
	out.Changed, out.News = slices.Clone(s.Changed), slices.Clone(s.News)
	return &out
}

// Pass brings the account to the day today, at the time at: it fills every working
// order that a day since the last one reached, in the order of the days and, on one
// day, as the orders were placed. closes are the prices of the working orders'
// instruments on those days, each in date order.
func (s *State) Pass(at time.Time, today kernel.Date, closes map[ledger.Instrument][]Close) {
	type due struct {
		order Order
		close Close
	}
	var fills []due
	for i := range s.Working {
		o := s.Working[i]
		if c, ok := FirstReached(o.Side, o.Limit, closes[o.Instrument]); ok {
			fills = append(fills, due{order: o, close: c})
		}
	}
	slices.SortStableFunc(fills, func(a, b due) int { return a.close.Day.Compare(b.close.Day) })
	for i := range fills {
		s.fill(&fills[i].order, fills[i].close, at.Location())
	}
	s.Clock = at.UTC()
	if today.After(s.Through) {
		s.Through = today
	}
}

// Take takes the order at the time at, on a day whose prices are closes, none or
// one, or says why it is refused. An order that today's price reaches fills at once.
func (s *State) Take(o *app.PlaceOrder, at time.Time, closes []Close) (execution.BrokerOrderID, error) {
	if err := s.refusal(o); err != nil {
		return s.refuse(o, at, err)
	}
	s.Orders++
	taken := Order{
		ID: execution.BrokerOrderID("sim-" + s.Stream + "-" + strconv.FormatInt(s.Orders, 10)), Ref: o.Ref, Instrument: o.Instrument, Side: o.Side,
		Quantity: o.Quantity, Limit: o.Limit, State: execution.ReportedOpen, Placed: at.UTC(),
	}
	s.Working = append(s.Working, taken)
	s.Changed = append(s.Changed, taken)
	s.report(app.EventAccepted, &taken, at)
	if c, ok := FirstReached(taken.Side, taken.Limit, closes); ok {
		s.fill(&taken, c, at.Location())
	}
	return taken.ID, nil
}

// Cancel cancels every working order under the reference at the time at.
func (s *State) Cancel(ref execution.ClientRef, at time.Time) {
	working := slices.Clone(s.Working)
	for i := range working {
		o := &working[i]
		if o.Ref != ref {
			continue
		}
		o.State = execution.ReportedCancelled
		s.done(o)
		e := s.report(app.EventCancelled, o, at)
		e.Filled, e.Reference = o.Filled, string(o.ID)+"-cancel"
	}
}

// refuse reports that the order is refused, unless its numbers can't be stored, and
// returns why.
func (s *State) refuse(o *app.PlaceOrder, at time.Time, why error) (execution.BrokerOrderID, error) {
	if o.Ref != "" && readable(o.Quantity.Decimal(), o.Limit.Amount()) {
		s.News = append(s.News, app.BrokerEvent{Kind: app.EventRejected, Ref: o.Ref, Quantity: o.Quantity, Limit: o.Limit, At: at.UTC()})
	}
	return "", why
}

// refusal says why the broker refuses the order, or nil.
func (s *State) refusal(o *app.PlaceOrder) error {
	if err := s.Check(o.Instrument, o.Side, o.Quantity, o.Limit); err != nil {
		return err
	}
	if !readable(o.Quantity.Decimal(), o.Limit.Amount(), s.Cash.Amount().Add(o.Limit.Mul(o.Quantity.Decimal()).Amount())) {
		return ErrInvalidOrder
	}
	return nil
}

// readable says whether the numbers can be read back once they are stored
// (kernel.ParseDecimal).
func readable(numbers ...kernel.Decimal) bool {
	for _, d := range numbers {
		if _, err := kernel.ParseDecimal(d.String()); err != nil {
			return false
		}
	}
	return true
}

// fill fills the whole working order at the day's price. The fill is dated at the
// start of the day in loc, or when the order was placed if that was later.
func (s *State) fill(o *Order, c Close, loc *time.Location) {
	at := time.Date(c.Day.Year(), c.Day.Month(), c.Day.Day(), 0, 0, 0, 0, loc)
	if o.Placed.After(at) {
		at = o.Placed
	}
	s.Trade(o.Instrument, o.Side, o.Quantity, c.Price, s.Fee)
	o.Filled, o.State = o.Quantity, execution.ReportedFilled
	s.done(o)
	e := s.report(app.EventFill, o, at)
	e.Fill = execution.Fill{ID: fiefs.FillID(string(o.ID) + "-fill"), Quantity: o.Quantity, Price: c.Price, Fee: s.Fee, At: at.UTC()}
}

// done takes the order, as it ended, off the working ones.
func (s *State) done(o *Order) {
	s.Working = slices.DeleteFunc(s.Working, func(w Order) bool { return w.ID == o.ID })
	s.Changed = append(s.Changed, *o)
}

// report adds an event of the order to the news and returns it. Nothing but its fills
// tells of an order that didn't come through the gateway.
func (s *State) report(kind app.BrokerEventKind, o *Order, at time.Time) *app.BrokerEvent {
	e := app.BrokerEvent{Kind: kind, Ref: o.Ref, BrokerID: o.ID, Quantity: o.Quantity, Limit: o.Limit, Instrument: o.Instrument, Side: o.Side, At: at.UTC()}
	if o.Ref == "" && kind != app.EventFill {
		return &e
	}
	s.News = append(s.News, e)
	return &s.News[len(s.News)-1]
}

// checkCloses says whether the closes are in date order, from first to last,
// positive and in one currency.
func checkCloses(closes []Close, first, last kernel.Date) error {
	for _, c := range closes {
		if c.Day.Before(first) || c.Day.After(last) || c.Price.Sign() <= 0 || !c.Price.Currency().Equal(closes[0].Price.Currency()) {
			return ErrBadClose
		}
		first = c.Day.AddDays(1)
	}
	return nil
}
