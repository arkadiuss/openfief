package main

import "testing"

// TestFiefChangesAreServedWithTheTrading starts a core with trading on and one with it off: with it the
// owner's changes of a fief and the clearing of a kill are asked for, and without it neither is.
func TestFiefChangesAreServedWithTheTrading(t *testing.T) {
	t.Parallel()
	for _, mode := range []tradingMode{tradingOff, tradingSimulated} {
		t.Run(string(mode), func(t *testing.T) {
			t.Parallel()
			dsn := emptyDatabase(t)
			c, _, _ := startCorePorts(t, dsn, nil, func(cfg *serveConfig) {
				cfg.Trading.Mode = mode
				cfg.offerApprovals()
				if mode == tradingOff {
					return
				}
				noErr(t, "the trading's pools", cfg.Trading.open(t.Context(), dsn))
				t.Cleanup(cfg.Trading.Pools.Close)
			})
			on := mode == tradingSimulated
			if got := c.trading != nil && c.trading.asking != nil; got != on {
				t.Errorf("the owner's changes are served: %t, want %t", got, on)
			}
			if got := c.kills.ClearingServed(); got != on {
				t.Errorf("clearing a kill is served: %t, want %t", got, on)
			}
		})
	}
}
