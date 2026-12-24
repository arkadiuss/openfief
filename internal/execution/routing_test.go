package execution_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// rulesNow returns the policy of ruleParams.
func rulesNow(t *testing.T) *execution.Policy {
	t.Helper()
	p, err := execution.NewPolicy("policy-12", ruleParams())
	if err != nil {
		t.Fatal(err)
	}
	return &p
}

// approveNow returns a function that takes the owner's approval of an intent of
// the fief f in a state every rule allows, with the intent's reservation open in
// f if f can hold one.
func approveNow(t *testing.T) func(*execution.Intent, *fiefs.Fief) (execution.Intent, error) {
	t.Helper()
	return func(i *execution.Intent, f *fiefs.Fief) (execution.Intent, error) {
		t.Helper()
		s := ruleState(t)
		s.Fief = f
		if f != nil {
			if _, open := f.Budget.Reservation("res-1"); !open {
				if reserved, err := f.Reserve("res-1", &fiefs.BuyReservation{Instrument: i.Instrument, Units: i.Quantity, Limit: i.Limit, Fee: pln(t, "1")}, flatFee{}); err == nil {
					s.Fief = &reserved
				}
			}
		}
		got, err := i.Approve(rulesNow(t), s)
		return got.Intent, wrap("approving", err)
	}
}

// waiting returns the state every rule allows an intent of 10 units of TESTA at
// 100 PLN in, when the intent, a buy or a sale, has waited for the owner in
// approve_each mode, and that intent: its own reservation takes all the lease has
// available, or all the units the fief holds.
func waiting(t *testing.T, side execution.Side) (*execution.Intent, *execution.RuleState) {
	t.Helper()
	r := request(t)
	r.Side = side
	f := fiefWith(t, fiefs.ModeApproveEach)
	if side == execution.SideBuy {
		r.Quantity = units(49)
	} else {
		active, err := holding(t, fiefs.ModeApproveEach).Reapprove("passkey-2", fiefs.ConnectionTrading, &fiefs.Valuation{Peak: pln(t, "5000"), Value: pln(t, "5000")}, nil)
		if err != nil {
			t.Fatal(err)
		}
		f = &active
	}
	i, err := execution.Submit(r, f)
	if err != nil {
		t.Fatal(err)
	}
	reserved := reserveFor(t, f, &i)
	d := reservedDecision(t)
	if i, err = i.Reserve(&d, &reserved); err != nil {
		t.Fatal(err)
	}
	if i, err = i.AwaitApproval(&reserved); err != nil {
		t.Fatal(err)
	}
	s := ruleState(t)
	s.Fief = &reserved
	return &i, s
}

// reserveFor returns f with i reserved under res-1.
func reserveFor(t *testing.T, f *fiefs.Fief, i *execution.Intent) fiefs.Fief {
	t.Helper()
	var reserved fiefs.Fief
	if i.Side == execution.SideSell {
		sale, err := i.ToReserveSale(pln(t, "1"))
		if err != nil {
			t.Fatal(err)
		}
		if reserved, err = f.ReserveSale("res-1", &sale, flatFee{}); err != nil {
			t.Fatal(err)
		}
		return reserved
	}
	buy, err := i.ToReserve(pln(t, "1"))
	if err != nil {
		t.Fatal(err)
	}
	if reserved, err = f.Reserve("res-1", &buy, flatFee{}); err != nil {
		t.Fatal(err)
	}
	return reserved
}

