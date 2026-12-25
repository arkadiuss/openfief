package main

import (
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// The account of a fief that trades is missing from the trading connections.

// loseAccount takes the account from the trading connections, and returns what puts it
// back.
func (f *gatewayFixture) loseAccount() func() {
	delete(f.brokers, gatewayAccount)
	return func() { f.brokers[gatewayAccount] = f.conn }
}

// TestMissingAccountTakesNoIntent refuses a new intent while the fief's account is
// missing, right after its last comparison and a day later, and takes it once the account
// is there and compared (D-248). A fief of another account trades on meanwhile.
func TestMissingAccountTakesNoIntent(t *testing.T) {
	t.Parallel()
	for name, mode := range map[string]fiefs.Mode{"autotrade": fiefs.ModeAutotrade, "approve each": fiefs.ModeApproveEach} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.secondAccount(t)
			f.open(t, "fief-0", "5000", fiefs.ModeAutotrade)
			f.open(t, "fief-1", "5000", mode)
			f.run(t)
			back := f.loseAccount()
			for _, wait := range []time.Duration{0, 24 * time.Hour} {
				f.clock.pass(wait)
				_, err := f.replica.ledger.Submit(t.Context(), f.submission(t, "fief-1", "buy-1", execution.SideBuy, 1))
				if !errors.Is(err, executionapp.ErrUnavailable) || !errors.Is(err, executionapp.ErrAccountMissing) {
					t.Errorf("submitting %v after the comparison: %v, want ErrUnavailable for the missing account", wait, err)
				}
			}
			f.run(t)
			f.submit(t, "fief-0", "buy-0", execution.SideBuy, 1)
			back()
			f.run(t)
			f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
		})
	}
}

// TestUntriedOrderEndsWithoutItsAccount ends the intent of an order that was never tried
// while the account is missing: by its agent, at its expiry and by a kill. It is released
// at once and never sent (D-283, D-287).
func TestUntriedOrderEndsWithoutItsAccount(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(*testing.T, *gatewayFixture) error{
		"withdrawn": func(t *testing.T, f *gatewayFixture) error {
			t.Helper()
			return f.gateway.Cancel(t.Context(), "fief-1", "buy-1", execution.EventCancel)
		},
		"expired": func(t *testing.T, f *gatewayFixture) error {
			t.Helper()
			return f.gateway.Cancel(t.Context(), "fief-1", "buy-1", execution.EventExpire)
		},
		"expired by a run": func(t *testing.T, f *gatewayFixture) error {
			t.Helper()
			f.clock.pass(10 * time.Minute)
			return f.gateway.Run(t.Context())
		},
		"killed": func(t *testing.T, f *gatewayFixture) error {
			t.Helper()
			_, err := f.killedAll(t)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.routedForFiveMinutes(t, false)
			back := f.loseAccount()
			noErr(t, "ending the intent", end(t, f))
			f.want(t, "buy-1", "released cancelled 0")
			if got := f.usage(t, "fief-1"); got != "0 0 0 0" {
				t.Errorf("the usage is %s, want nothing", got)
			}
			back()
			f.tryFor(t, time.Minute)
			f.wantBroker(t, 0, 0)
		})
	}
}

// TestUntriedOrderWaitsForItsAccount holds an order whose account is missing, says so at
// every run, and places it once when the account is back.
func TestUntriedOrderWaitsForItsAccount(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.routed(t, "fief-1", "buy-1", execution.SideBuy, 1)
	back := f.loseAccount()
	for range 3 {
		f.clock.pass(time.Minute)
		if err := f.gateway.Run(t.Context()); !errors.Is(err, executionapp.ErrAccountMissing) {
			t.Errorf("running: %v, want ErrAccountMissing", err)
		}
	}
	f.want(t, "buy-1", "routed")
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM execution.placement"); n != 0 {
		t.Errorf("%d attempts are stored, want none", n)
	}
	back()
	f.tryFor(t, time.Minute)
	f.wantBroker(t, 1, 1)
}

// TestWithdrawalIsKeptWhileItsAccountIsMissing withdraws an order that the broker has
// while the account is missing, with the ledger there and with it gone: the caller is told
// that it isn't done, nothing is released, and the order is cancelled once the account is
// back.
func TestWithdrawalIsKeptWhileItsAccountIsMissing(t *testing.T) {
	t.Parallel()
	for name, unread := range map[string]bool{"the ledger answers": false, "the ledger is gone": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.placed(t, "buy-1", execution.SideBuy, 10)
			back := f.loseAccount()
			if unread {
				f.exec(t, "ALTER TABLE execution.intent RENAME TO gone")
			}
			if err := f.gateway.Cancel(t.Context(), "fief-1", "buy-1", execution.EventCancel); err == nil {
				t.Error("the withdrawal says nothing of the missing account")
			}
			if unread {
				f.exec(t, "ALTER TABLE execution.gone RENAME TO intent")
			}
			f.tryFor(t, time.Minute)
			if got := f.usage(t, "fief-1"); got == "0 0 0 0" {
				t.Error("the reservation is released while the order may be open")
			}
			f.wantBroker(t, 1, 1)
			back()
			f.tryFor(t, time.Minute)
			f.wantBroker(t, 1, 0)
			f.want(t, "buy-1", "released cancelled 0")
		})
	}
}

