package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// TestGatewayParamsFromEnv checks that each variable sets its own duration, and that a bad
// value is kept for the gateway to report, with the variable's name, and stops nothing.
func TestGatewayParamsFromEnv(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		env  map[string]string
		want []time.Duration // The call, the wait, the schedule and a fill in flight, as used.
		says []string        // The variable each conflict names.
	}{
		"none set": {want: []time.Duration{10 * time.Second, 30 * time.Second, 5 * time.Minute, 5 * time.Minute}},
		"all set": {
			env:  map[string]string{gatewayCallTimeoutEnv: "20s", gatewaySettleEnv: " 1m ", gatewayCompareEveryEnv: "10m", gatewayInFlightEnv: "1h"},
			want: []time.Duration{20 * time.Second, time.Minute, 10 * time.Minute, time.Hour},
		},
		"all out of bounds": {
			env:  map[string]string{gatewayCallTimeoutEnv: "2m", gatewaySettleEnv: "0", gatewayCompareEveryEnv: "1s", gatewayInFlightEnv: "-1m"},
			want: []time.Duration{time.Minute, 10 * time.Second, time.Minute, 2*time.Minute + 10*time.Second},
			says: []string{gatewayCallTimeoutEnv, gatewaySettleEnv, gatewayCompareEveryEnv, gatewayInFlightEnv},
		},
		"no durations": {
			env:  map[string]string{gatewayCallTimeoutEnv: "soon", gatewaySettleEnv: "30", gatewayCompareEveryEnv: "5 min", gatewayInFlightEnv: "x"},
			want: []time.Duration{10 * time.Second, 30 * time.Second, 5 * time.Minute, 5 * time.Minute},
			says: []string{gatewayCallTimeoutEnv, gatewaySettleEnv, gatewayCompareEveryEnv, gatewayInFlightEnv},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p, conflicts := gatewayParamsFromEnv(func(k string) string { return tt.env[k] }, time.Minute).Fit()
			if diff := cmp.Diff(tt.want, []time.Duration{p.CallTimeout, p.Settle, p.Every, p.Patience.InFlight}); diff != "" {
				t.Errorf("the durations (-want +got):\n%s", diff)
			}
			if len(conflicts) != len(tt.says) {
				t.Fatalf("the conflicts are %v, want one for each of %q", conflicts, tt.says)
			}
			for i, env := range tt.says {
				if text := conflicts[i].String(); !strings.Contains(text, "("+env+")") {
					t.Errorf("%q doesn't name %s", text, env)
				}
			}
		})
	}
}

// badSettings are changes of the gateway's durations that conflict.
func badSettings() map[string]func(*executionapp.GatewayParams) {
	return map[string]func(*executionapp.GatewayParams){
		"the install compares less often than the owner's staleness": func(p *executionapp.GatewayParams) {
			p.Every, p.Stale = 10*time.Minute, freshFor
		},
		"a variable is out of its bounds": func(p *executionapp.GatewayParams) { p.Settle = time.Second },
		"a variable is no duration": func(p *executionapp.GatewayParams) {
			p.Unread = map[executionapp.Setting]string{executionapp.SettingEvery: "often"}
		},
	}
}

// restart ends the core and starts another with the durations.
func (f *gatewayFixture) restart(t *testing.T, params executionapp.GatewayParams) {
	t.Helper()
	f.params = params
	f.replica = f.newReplica(t)
	f.ledgerFixture.ledger = f.replica.ledger
}

// openAndRouted has fief-1 with an order open for 4 units and another not sent yet, then
// restarts the core with settings that conflict, and checks that it says so once.
func (f *gatewayFixture) openAndRouted(t *testing.T, bad func(*executionapp.GatewayParams)) execution.BrokerOrderID {
	t.Helper()
	f.trading(t, "fief-1")
	open := f.placed(t, "open", execution.SideBuy, 4)
	f.routed(t, "fief-1", "later", execution.SideBuy, 1)
	params := gatewayParams()
	bad(&params)
	f.restart(t, params)
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	var said []error
	f.gateway.Serve(ended, time.Second, func(err error) { said = append(said, err) })
	if c := f.gateway.Conflicts(); len(c) != 1 || len(said) != 1 || !errors.Is(said[0], executionapp.ErrSettings) || !strings.Contains(said[0].Error(), c[0].String()) {
		t.Errorf("the conflicts are %v and the log says %v, want one, the same in both", c, said)
	}
	return open
}

// wantNothingNew checks that a new intent is refused, and that a run goes well, sends no
// order and leaves the routed one as it is.
func (f *gatewayFixture) wantNothingNew(t *testing.T) {
	t.Helper()
	before := f.conn.Placed()
	_, err := f.replica.ledger.Submit(t.Context(), f.submission(t, "fief-1", "new", execution.SideBuy, 1))
	if !errors.Is(err, executionapp.ErrUnavailable) || !errors.Is(err, executionapp.ErrSettings) {
		t.Errorf("a new intent: %v, want ErrUnavailable and ErrSettings", err)
	}
	f.run(t)
	f.want(t, "later", "routed")
	if n := f.conn.Placed(); n != before {
		t.Errorf("%d orders were sent", n-before)
	}
}

// TestKillWhileTheSettingsConflict starts a core whose settings conflict while an order is
// open: it takes and sends nothing new, books a fill, compares the account, and a kill
// cancels the open order.
func TestKillWhileTheSettingsConflict(t *testing.T) {
	t.Parallel()
	for name, bad := range badSettings() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			open := f.openAndRouted(t, bad)
			const compared = "SELECT count(*) FROM execution.reconciliation"
			before := one[int](t, f.ledgerFixture, compared)
			f.brokerFills(t, open, 1)
			f.wantNothingNew(t)
			f.want(t, "open", "routed partially_filled 1")
			if n := one[int](t, f.ledgerFixture, compared); n == before {
				t.Error("the account wasn't compared after the fill")
			}
			f.wantBroker(t, 1, 1)
			_, err := f.gateway.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"}, ownerSessionID)
			noErr(t, "killing", err)
			f.run(t)
			f.wantBroker(t, 1, 0)
			f.want(t, "open", "routed committed 1")
			f.want(t, "later", "released cancelled 0")
		})
	}
}

// TestSettingsThatConflictHoldNoSaleAndNoCancel has the owner's sale and an agent's cancel
// go out while the settings conflict, and the order that waited once they are mended.
func TestSettingsThatConflictHoldNoSaleAndNoCancel(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.halted(t) // with buy-2 of fief-2 open
	f.routed(t, "fief-2", "later", execution.SideBuy, 1)
	noErr(t, "selling", f.sellAll(t))
	params := gatewayParams()
	params.Every = freshFor + time.Minute
	f.restart(t, params)
	noErr(t, "cancelling", f.gateway.Cancel(t.Context(), "fief-2", "buy-2", execution.EventCancel))
	f.run(t)
	f.run(t)
	f.want(t, "buy-2", "released cancelled 0")
	f.want(t, "later", "routed")
	if f.openSale() == "" {
		t.Error("the owner's sale isn't at the broker")
	}
	f.wantFief(t, "fief-2", fiefs.StateActive, "")
	f.restart(t, gatewayParams())
	f.run(t)
	f.want(t, "later", "routed working 0")
}
