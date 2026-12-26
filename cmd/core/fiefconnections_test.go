package main

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution/app/simbroker"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// namedAccounts are the accounts that fiefs name.
type namedAccounts map[fiefs.ID]ledger.AccountID

func (n namedAccounts) Account(_ context.Context, id fiefs.ID) (ledger.AccountID, fiefs.Mode, error) {
	account, ok := n[id]
	if !ok {
		return "", "", fiefsapp.ErrUnknownFief
	}
	return account, fiefs.ModeManual, nil
}

// TestFiefFees checks that a fief's fees are its own account's, and that one on an account
// without a trading connection, or on none yet, has no schedule (D-248).
func TestFiefFees(t *testing.T) {
	t.Parallel()
	connections := tradingConnections{
		{account: "agents-1", fees: simbroker.FlatFee{Amount: zloty(t, "1")}},
		{account: "agents-2", fees: simbroker.FlatFee{Amount: zloty(t, "2")}},
		{account: "agents-3"},
	}
	fees := &fiefFees{connections: connections, fiefs: namedAccounts{
		"one": "agents-1", "two": "agents-2", "unpriced": "agents-3", "manual": "owner-1", "proposed": "",
	}}
	for fief, want := range map[fiefs.ID]string{"one": "1", "two": "2", "unpriced": "", "manual": "", "proposed": "", "unknown": ""} {
		schedule, err := fees.Fees(t.Context(), fief)
		if want == "" {
			if err == nil || schedule != nil || errors.Is(err, errNoFees) == (fief == "unknown") {
				t.Errorf("Fees of %s = %v, %v; want none", fief, schedule, err)
			}
			continue
		}
		noErr(t, "the fees", err)
		if got, err := schedule.Fee(quantity(3), zloty(t, "100")); err != nil || !got.Equal(zloty(t, want)) {
			t.Errorf("fee of %s = %v, %v; want %s", fief, got, err, want)
		}
	}
	if got := connections.accounts(); !slices.Equal(got, []ledger.AccountID{"agents-1", "agents-2", "agents-3"}) {
		t.Errorf("accounts = %v", got)
	}
}