// TestApproveChecksTheRulesAgain checks the second evaluation of an intent that
// waited for the owner (D-277): it routes while every rule still allows it, its own
// reservation not counting against it, nor any number of intents the agent sent
// since, and is released, with no route, when a rule denies it now, whatever data
// another lacks. The first decision stays.
func TestApproveChecksTheRulesAgain(t *testing.T) {
	t.Parallel()
	moved := func(s *execution.RuleState) {
		s.Quotes[instrument(t)] = fiefs.Quote{Price: pln(t, "90"), Basis: fiefs.QuoteSession}
	}
	tests := []struct {
		name   string
		side   execution.Side
		change func(s *execution.RuleState)
		denied []execution.RuleID
	}{
		{"nothing moved, a buy of all that is available", execution.SideBuy, nil, nil},
		{"nothing moved, a sale of all that is held", execution.SideSell, nil, nil},
		{"past the rate limit since", execution.SideBuy, func(s *execution.RuleState) { s.Activity = ago(0, 0, 0) }, nil},
		{"the agent's intents not read", execution.SideBuy, func(s *execution.RuleState) { s.Activity, s.Now = nil, time.Time{} }, nil},
		{"the quote moved past the band", execution.SideBuy, moved, []execution.RuleID{execution.RulePriceBand}},
		{"the last close, the session without a quote", execution.SideBuy, func(s *execution.RuleState) {
			s.Quotes[instrument(t)] = lastClose(t, fiefs.QuoteLastCloseInSession, 1)
		}, nil},
		{"a price six trading days old, and a turnover of fewer than 20 days", execution.SideBuy, func(s *execution.RuleState) {
			s.Quotes[instrument(t)] = lastClose(t, fiefs.QuoteLastCloseInSession, 6)
			s.Turnovers[instrument(t)] = execution.Turnover{}
		}, []execution.RuleID{execution.RuleMinimumLiquidity}},
		{"the quote moved, and no turnover", execution.SideSell, func(s *execution.RuleState) {
			moved(s)
			s.Turnovers = nil
		}, []execution.RuleID{execution.RulePriceBand}},
		{"a turnover of fewer than 20 days", execution.SideBuy, func(s *execution.RuleState) {
			s.Turnovers[instrument(t)] = execution.Turnover{}
		}, []execution.RuleID{execution.RuleMinimumLiquidity}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			i, s := waiting(t, tt.side)
			if tt.change != nil {
				tt.change(s)
			}
			got, err := i.Approve(rulesNow(t), s)
			if err != nil {
				t.Fatal(err)
			}
			checkSecondDecision(t, i, s, &got, tt.denied)
			if _, open := s.Fief.Budget.Reservation("res-1"); !open {
				t.Error("the evaluation released the caller's reservation")
			}
			if _, _, err := s.Fief.Release(got.Intent.Decision.Reservation); err != nil {
				t.Errorf("releasing the intent's reservation: %v", err)
			}
		})
	}
}

// TestApproveWithMissingData checks that an approval isn't taken while a rule can't
// be checked for want of data (D-277): the result says which rule lacks what, the
// intent keeps waiting as it was, and the same approval given again once the data
// is back routes it.
func TestApproveWithMissingData(t *testing.T) {
	t.Parallel()
	quote := execution.Missing{Rule: execution.RulePriceBand, Data: execution.DataQuote}
	tooOld := execution.Missing{Rule: execution.RulePriceBand, Data: execution.DataQuoteTooOld, AgeTradingDays: 6}
	turnover := execution.Missing{Rule: execution.RuleMinimumLiquidity, Data: execution.DataTurnover}
	tests := map[string]struct {
		change func(s *execution.RuleState)
		want   []execution.Missing
	}{
		"no quote": {func(s *execution.RuleState) { s.Quotes = nil }, []execution.Missing{quote}},
		"a quote in another currency": {func(s *execution.RuleState) {
			s.Quotes[instrument(t)] = fiefs.Quote{Price: inUSD(t, "100"), Basis: fiefs.QuoteSession}
		}, []execution.Missing{quote}},
		"a price six trading days old": {func(s *execution.RuleState) {
			s.Quotes[instrument(t)] = lastClose(t, fiefs.QuoteLastClose, 6)
		}, []execution.Missing{tooOld}},
		"a price six trading days old and no turnover": {func(s *execution.RuleState) {
			s.Quotes[instrument(t)] = lastClose(t, fiefs.QuoteLastCloseInSession, 6)
			s.Turnovers = nil
		}, []execution.Missing{tooOld, turnover}},
		"no turnover": {func(s *execution.RuleState) { s.Turnovers = nil }, []execution.Missing{turnover}},
		"neither":     {func(s *execution.RuleState) { s.Quotes, s.Turnovers = nil, nil }, []execution.Missing{quote, turnover}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			i, s := waiting(t, execution.SideBuy)
			complete := ruleState(t)
			complete.Fief = s.Fief
			tt.change(s)
			got, err := i.Approve(rulesNow(t), s)
			if err != nil || got.Outcome != execution.ApprovalNotTaken || !slices.Equal(got.Missing, tt.want) {
				t.Fatalf("Approve = %s lacking %v, %v; want it not taken, lacking %v", got.Outcome, got.Missing, err, tt.want)
			}
			if !reflect.DeepEqual(&got.Intent, i) || got.Intent.State != execution.StateAwaitingApproval {
				t.Errorf("the intent = %+v; want it as it was", got.Intent)
			}
			again, err := got.Intent.Approve(rulesNow(t), complete)
			if err != nil {
				t.Fatal(err)
			}
			checkSecondDecision(t, i, complete, &again, nil)
		})
	}
}