// TestAgentWithdrawsFromAManualFief withdraws an intent that waits for the owner of a
// manual fief, whose account has no trading connection: it is released (D-283).
func TestAgentWithdrawsFromAManualFief(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeManual)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	f.want(t, "buy-1", "awaiting_approval")
	f.withdraw(t, "buy-1")
	f.want(t, "buy-1", "released")
	f.wantFree(t)
}

// TestDraftOnlyFiefSaysSoWithoutAConnection submits an intent to a draft_only fief whose
// account never had a trading connection, and while nothing else can be asked either: the
// answer is the mode, which waiting doesn't change, and no outage (D-269).
func TestDraftOnlyFiefSaysSoWithoutAConnection(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.on["fief-1"] = manualAccount
	f.open(t, "fief-1", "5000", fiefs.ModeDraftOnly)
	for _, down := range []string{"", "audit"} {
		f.sources.down = down
		_, err := f.replica.ledger.Submit(t.Context(), f.submission(t, "fief-1", "buy-1", execution.SideBuy, 1))
		if !errors.Is(err, fiefs.ErrDraftOnly) || errors.Is(err, executionapp.ErrUnavailable) {
			t.Errorf("submitting with %q down: %v, want ErrDraftOnly alone", down, err)
		}
	}
}

// TestSaleWaitsForItsAccount has the owner sell what a fief holds while its account is
// missing: no run attempts the order, so the owner can cancel the sale at once, and one
// they leave is sent exactly once when the account is back.
func TestSaleWaitsForItsAccount(t *testing.T) {
	t.Parallel()
	for name, cancel := range map[string]bool{"cancelled": true, "left": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.halted(t)
			f.run(t)
			noErr(t, "selling", f.sellAll(t))
			sale, before := f.saleID(t), f.conn.Placed()
			back := f.loseAccount()
			f.wantUntried(t, sale)
			if cancel {
				noErr(t, "cancelling the sale", f.gateway.CancelSale(t.Context(), openSaleOf("fief-1", sale), ownerSessionID))
				f.want(t, string(sale), "released cancelled 0")
			}
			back()
			f.tryFor(t, time.Minute)
			f.tryFor(t, time.Minute)
			want := 1
			if cancel {
				want = 0
			}
			if n := f.conn.Placed() - before; n != want {
				t.Errorf("the broker took %d orders of the sale, want %d", n, want)
			}
		})
	}
}

// wantUntried runs the gateway for three minutes while the account is missing, and checks
// that each run says so and that none stored an attempt at the intent's order.
func (f *gatewayFixture) wantUntried(t *testing.T, id execution.IntentID) {
	t.Helper()
	for range 3 {
		f.clock.pass(time.Minute)
		if err := f.gateway.Run(t.Context()); !errors.Is(err, executionapp.ErrAccountMissing) {
			t.Errorf("running: %v, want ErrAccountMissing", err)
		}
	}
	f.want(t, string(id), "routed")
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM execution.placement WHERE intent_id = '"+string(id)+"'"); n != 0 {
		t.Errorf("%d attempts at %s are stored, want none", n, id)
	}
}

// TestRoutedOrderOfAFiefMadeManualExpires has an account lose its trading connection for
// good while an order waits to be sent, and the owner make the fief manual: no run attempts
// the order, a run ends it at its expiry, and nothing is sent if the connection returns.
func TestRoutedOrderOfAFiefMadeManualExpires(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.routedForFiveMinutes(t, false)
	back := f.loseAccount()
	f.sources.accounts = []fiefs.SleeveAccount{{ID: gatewayAccount, Connection: fiefs.ConnectionNone}}
	_, err := f.replica.ledger.ChangeMode(t.Context(), "fief-1", fiefs.ModeManual, "")
	noErr(t, "making the fief manual", err)
	f.wantUntried(t, "buy-1")
	f.clock.pass(10 * time.Minute)
	f.run(t)
	f.want(t, "buy-1", "released cancelled 0")
	if got := f.usage(t, "fief-1"); got != "0 0 0 0" {
		t.Errorf("the usage is %s, want nothing", got)
	}
	back()
	f.tryFor(t, time.Minute)
	f.wantBroker(t, 0, 0)
}
