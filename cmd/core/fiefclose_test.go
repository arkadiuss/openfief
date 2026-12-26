package main

import (
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// When an agent's order without an end date is too late.

// TestAnOrderWithoutAnEndGoesOutInItsSessionAlone has the core be down for days once an order
// without an end date is routed: it goes out before the close of its session, and never later.
func TestAnOrderWithoutAnEndGoesOutInItsSessionAlone(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		down time.Duration
		took int
		want string
	}{
		"a second before the close": {59 * time.Second, 1, "routed working 0"},
		"at the close":              {time.Minute, 0, "released cancelled 0"},
		"three days later":          {72 * time.Hour, 0, "released cancelled 0"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.sources.market.Closes = f.clock.now().Add(time.Minute)
			f.routed(t, "fief-1", "buy-1", execution.SideBuy, 1)
			f.clock.pass(tt.down)
			f.run(t)
			f.want(t, "buy-1", tt.want)
			f.wantBroker(t, tt.took, tt.took)
		})
	}
}

// TestWhenAnIntentEnds checks the end an intent is stored with: the one its agent gave, however
// late, or else the close of its session, in every mode, and none for one that was rejected.
func TestWhenAnIntentEnds(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		mode  fiefs.Mode
		own   time.Duration
		units int64
		want  string
	}{
		"autotrade":        {mode: fiefs.ModeAutotrade, units: 1, want: "16:00"},
		"approve each":     {mode: fiefs.ModeApproveEach, units: 1, want: "16:00"},
		"manual":           {mode: fiefs.ModeManual, units: 1, want: "16:00"},
		"an end before it": {mode: fiefs.ModeAutotrade, own: time.Hour, units: 1, want: "11:00"},
		"an end after it":  {mode: fiefs.ModeAutotrade, own: 7 * time.Hour, units: 1, want: "17:00"},
		"rejected":         {mode: fiefs.ModeAutotrade, units: 1000, want: "none"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", tt.mode)
			f.sources.market.Closes = f.at.Add(6 * time.Hour)
			s := f.submission(t, "fief-1", "buy-1", execution.SideBuy, tt.units)
			if tt.own > 0 {
				s.ExpiresAt = f.at.Add(tt.own)
			}
			_, err := f.ledger.Submit(t.Context(), s)
			noErr(t, "submitting", err)
			if got := one[string](t, f, "SELECT COALESCE(to_char(expires_at AT TIME ZONE 'UTC', 'HH24:MI'), 'none') FROM execution.intent"); got != tt.want {
				t.Errorf("the intent ends at %s, want %s", got, tt.want)
			}
		})
	}
}

// TestWithoutTheCloseNoIntentIsTaken checks that an intent without an end is refused while the
// close isn't known, or once it has come since the market was read, and stores nothing. Sent
// again, it is taken.
func TestWithoutTheCloseNoIntentIsTaken(t *testing.T) {
	t.Parallel()
	for name, closes := range map[string]func(at time.Time) time.Time{
		"not known":   func(time.Time) time.Time { return time.Time{} },
		"has come":    func(at time.Time) time.Time { return at },
		"came before": func(at time.Time) time.Time { return at.Add(-time.Second) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			known := f.sources.market.Closes
			f.sources.market.Closes = closes(f.at)
			s := f.submission(t, "fief-1", "buy-1", execution.SideBuy, 1)
			if _, err := f.ledger.Submit(t.Context(), s); !errors.Is(err, executionapp.ErrUnavailable) {
				t.Errorf("submitting: %v, want ErrUnavailable", err)
			}
			if n := one[int](t, f, "SELECT count(*) FROM execution.intent"); n != 0 {
				t.Errorf("%d intents are stored, want nothing", n)
			}
			r := f.get(t, "fief-1")
			if left := r.Fief.Budget.Reservations(); len(left) > 0 {
				t.Errorf("%d reservations are left, want none", len(left))
			}
			f.sources.market.Closes = known
			f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
		})
	}
}
