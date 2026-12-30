package main

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/jurisdiction"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// The fees of a fief on an account without a trading connection, by the fee rule its owner set
// there (D-291).

// TestAFiefNeedsTheFeeRuleOfItsAccount checks that a fief on an account without a trading
// connection isn't approved before the owner set what its broker charges, if only to zero, in the
// lease's currency. What refuses it is a rule the owner reads of, and it changes nothing. A fief on a
// connected account needs none.
func TestAFiefNeedsTheFeeRuleOfItsAccount(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	store, err := joinedStore(f.pool)
	noErr(t, "the valuation store", err)
	byRule := f.fiefs.WithFeeRules(&ownersRules{store: store, home: zloty(t, "0").Currency()})
	set := func(rule jurisdiction.FeeRule) {
		t.Helper()
		noErr(t, "setting the rule", store.SaveFeeRule(t.Context(), manualAccount, &rule, nil))
	}
	usd, err := kernel.ParseCurrency("USD")
	noErr(t, "the currency", err)
	refused := func(s *fiefsapp.Fiefs, want error, by string) {
		t.Helper()
		got := s.Approve(t.Context(), "fief-1", terms(fiefs.ModeManual))
		if rule, denies := fiefsapp.RefusalOf(got); !errors.Is(got, want) || !denies || rule != (fiefsapp.Refusal{Rule: by}) {
			t.Errorf("approving = %v (%v), want %v by the rule %s", got, rule, want, by)
		}
		if got := f.get(t, "fief-1").Fief.State; got != fiefs.StateProposed {
			t.Fatalf("a refused fief is %s, want proposed", got)
		}
	}
	f.propose(t, "fief-1", "5000")
	refused(f.fiefs.WithFeeRules(nil), fiefsapp.ErrNoFeeRule, "fee_rule")
	refused(byRule, fiefsapp.ErrNoFeeRule, "fee_rule")
	set(jurisdiction.FeeRule{Minimum: kernel.NewMoney(kernel.NewDecimal(1, 0), usd)})
	refused(byRule, fiefsapp.ErrFeeRuleCurrency, "fee_rule_currency")
	f.sources.down = "fee rule"
	err = f.fiefs.Approve(t.Context(), "fief-1", terms(fiefs.ModeManual))
	if rule, _ := fiefsapp.RefusalOf(err); !errors.Is(err, fiefsapp.ErrFeeRuleUnknown) || rule != (fiefsapp.Refusal{Rule: "fee_rule", Reason: "unknown"}) {
		t.Errorf("approving while the rule can't be read = %v, want ErrFeeRuleUnknown, which leaves the request waiting", err)
	}
	set(jurisdiction.FeeRule{})
	noErr(t, "approving by a rule that charges nothing", byRule.Approve(t.Context(), "fief-1", terms(fiefs.ModeManual)))

	f.propose(t, "fief-2", "5000")
	noErr(t, "approving on a connected account", f.fiefs.WithFeeRules(nil).Approve(t.Context(), "fief-2", terms(fiefs.ModeAutotrade)))
}

// TestImportedFeeAboveTheOwnersRule fills an order placed by hand whose fee in the import is more
// than the rule explains, with the fief at the end of its lease: the fee is booked, the fief stays
// active past its lease and can't buy, and an item tells the owner to check the rule. It is the same
// while the rule can't be read. A fee that the rule explains is told of by nobody (D-291).
func TestImportedFeeAboveTheOwnersRule(t *testing.T) {
	t.Parallel()
	const item = "fees-past-rule " + string(manualAccount) + "/buy-1"
	five := jurisdiction.FeeRule{Minimum: zloty(t, "5")}
	for name, tt := range map[string]struct {
		rule  jurisdiction.FeeRule
		lease string
		down  string
		fee   string
		want  bool
	}{
		"above the minimum": {five, "1010", "", "9", true},
		"a grosz above":     {five, "1010", "", "5.01", true},
		"as the rule says":  {five, "1010", "", "5", false},
		// The agent expects a fee of 1 PLN.
		"set to zero":            {jurisdiction.FeeRule{}, "1001", "", "9", true},
		"the rule can't be read": {five, "1010", "fees", "9", true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newHandFixture(t)
			f.sources.schedule = &ownersFees{rule: tt.rule, home: zloty(t, "0").Currency()}
			f.open(t, "fief-2", tt.lease, fiefs.ModeManual)
			f.charged(t, tt.fee, tt.down)
			if !tt.want {
				f.wantAtItsLease(t, nil)
				noticesOf(t, f.ledgerFixture, nil, noTroubles{}, func() time.Time { return f.at }).wantOpen(t)
				return
			}
			f.wantAtItsLease(t, []fiefs.BreachRecord{{Kind: fiefs.BreachPastFeeRule, Fill: trade(t, "7")}})
			told := noticesOf(t, f.ledgerFixture, nil, noTroubles{}, func() time.Time { return f.at }).wantOpen(t, item)
			says(t, told, item, "correct the account's sale commission, minimum or currency conversion")
		})
	}
}

// charged has fief-2 buy 10 units by hand at its limit of 100 PLN, for which the import shows the
// fee, with the source down as the transaction is matched.
func (f *handFixture) charged(t *testing.T, fee, down string) {
	t.Helper()
	f.submit(t, "fief-2", "buy-1", execution.SideBuy, 10)
	f.mark(t, "buy-1")
	tx, err := ledger.NewBuy(imported(t, "7", 3), f.in, quantity(10), zloty(t, "1000"), zloty(t, fee))
	noErr(t, "the purchase", err)
	f.imported(t, tx)
	f.sources.down = down
	f.match(t)
	f.sources.down = ""
	f.want(t, "buy-1", "routed committed 10 at 100 fee "+fee)
}

// wantAtItsLease checks that fief-2 is active with the breaches, past its lease only if it has any,
// and can't buy.
func (f *handFixture) wantAtItsLease(t *testing.T, breaches []fiefs.BreachRecord) {
	t.Helper()
	got := f.get(t, "fief-2").Fief
	if got.State != fiefs.StateActive || !slices.Equal(got.Breaches, breaches) {
		t.Errorf("the fief is %s with %v, want active with %v", got.State, got.Breaches, breaches)
	}
	if over := got.Budget.Used().Amount().Cmp(got.Budget.Lease().Amount().Amount()) > 0; over != (len(breaches) > 0) || !got.Budget.Available().IsZero() {
		t.Errorf("it uses %s of %s with %s available", got.Budget.Used(), got.Budget.Lease().Amount(), got.Budget.Available())
	}
	out, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-2", "buy-2", execution.SideBuy, 1))
	if err != nil || out.State != execution.StateRejected {
		t.Errorf("another buy is %s, %v; want rejected", out.State, err)
	}
}
