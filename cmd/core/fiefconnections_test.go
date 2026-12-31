package main

import (
	"context"
	"errors"
	"slices"
	"testing"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/app/simbroker"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/jurisdiction"
	"github.com/arkadiuss/openfief/internal/kernel"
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

// ruleBook are the fee rules the owner set.
type ruleBook map[ledger.AccountID]jurisdiction.FeeRule

func (b ruleBook) FeeRule(_ context.Context, account ledger.AccountID) (jurisdiction.FeeRule, bool, error) {
	if account == "down" {
		return jurisdiction.FeeRule{}, false, errSourceDown
	}
	rule, set := b[account]
	return rule, set, nil
}

// inZloty are the owner's rules b of a core that reports in PLN.
func inZloty(t *testing.T, b ruleBook) *ownersRules {
	t.Helper()
	return &ownersRules{store: b, home: zloty(t, "0").Currency()}
}

// TestFeesByTheOwnersRule checks that a fief on an account without a trading connection has the
// fees of the rule the owner set there, if only to zero, that one never set gives none, and that
// what is short of a rule says it is the owner's: a fee it can't explain suspends nothing (D-291).
func TestFeesByTheOwnersRule(t *testing.T) {
	t.Parallel()
	minimum := jurisdiction.FeeRule{Rate: kernel.NewDecimal(38, -4), Minimum: zloty(t, "5"), ConversionRate: kernel.NewDecimal(1, -3)}
	fees := &fiefFees{rules: inZloty(t, ruleBook{"bank": minimum, "free": {}}), fiefs: namedAccounts{
		"minimum": "bank", "free": "free", "never": "unset", "unread": "down",
	}}
	for name, tt := range map[string]struct {
		fief        fiefs.ID
		price, want string
	}{
		"its minimum": {"minimum", "10", "5"},
		"its rate":    {"minimum", "1000", "11.40"},
		"nothing":     {"free", "1000", "0"},
		"not rounded": {"minimum", "1000.1", "11.40114"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			schedule, err := fees.Fees(t.Context(), tt.fief)
			noErr(t, "the fees", err)
			if rule, ok := schedule.(fiefs.OwnersRule); !ok || !rule.SetByOwner() {
				t.Error("the schedule doesn't say that the owner set it")
			}
			if got, err := schedule.Fee(quantity(3), zloty(t, tt.price)); err != nil || !got.Equal(zloty(t, tt.want)) {
				t.Errorf("the fee is %v, %v; want %s", got, err, tt.want)
			}
		})
	}
	for fief, why := range map[fiefs.ID]error{"never": fiefsapp.ErrNoFeeRule, "unread": errSourceDown} {
		if schedule, err := fees.Fees(t.Context(), fief); schedule != nil || !errors.Is(err, executionapp.ErrOwnersFees) || !errors.Is(err, why) {
			t.Errorf("Fees of %s = %v, %v; want ErrOwnersFees for %v", fief, schedule, err, why)
		}
	}
}

// TestFeesKnownInTheLeasesCurrency checks which rules a fief may be approved by: one that is set,
// whose minimum is in the lease's currency (D-291).
func TestFeesKnownInTheLeasesCurrency(t *testing.T) {
	t.Parallel()
	usd, err := kernel.ParseCurrency("USD")
	noErr(t, "the currency", err)
	rules := inZloty(t, ruleBook{"bank": {Minimum: zloty(t, "5")}, "rate": {Rate: kernel.NewDecimal(38, -4)}, "free": {}})
	for _, tt := range []struct {
		account ledger.AccountID
		in      kernel.Currency
		want    error
	}{
		{"bank", zloty(t, "0").Currency(), nil},
		{"bank", usd, fiefsapp.ErrFeeRuleCurrency},
		{"rate", usd, nil},
		{"free", usd, nil},
		{"unset", usd, fiefsapp.ErrNoFeeRule},
		{"down", usd, errSourceDown},
	} {
		if err := rules.FeesKnown(t.Context(), tt.account, tt.in); !errors.Is(err, tt.want) || (err == nil) != (tt.want == nil) {
			t.Errorf("FeesKnown on %s in %s = %v, want %v", tt.account, tt.in, err, tt.want)
		}
	}
}

// TestFiefFees checks that a fief's fees are its own account's, and that one on a connected account
// whose fees nothing tells, or on none yet, has no schedule (D-248).
func TestFiefFees(t *testing.T) {
	t.Parallel()
	connections := tradingConnections{
		{account: "agents-1", fees: simbroker.FlatFee{Amount: zloty(t, "1")}},
		{account: "agents-2", fees: simbroker.FlatFee{Amount: zloty(t, "2")}},
		{account: "agents-3"},
	}
	fees := &fiefFees{connections: connections, fiefs: namedAccounts{
		"one": "agents-1", "two": "agents-2", "unpriced": "agents-3", "proposed": "",
	}}
	for fief, want := range map[fiefs.ID]string{"one": "1", "two": "2", "unpriced": "", "proposed": "", "unknown": ""} {
		schedule, err := fees.Fees(t.Context(), fief)
		if want == "" {
			if err == nil || schedule != nil || errors.Is(err, errNoFees) == (fief == "unknown") || errors.Is(err, executionapp.ErrFiefUnread) != (fief == "unknown") {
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