// rulesAgain are the rules checked when the owner approves an intent.
func rulesAgain() []execution.RuleID {
	return slices.DeleteFunc(allRules(), func(id execution.RuleID) bool { return id == execution.RuleRateLimit })
}

// checkSecondDecision checks what approving before did: routed under an allow of
// every rule but the rate limit, or released under a deny naming denied, the first
// decision kept, and the band's quote that of now.
func checkSecondDecision(t *testing.T, before *execution.Intent, now *execution.RuleState, result *execution.ApprovalResult, denied []execution.RuleID) {
	t.Helper()
	got := &result.Intent
	want := execution.PolicyDecision{Outcome: execution.OutcomeAllow, Rules: rulesAgain(), PolicyVersion: "policy-12", BandQuote: now.Quotes[before.Instrument]}
	came, state, route := execution.ApprovalRouted, execution.StateRouted, execution.RouteBroker
	if denied != nil {
		want.Outcome, want.Rules = execution.OutcomeDeny, denied
		came, state, route = execution.ApprovalDenied, execution.StateReleased, ""
	}
	if result.Outcome != came || result.Missing != nil || got.State != state || got.Route != route {
		t.Errorf("%s, lacking %v, %s by %q; want %s, %s by %q", result.Outcome, result.Missing, got.State, got.Route, came, state, route)
	}
	if !reflect.DeepEqual(got.RoutingDecision, want) {
		t.Errorf("the second decision = %+v; want %+v", got.RoutingDecision, want)
	}
	if !reflect.DeepEqual(got.Decision, before.Decision) || before.RoutingDecision.Outcome != "" {
		t.Errorf("the first decision = %+v; want %+v and no second one on the intent approved", got.Decision, before.Decision)
	}
}

// TestApproveCountsOtherReservations checks that only the intent's own reservation
// is left out of the lease check: another's money isn't available to it.
func TestApproveCountsOtherReservations(t *testing.T) {
	t.Parallel()
	i, s := waiting(t, execution.SideBuy)
	freed, _, err := s.Fief.Release("res-1")
	if err != nil {
		t.Fatal(err)
	}
	for id, n := range map[fiefs.ReservationID]int64{"res-1": 5, "res-2": 30} {
		if freed, err = freed.Reserve(id, &fiefs.BuyReservation{Instrument: i.Instrument, Units: units(n), Limit: i.Limit, Fee: pln(t, "1")}, flatFee{}); err != nil {
			t.Fatal(err)
		}
	}
	s.Fief = &freed
	got, err := i.Approve(rulesNow(t), s)
	if err != nil {
		t.Fatal(err)
	}
	checkSecondDecision(t, i, s, &got, []execution.RuleID{execution.RuleNoLeverage})
}

// TestApproveFailsClosed checks that an evaluation that can't be made routes
// nothing and releases nothing: it is an error, and the owner decides again.
func TestApproveFailsClosed(t *testing.T) {
	t.Parallel()
	i, s := waiting(t, execution.SideBuy)
	freed, _, err := s.Fief.Release("res-1")
	if err != nil {
		t.Fatal(err)
	}
	unreserved := *s
	unreserved.Fief = &freed
	for name, tt := range map[string]struct {
		policy *execution.Policy
		state  *execution.RuleState
		want   error
	}{
		"no policy":             {nil, s, execution.ErrInvalidDecision},
		"a policy with no rule": {&execution.Policy{Version: "policy-12"}, s, execution.ErrInvalidDecision},
		"no state":              {rulesNow(t), nil, execution.ErrInvalidDecision},
		"no fief":               {rulesNow(t), &execution.RuleState{}, execution.ErrWrongFief},
		"its reservation gone":  {rulesNow(t), &unreserved, fiefs.ErrNoReservation},
	} {
		if got, err := i.Approve(tt.policy, tt.state); !errors.Is(err, tt.want) || got.Outcome != "" {
			t.Errorf("%s: %q, %v; want %v", name, got.Outcome, err, tt.want)
		}
	}
}

// TestSecondCheckIsForApprovedIntentsAlone checks that an intent routed at once in
// autotrade, or placed by hand, routes with no second decision (D-277).
func TestSecondCheckIsForApprovedIntentsAlone(t *testing.T) {
	t.Parallel()
	for _, mode := range []fiefs.Mode{fiefs.ModeAutotrade, fiefs.ModeManual} {
		i, ok := intentInMode(t, mode, execution.StateRouted)
		if !ok || i.RoutingDecision.Outcome != "" {
			t.Errorf("%s: the second decision = %+v; want none", mode, i.RoutingDecision)
		}
	}
}
