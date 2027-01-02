package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// storedMarch has a close of 2 March 2026 for every instrument, on a market whose sessions
// nothing knows. It says what it was asked, and the part down fails.
type storedMarch struct {
	day      kernel.Date
	disputed map[string]map[kernel.Date]bool
	down     string
	asked    []string
}

func (s *storedMarch) StoredPrices(_ context.Context, _ ledger.Instrument, from, to kernel.Date) ([]fiefs.DayPrice, error) {
	return []fiefs.DayPrice{{Day: s.day}}, s.ask("prices from " + from.String() + " to " + to.String())
}

func (s *storedMarch) DisputedDays(_ context.Context, _ []string, from kernel.Date) (map[string]map[kernel.Date]bool, error) {
	return s.disputed, s.ask("checks from " + from.String())
}

func (s *storedMarch) MarketSessions(context.Context, ledger.Instrument, fiefs.DayPrice, time.Time) (fiefs.MarketCalendar, error) {
	return fiefs.MarketCalendar{Unknown: true}, s.ask("sessions")
}

func (s *storedMarch) QuoteAt(fiefs.DayPrice, *fiefs.MarketCalendar, time.Time) (fiefs.Quote, error) {
	return fiefs.Quote{}, s.ask("quote")
}

func (s *storedMarch) TradingDay(kernel.Date) bool { return false }

func (s *storedMarch) ask(what string) error {
	s.asked = append(s.asked, what)
	if s.down == what {
		return errUnread
	}
	return nil
}

// TestStoredCloses reads the prices around the moments asked about, then which are disputed and
// then the sessions; under ReadingClosesOnce the prices and checks once; and nothing it
// couldn't read whole is kept.
func TestStoredCloses(t *testing.T) {
	t.Parallel()
	ins, err := brokertest.Instruments(1)
	if err != nil {
		t.Fatal(err)
	}
	day, err := kernel.NewDate(2026, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	at := func(month time.Month, d int) []time.Time {
		return []time.Time{time.Date(2026, month, d, 12, 0, 0, 0, time.UTC)}
	}
	const prices, checks = "prices from 2026-02-01 to 2026-04-04", "checks from 2026-02-01"
	stored := &storedMarch{day: day, down: checks}
	closes := app.NewStoredCloses(stored, stored)
	once := app.ReadingClosesOnce(t.Context())
	want := func(ctx context.Context, moments []time.Time, why fiefs.UnknownWhy, asked ...string) {
		t.Helper()
		stored.asked = nil
		got, err := closes.ClosesAt(ctx, ins, moments)
		switch {
		case stored.down != "":
			if !errors.Is(err, errUnread) {
				t.Errorf("ClosesAt = %v, want errUnread", err)
			}
		case err != nil || got[0][ins[0]].Unknown != why:
			t.Errorf("ClosesAt = %v, %v; want a close unknown for %q", got, err, why)
		}
		if diff := cmp.Diff(asked, stored.asked); diff != "" {
			t.Errorf("asked (-want +got):\n%s", diff)
		}
	}
	want(once, at(3, 4), "", prices, checks)
	stored.down, stored.disputed = "", map[string]map[kernel.Date]bool{ins[0].String(): {day: true}}
	want(once, at(3, 4), fiefs.UnknownPriceDisputed, prices, checks, "sessions")
	want(once, at(3, 4), fiefs.UnknownPriceDisputed, "sessions")
	// An earlier moment needs older prices than were read.
	want(once, at(2, 4), fiefs.UnknownNoCalendar, "prices from 2026-01-04 to 2026-03-07", "checks from 2026-01-04", "sessions")
	stored.disputed = nil
	want(t.Context(), at(3, 4), fiefs.UnknownNoCalendar, prices, checks, "sessions")
	stored.down = "sessions"
	want(t.Context(), at(3, 4), "", prices, checks, "sessions")
	stored.down = prices
	want(t.Context(), at(3, 4), "", prices)
}
