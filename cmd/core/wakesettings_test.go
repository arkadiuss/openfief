package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefchange"
)

// wakeSettings are the wake settings as the core serves them over f's database.
func wakeSettings(f *wakesFixture) *fiefChanges {
	return &fiefChanges{trading: &trading{wakes: &agentWakes{Wakes: f.wakes}}}
}

func readWakeSettings(ctx context.Context, t *testing.T, c *fiefChanges) views.FiefWakeSettings {
	t.Helper()
	got, err := c.WakeSettings(ctx, "fief-1")
	noErr(t, "reading the wake settings", err)
	return got
}

func (f *wakesFixture) changeKinds() []orchestrationapp.ChangeKind {
	out := make([]orchestrationapp.ChangeKind, 0, len(f.sources.changes))
	for i := range f.sources.changes {
		out = append(out, f.sources.changes[i].Kind)
	}
	return out
}

// TestOwnerSetsTheWakeSettings reads the defaults, sets all three, and sets them again: each
// that changed has its audit entry, and a part left out stays.
func TestOwnerSetsTheWakeSettings(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	c, ctx := wakeSettings(f), t.Context()
	byDefault := readWakeSettings(ctx, t, c)
	wantNothingSet(t, &byDefault)

	eventWakes, percent := 1, kernel.NewDecimal(4, 0)
	set := &views.FiefWakeChange{
		Schedule: &views.FiefWakeSchedule{Cadence: "weekly", Weekday: time.Wednesday}, EventWakes: &eventWakes,
		PriceMove: &views.FiefPriceMove{Percent: &percent},
	}
	for range 2 {
		noErr(t, "setting all three", c.SetWakeSettings(ctx, string(ownerSessionID), "fief-1", set))
	}
	want := byDefault
	want.Schedule, want.OwnerSet, want.EventWakes, want.PriceMovePercent = *set.Schedule, true, 1, &percent
	if diff := cmp.Diff(want, readWakeSettings(ctx, t, c)); diff != "" {
		t.Errorf("after all three were set (-want +got):\n%s", diff)
	}
	all := make([]orchestrationapp.ChangeKind, 0, 4) // the three, and the price move again
	all = append(all, orchestrationapp.ChangeSchedule, orchestrationapp.ChangeEventWakes, orchestrationapp.ChangePriceMove)
	if diff := cmp.Diff(all, f.changeKinds()); diff != "" {
		t.Errorf("the audit entries (-want +got):\n%s", diff)
	}

	noErr(t, "taking the price move away", c.SetWakeSettings(ctx, string(ownerSessionID), "fief-1", &views.FiefWakeChange{PriceMove: &views.FiefPriceMove{}}))
	noErr(t, "setting nothing", c.SetWakeSettings(ctx, string(ownerSessionID), "fief-1", &views.FiefWakeChange{}))
	want.PriceMovePercent = nil
	if diff := cmp.Diff(want, readWakeSettings(ctx, t, c)); diff != "" {
		t.Errorf("after the price move was taken away (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(append(all, orchestrationapp.ChangePriceMove), f.changeKinds()); diff != "" {
		t.Errorf("the audit entries (-want +got):\n%s", diff)
	}
}

// wantNothingSet fails unless got are the settings of a fief whose owner set nothing.
func wantNothingSet(t *testing.T, got *views.FiefWakeSettings) {
	t.Helper()
	if got.OwnerSet || got.Schedule != got.Default || got.Default.Cadence == "" ||
		got.EventWakes != 3 || got.DefaultEventWakes != 3 || got.PriceMovePercent != nil || got.SuggestedPriceMovePercent != 5 {
		t.Errorf("with nothing set: %+v", got)
	}
}

// TestWakeSettingsChangeTogetherOrNotAtAll has each change refused, with a part of it that
// would pass alone: nothing is stored, and the owner reads why.
func TestWakeSettingsChangeTogetherOrNotAtAll(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	c, ctx := wakeSettings(f), t.Context()
	// The fief is followed, so that a new schedule needs the calendar.
	f.tick(t, "2026-03-02 10:00")
	before := readWakeSettings(ctx, t, c)
	eventWakes, less, five, hundred := 7, -1, kernel.NewDecimal(5, 0), kernel.NewDecimal(100, 0)
	weekly := &views.FiefWakeSchedule{Cadence: "weekly", Weekday: time.Wednesday}
	for name, tt := range map[string]struct {
		fief   string
		on     views.FiefWakeChange
		broken func()
		want   error
		says   kernel.PublicText
	}{
		"a price move of 100": {
			on: views.FiefWakeChange{EventWakes: &eventWakes, PriceMove: &views.FiefPriceMove{Percent: &hundred}}, want: fiefchange.ErrInvalid,
			says: "A price move is more than 0 and less than 100 percent, so nothing was changed. Enter a percentage such as 5.",
		},
		"a cap below zero": {
			on: views.FiefWakeChange{Schedule: weekly, EventWakes: &less}, want: fiefchange.ErrInvalid,
			says: "The cap on event wakes is zero or more, so nothing was changed. Enter a number such as 3.",
		},
		"a schedule there is none of": {
			on: views.FiefWakeChange{EventWakes: &eventWakes, Schedule: &views.FiefWakeSchedule{Cadence: "hourly"}}, want: fiefchange.ErrInvalid,
			says: "Pick a weekly schedule with its day, or every trading day. Nothing was changed.",
		},
		"no trading calendar": {
			on: views.FiefWakeChange{Schedule: weekly, EventWakes: &eventWakes}, want: fiefchange.ErrNoCalendar,
			broken: func() { f.sources.noCalendar = true },
			says:   kernel.PublicTextOf(fiefchange.ErrNoCalendar),
		},
		// The cap is stored, and then the closes the price move passes over can't be read.
		"closes that can't be read": {
			on: views.FiefWakeChange{EventWakes: &eventWakes, PriceMove: &views.FiefPriceMove{Percent: &five}}, want: errSourceDown,
			broken: func() {
				f.sources.list, f.sources.closesDown = []orchestrationapp.Instrument{movesUp()}, true
			},
			says: kernel.TextFailed,
		},
		"an unknown fief": {fief: "fief-9", on: views.FiefWakeChange{EventWakes: &eventWakes}, want: fiefchange.ErrUnknownFief},
	} {
		f.sources.noCalendar, f.sources.closesDown = false, false
		if tt.broken != nil {
			tt.broken()
		}
		fief := tt.fief
		if fief == "" {
			fief = "fief-1"
		}
		err := c.SetWakeSettings(ctx, string(ownerSessionID), fief, &tt.on)
		if !errors.Is(err, tt.want) || (tt.says != "" && kernel.PublicTextOf(err) != tt.says) {
			t.Errorf("%s: %v, told %q; want %v", name, err, kernel.PublicTextOf(err), tt.want)
		}
		f.sources.noCalendar, f.sources.closesDown = false, false
		if diff := cmp.Diff(before, readWakeSettings(ctx, t, c)); diff != "" {
			t.Errorf("%s changed the settings (-before +after):\n%s", name, diff)
		}
	}
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM orchestration.fief WHERE price_move IS NOT NULL OR event_wakes IS NOT NULL"); n != 0 {
		t.Error("a refused change is stored")
	}
	if _, err := c.WakeSettings(ctx, "fief-9"); !errors.Is(err, fiefchange.ErrUnknownFief) {
		t.Errorf("the settings of an unknown fief: %v, want ErrUnknownFief", err)
	}
}
