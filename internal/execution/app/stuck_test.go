package app_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// TestOnlyAnAgentsIntentsWithoutAnEndAreUnendable leaves out the owner's own sale and what
// ends with its fief's scope.
func TestOnlyAnAgentsIntentsWithoutAnEndAreUnendable(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
	got := app.Unendable([]app.Waiting{
		{Fief: "fief-1", Origin: execution.OriginAgent},
		{Fief: "fief-1", Origin: execution.OriginAgent},
		{Fief: "fief-2", Origin: execution.OriginSellAll},
		{Fief: "fief-3", Origin: execution.OriginAgent, ScopeEndsAt: at},
	})
	if diff := cmp.Diff(map[fiefs.ID]int{"fief-1": 2}, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

// TestWhatADriverSaysIsStuck has what a driver keeps from round to round: a fief is told of a
// quarter of an hour after the round that first saw it stuck, and not before.
func TestWhatADriverSaysIsStuck(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
	stuck := app.StuckFief{Account: "account-1", Fief: "fief-1", Intents: 2}
	first := app.KeepStuck(nil, []app.StuckFief{stuck}, at)
	later := app.KeepStuck(first, []app.StuckFief{stuck}, at.Add(app.UncheckedAfter))
	for name, tt := range map[string]struct {
		seen   map[fiefs.ID]app.SeenStuck
		now    time.Duration
		want   []app.StuckFief
		notYet *app.NotDrivenError
	}{
		"before a round":         {notYet: &app.NotDrivenError{}},
		"none stuck":             {seen: app.KeepStuck(first, nil, at), want: []app.StuckFief{}},
		"just before":            {seen: first, now: app.UncheckedAfter - time.Second, notYet: &app.NotDrivenError{Fief: "fief-1"}},
		"once the time is up":    {seen: first, now: app.UncheckedAfter, want: []app.StuckFief{stuck}},
		"since the first round":  {seen: later, now: app.UncheckedAfter, want: []app.StuckFief{stuck}},
		"stuck anew after a gap": {seen: app.KeepStuck(app.KeepStuck(first, nil, at), []app.StuckFief{stuck}, at.Add(time.Minute)), now: app.UncheckedAfter, notYet: &app.NotDrivenError{Fief: "fief-1"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := app.StuckLong(tt.seen, at.Add(tt.now))
			notYet, _ := errors.AsType[*app.NotDrivenError](err)
			if diff := cmp.Diff(tt.notYet, notYet); diff != "" {
				t.Errorf("not driven (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("stuck (-want +got):\n%s", diff)
			}
		})
	}
}

// TestTheOrdersOfEveryAccountAreCounted adds up what may be open.
func TestTheOrdersOfEveryAccountAreCounted(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		open []app.OpenAt
		want int
	}{
		"none":         {},
		"two accounts": {open: []app.OpenAt{{Account: "account-1", Orders: 2}, {Account: "account-2", Orders: 1}}, want: 3},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := app.OrdersLeftOpen(tt.open); got != tt.want {
				t.Errorf("%d, want %d", got, tt.want)
			}
		})
	}
}
