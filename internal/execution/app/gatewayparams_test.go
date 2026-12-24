package app_test

import (
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
)

// TestGatewayParamsFitTogether checks which durations the gateway and the check of its
// comparisons take, from the owner's two at their defaults: any where the schedule is no
// slower than a comparison grows stale, and no difference suspends before what a call
// leaves behind is over.
func TestGatewayParamsFitTogether(t *testing.T) {
	t.Parallel()
	if app.DefaultStale != 15*time.Minute || app.DefaultConfirm != 30*time.Minute {
		t.Errorf("the defaults are %s and %s, want 15 and 30 minutes", app.DefaultStale, app.DefaultConfirm)
	}
	for name, tt := range map[string]struct {
		change func(*app.GatewayParams)
		bad    bool
	}{
		"the defaults":                     {change: func(*app.GatewayParams) {}},
		"a schedule as slow as staleness":  {change: func(p *app.GatewayParams) { p.Every = app.DefaultStale }},
		"a schedule slower than staleness": {bad: true, change: func(p *app.GatewayParams) { p.Every = app.DefaultStale + time.Second }},
		"stale before the next comparison": {bad: true, change: func(p *app.GatewayParams) { p.Stale = 59 * time.Second }},
		"never stale":                      {bad: true, change: func(p *app.GatewayParams) { p.Stale = 0 }},
		"suspending as soon as it may":     {change: func(p *app.GatewayParams) { p.Patience.Confirm = 25 * time.Second }},
		"suspending too soon":              {bad: true, change: func(p *app.GatewayParams) { p.Patience.Confirm = 24 * time.Second }},
		"suspending later than in flight":  {change: func(p *app.GatewayParams) { p.Patience.Confirm = 24 * time.Hour }},
		"no time for a fill in flight":     {bad: true, change: func(p *app.GatewayParams) { p.Patience.InFlight = 24 * time.Second }},
		"no time for a call":               {bad: true, change: func(p *app.GatewayParams) { p.CallTimeout = 0 }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := app.GatewayParams{
				CallTimeout: 5 * time.Second, Settle: 10 * time.Second, Every: time.Minute, Lag: 10 * time.Second, Stale: app.DefaultStale,
				Patience: execution.Patience{Confirm: app.DefaultConfirm, InFlight: 10 * time.Minute},
			}
			tt.change(&p)
			var want error
			if tt.bad {
				want = app.ErrInvalidParams
			}
			if _, err := app.NewGateway(&app.GatewayDeps{}, p); !errors.Is(err, want) {
				t.Errorf("the gateway: %v, want %v", err, want)
			}
			if _, err := app.NewFreshness(nil, nil, p, time.Now); !errors.Is(err, want) {
				t.Errorf("the check of the comparisons: %v, want %v", err, want)
			}
		})
	}
}
