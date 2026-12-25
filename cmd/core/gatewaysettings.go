package main

import (
	"strings"
	"time"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
)

// The variables that set the four durations of the order gateway that are the install's
// (D-286), as Go durations, such as "90s".
const (
	gatewayCallTimeoutEnv  = "OPENFIEF_GATEWAY_CALL_TIMEOUT"
	gatewaySettleEnv       = "OPENFIEF_GATEWAY_SETTLE"
	gatewayCompareEveryEnv = "OPENFIEF_GATEWAY_COMPARE_EVERY"
	gatewayInFlightEnv     = "OPENFIEF_GATEWAY_IN_FLIGHT"
)

// gatewayParamsFromEnv returns the gateway's defaults, with the lag the broker's connection
// states and what the environment sets through getenv. Nothing calls it in the product yet.
//
// A bad value is no error, unlike a database timeout's (dbTimeoutsFromEnv): the Deployment
// ends the old core before the new one starts (strategy Recreate), so a core that refused to
// start would leave nobody to cancel the orders open at the broker. The gateway runs without
// taking or sending anything new instead (executionapp.GatewayParams.Fit).
func gatewayParamsFromEnv(getenv func(string) string, lag time.Duration) executionapp.GatewayParams {
	p := executionapp.DefaultGatewayParams(lag)
	p.Unread = map[executionapp.Setting]string{}
	for _, v := range []struct {
		env     string
		setting executionapp.Setting
		out     *time.Duration
	}{
		{gatewayCallTimeoutEnv, executionapp.SettingCallTimeout, &p.CallTimeout},
		{gatewaySettleEnv, executionapp.SettingSettle, &p.Settle},
		{gatewayCompareEveryEnv, executionapp.SettingEvery, &p.Every},
		{gatewayInFlightEnv, executionapp.SettingInFlight, &p.Patience.InFlight},
	} {
		text := strings.TrimSpace(getenv(v.env))
		if text == "" {
			continue
		}
		d, err := time.ParseDuration(text)
		if err != nil {
			p.Unread[v.setting] = text
			continue
		}
		*v.out = d
	}
	return p
}
