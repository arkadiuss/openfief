package app_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/execution/app"
)

// TestDefaultsOfTheGatewaysDurations checks the defaults (D-286), and that they fit together.
func TestDefaultsOfTheGatewaysDurations(t *testing.T) {
	t.Parallel()
	p := app.DefaultGatewayParams(time.Minute)
	got := []time.Duration{p.Stale, p.Patience.Confirm, p.CallTimeout, p.Settle, p.Every, p.Patience.InFlight, p.Lag}
	want := []time.Duration{
		15 * time.Minute, 30 * time.Minute, 10 * time.Second, 30 * time.Second, 5 * time.Minute, 5 * time.Minute, time.Minute,
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("the defaults (-want +got):\n%s", diff)
	}
	used, conflicts := p.Fit()
	if diff := cmp.Diff(p, used); diff != "" || len(conflicts) != 0 {
		t.Errorf("the defaults were changed, with the conflicts %v (-set +used):\n%s", conflicts, diff)
	}
}

// TestGatewayParamsFitTogether changes the defaults, whose call, wait and lag take 100
// seconds together, and checks what the gateway works with and what it says of it.
func TestGatewayParamsFitTogether(t *testing.T) {
	t.Parallel()
	const late = "the call timeout (OPENFIEF_GATEWAY_CALL_TIMEOUT) of 10s and the wait before an unanswered order is looked up (OPENFIEF_GATEWAY_SETTLE) of 30s and the lag of the broker's lists of 1m0s"
	for name, tt := range map[string]struct {
		change, used func(*app.GatewayParams)
		says         []string
	}{
		"each at its least": {change: func(p *app.GatewayParams) {
			p.CallTimeout, p.Settle, p.Every, p.Stale = time.Second, 10*time.Second, time.Minute, time.Minute
			p.Patience.InFlight, p.Patience.Confirm = 71*time.Second, 71*time.Second
		}},
		"each at its most": {change: func(p *app.GatewayParams) {
			const day = 24 * time.Hour
			p.CallTimeout, p.Settle, p.Every, p.Lag, p.Stale = time.Minute, 10*time.Minute, day, time.Hour, day
			p.Patience.InFlight, p.Patience.Confirm = day, 7*day
		}},
		"no time for a call": {
			change: func(p *app.GatewayParams) { p.CallTimeout = 0 },
			used:   func(p *app.GatewayParams) { p.CallTimeout = time.Second },
			says:   []string{"the call timeout (OPENFIEF_GATEWAY_CALL_TIMEOUT) is 0s, and may be from 1s to 1m0s: 1s is used"},
		},
		"looking up too early": {
			change: func(p *app.GatewayParams) { p.Settle = 9 * time.Second },
			used:   func(p *app.GatewayParams) { p.Settle = 10 * time.Second },
			says:   []string{"the wait before an unanswered order is looked up (OPENFIEF_GATEWAY_SETTLE) is 9s, and may be from 10s to 10m0s: 10s is used"},
		},
		"looking up too late": {
			change: func(p *app.GatewayParams) { p.Settle = 11 * time.Minute },
			used: func(p *app.GatewayParams) {
				p.Settle, p.Patience.InFlight = 10*time.Minute, 11*time.Minute+10*time.Second
			},
			says: []string{
				"the wait before an unanswered order is looked up (OPENFIEF_GATEWAY_SETTLE) is 11m0s, and may be from 10s to 10m0s: 10m0s is used",
				"the allowance for a fill in flight (OPENFIEF_GATEWAY_IN_FLIGHT) is 5m0s, which is less than the call timeout (OPENFIEF_GATEWAY_CALL_TIMEOUT) of 10s and the wait before an unanswered order is looked up (OPENFIEF_GATEWAY_SETTLE) of 10m0s and the lag of the broker's lists of 1m0s: 11m10s is used",
			},
		},
		"never behind": {
			change: func(p *app.GatewayParams) { p.Lag = 0 },
			used:   func(p *app.GatewayParams) { p.Lag = time.Second },
		},
		"behind by less than nothing": {
			change: func(p *app.GatewayParams) { p.Lag = -time.Second },
			used:   func(p *app.GatewayParams) { p.Lag = time.Second },
			says:   []string{"the lag of the broker's lists is -1s, and may be from 1s to 1h0m0s: 1s is used"},
		},
		"the owner's staleness below the install's schedule": {
			change: func(p *app.GatewayParams) { p.Every = 20 * time.Minute },
			used:   func(p *app.GatewayParams) { p.Every, p.Stale = 20*time.Minute, 20*time.Minute },
			says:   []string{"the age at which a comparison is stale is 15m0s, which is less than the time between comparisons (OPENFIEF_GATEWAY_COMPARE_EVERY) of 20m0s: 20m0s is used"},
		},
		"never stale": {
			change: func(p *app.GatewayParams) { p.Stale = 25 * time.Hour },
			used:   func(p *app.GatewayParams) { p.Stale = 24 * time.Hour },
			says:   []string{"the age at which a comparison is stale is 25h0m0s, and may be from 5m0s to 24h0m0s: 24h0m0s is used"},
		},
		"suspending too soon": {
			change: func(p *app.GatewayParams) { p.Patience.Confirm = 99 * time.Second },
			used:   func(p *app.GatewayParams) { p.Patience.Confirm = 100 * time.Second },
			says:   []string{"the time before a difference suspends is 1m39s, which is less than " + late + ": 1m40s is used"},
		},
		"no time for a fill in flight": {
			change: func(p *app.GatewayParams) { p.Patience.InFlight = 99 * time.Second },
			used:   func(p *app.GatewayParams) { p.Patience.InFlight = 100 * time.Second },
			says:   []string{"the allowance for a fill in flight (OPENFIEF_GATEWAY_IN_FLIGHT) is 1m39s, which is less than " + late + ": 1m40s is used"},
		},
		"no duration": {
			change: func(p *app.GatewayParams) { p.Unread = map[app.Setting]string{app.SettingEvery: "often"} },
			says:   []string{`the time between comparisons (OPENFIEF_GATEWAY_COMPARE_EVERY) is "often", which is no duration: 5m0s is used`},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			set := app.DefaultGatewayParams(time.Minute)
			tt.change(&set)
			want := set
			if tt.used != nil {
				tt.used(&want)
			}
			used, conflicts := set.Fit()
			if diff := cmp.Diff(want, used); diff != "" {
				t.Errorf("what is used (-want +got):\n%s", diff)
			}
			says := make([]string, 0, len(conflicts))
			for _, c := range app.NewGateway(&app.GatewayDeps{}, set).Conflicts() {
				says = append(says, c.String())
			}
			if diff := cmp.Diff(tt.says, says, cmpopts.EquateEmpty()); diff != "" || len(conflicts) != len(says) {
				t.Errorf("%d conflicts, and the gateway says (-want +got):\n%s", len(conflicts), diff)
			}
		})
	}
}
