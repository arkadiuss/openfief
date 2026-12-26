package main

import (
	"cmp"
	"context"
	"errors"
	"testing"
	"time"

	gocmp "github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
	"github.com/arkadiuss/openfief/internal/views"
)

// countedReads note what is read of the stored prices, and fail a read of the checks with err.
type countedReads struct {
	pricesBetween
	priceChecks

	prices, checks []string
	err            error
}

func (c *countedReads) PricesBetween(ctx context.Context, instrument string, from, to kernel.Date) ([]valuation.Price, error) {
	c.prices = append(c.prices, instrument+" from "+from.String())
	return c.pricesBetween.PricesBetween(ctx, instrument, from, to) //nolint:wrapcheck // it stands in for the store
}

func (c *countedReads) PriceChecksSince(ctx context.Context, instruments []string, from kernel.Date) ([]valuation.PriceCheck, error) {
	for _, in := range instruments {
		c.checks = append(c.checks, in+" from "+from.String())
	}
	if c.err != nil {
		return nil, c.err
	}
	return c.priceChecks.PriceChecksSince(ctx, instruments, from) //nolint:wrapcheck // it stands in for the use case
}

// since returns what was read since it was last asked.
func (c *countedReads) since() [2][]string {
	out := [2][]string{c.prices, c.checks}
	c.prices, c.checks = nil, nil
	return out
}

// errChecksUnread is a made-up failure of a read of the price checks.
var errChecksUnread = errors.New("made up")

// counted has the fixture's fiefs valued by closes whose reads are counted.
func (f *valuedFixture) counted(t *testing.T) *countedReads {
	t.Helper()
	closes, err := newStoredCloses(f.pool, f.venue)
	noErr(t, "the closes", err)
	out := &countedReads{pricesBetween: closes.prices, priceChecks: closes.checks}
	closes.prices, closes.checks = out, out
	f.valuedBy(fiefsapp.NewWorth(f.store, closes, time.UTC))
	return out
}

// TestClosesAreReadOncePerRequestAndRound has three fiefs hold one instrument: the list of the
// fiefs and a round of the drawdown watch each read its prices and their checks once, of no other
// instrument and of no older day than the valuation looks at. The next request reads them again,
// and so sees what was disputed and acknowledged since.
func TestClosesAreReadOncePerRequestAndRound(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.closeOf(t, "2026-02-27", "100")
	for _, id := range []fiefs.ID{"fief-1", "fief-2", "fief-3"} {
		f.open(t, id, "1000", fiefs.ModeAutotrade)
		f.buy(t, id, "buy-"+string(id), 5)
	}
	f.closeOf(t, "2026-03-02", "100")
	f.on(t, "2026-03-03")
	reads := f.counted(t)
	pages := f.pages()
	pages.values = f.worth
	// The earliest moment is the end of 2 March, when the fiefs opened: midnight, so 3 March.
	read := []string{f.in.String() + " from 2026-01-31"}
	once := [2][]string{read, read}
	for _, tt := range []struct {
		name string
		does func(*testing.T)
		why  string
	}{
		{"undisputed", func(*testing.T) {}, ""},
		{"disputed", func(t *testing.T) { t.Helper(); f.crossCheck(t, "2026-03-02", "120") }, "price_disputed"},
		{"acknowledged", f.acknowledge, ""},
	} {
		tt.does(t)
		got, err := pages.List(t.Context(), "", 10)
		noErr(t, "listing", err)
		whys := make([]string, 0, len(got))
		for i := range got {
			whys = append(whys, cmp.Or(got[i].Unvalued, &views.FiefValueUnknown{}).Why)
		}
		if diff := gocmp.Diff([]string{tt.why, tt.why, tt.why}, whys); diff != "" {
			t.Errorf("%s: why the fiefs have no value (-want +got):\n%s", tt.name, diff)
		}
		if diff := gocmp.Diff(once, reads.since()); diff != "" {
			t.Errorf("%s: what the list read (-want +got):\n%s", tt.name, diff)
		}
	}
	watch, _ := f.watchedBy(t)
	for range 2 {
		watch.round(t.Context())
		if diff := gocmp.Diff(once, reads.since()); diff != "" {
			t.Errorf("what a round read (-want +got):\n%s", diff)
		}
	}
}

// TestPricesWhoseChecksFailAreReadAgain fails the read of the checks under one request: nothing is
// valued by prices nobody knows to be undisputed, and the request's next fief reads both again.
func TestPricesWhoseChecksFailAreReadAgain(t *testing.T) {
	t.Parallel()
	f := newValuedFixture(t)
	f.closeOf(t, "2026-03-02", "100")
	f.crossCheck(t, "2026-03-02", "120")
	f.on(t, "2026-03-03")
	closes, err := newStoredCloses(f.pool, f.venue)
	noErr(t, "the closes", err)
	down := &countedReads{priceChecks: closes.checks, err: errChecksUnread}
	closes.checks = down
	ctx, ins, now := readingClosesOnce(t.Context()), []ledger.Instrument{f.in}, []time.Time{f.at}
	if _, err = closes.ClosesAt(ctx, ins, now); !errors.Is(err, errChecksUnread) {
		t.Errorf("with the checks unread: %v, want their error", err)
	}
	down.err = nil
	got, err := closes.ClosesAt(ctx, ins, now)
	noErr(t, "reading the closes", err)
	if got[0][f.in].Unknown != fiefs.UnknownPriceDisputed {
		t.Errorf("the close is %+v, want a disputed one", got[0][f.in])
	}
	// A longer time needs older prices than were read.
	got, err = closes.ClosesAt(ctx, ins, []time.Time{f.at.AddDate(0, -1, 0), f.at})
	noErr(t, "reading older closes", err)
	if got[0][f.in].Unknown != fiefs.UnknownNoPrice || got[1][f.in].Unknown != fiefs.UnknownPriceDisputed || len(down.checks) != 3 {
		t.Errorf("the closes are %+v after %v", got, down.checks)
	}
}
