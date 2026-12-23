package execution_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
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
		return i.Approve(rulesNow(t), s)
	}
}

// waiting returns the state every rule allows an intent of 10 units of TESTA at
// 100 PLN in, when the intent, a buy or a sale, has waited for the owner in
// approve_each mode, and that intent: its own reservation takes all the lease has
// available, or all the units the fief holds, and it is among the agent's intents.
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
	s.Activity = &execution.Activity{Submitted: []execution.Submission{{Intent: i.ID, At: ruleNow().Add(-time.Minute)}}}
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
// waited for the owner (P-85): it routes while every rule still allows it, its own
// reservation and its own submission not counting against it, and is released,
// with no route, by a quote that moved, by the agent's later intents and by a
// state that can't be read, naming the rule each time. The first decision stays.
func TestApproveChecksTheRulesAgain(t *testing.T) {
	t.Parallel()
	submitted := func(s *execution.RuleState, id execution.IntentID, ago time.Duration) {
		s.Activity.Submitted = append(s.Activity.Submitted, execution.Submission{Intent: id, At: ruleNow().Add(-ago)})
	}
	tests := []struct {
		name   string
		side   execution.Side
		change func(s *execution.RuleState)
		denied []execution.RuleID
	}{
		{"nothing moved, a buy of all that is available", execution.SideBuy, nil, nil},
		{"nothing moved, a sale of all that is held", execution.SideSell, nil, nil},
		{"the limit's last intent", execution.SideBuy, func(s *execution.RuleState) { submitted(s, "intent-2", 0) }, nil},
		{"the agent sent the limit's number since", execution.SideBuy, func(s *execution.RuleState) { submitted(s, "intent-2", 0); submitted(s, "intent-3", 0) }, []execution.RuleID{execution.RuleRateLimit}},
		{"the quote moved past the band", execution.SideBuy, func(s *execution.RuleState) {
			s.Quotes[instrument(t)] = fiefs.Quote{Price: pln(t, "90"), CurrentTradingDay: true}
		}, []execution.RuleID{execution.RulePriceBand}},
		{"no quote and too many intents", execution.SideSell, func(s *execution.RuleState) {
			s.Quotes, s.Activity = map[ledger.Instrument]fiefs.Quote{}, nil
		}, []execution.RuleID{execution.RulePriceBand, execution.RuleRateLimit}},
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
			checkSecondDecision(t, i, &got, tt.denied)
			if _, open := s.Fief.Budget.Reservation("res-1"); !open {
				t.Error("the evaluation released the caller's reservation")
			}
			if _, _, err := s.Fief.Release(got.Decision.Reservation); err != nil {
				t.Errorf("releasing the intent's reservation: %v", err)
			}
		})
	}
}

// checkSecondDecision checks that got is before approved: routed under an allow
// of every rule, or released under a deny naming denied, the first decision kept.
func checkSecondDecision(t *testing.T, before, got *execution.Intent, denied []execution.RuleID) {
	t.Helper()
	state, route, outcome, rules := execution.StateRouted, execution.RouteBroker, execution.OutcomeAllow, allRules()
	if denied != nil {
		state, route, outcome, rules = execution.StateReleased, execution.Route(""), execution.OutcomeDeny, denied
	}
	if got.State != state || got.Route != route {
		t.Errorf("%s by %q; want %s by %q", got.State, got.Route, state, route)
	}
	if want := (execution.PolicyDecision{Outcome: outcome, Rules: rules, PolicyVersion: "policy-12"}); !reflect.DeepEqual(got.RoutingDecision, want) {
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
	checkSecondDecision(t, i, &got, []execution.RuleID{execution.RuleNoLeverage})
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
		if got, err := i.Approve(tt.policy, tt.state); !errors.Is(err, tt.want) || got.State != "" {
			t.Errorf("%s: %s, %v; want %v", name, got.State, err, tt.want)
		}
	}
}

// TestSecondCheckIsForApprovedIntentsAlone checks that an intent routed at once in
// autotrade, or placed by hand, routes with no second decision (P-85).
func TestSecondCheckIsForApprovedIntentsAlone(t *testing.T) {
	t.Parallel()
	for _, mode := range []fiefs.Mode{fiefs.ModeAutotrade, fiefs.ModeManual} {
		i, ok := intentInMode(t, mode, execution.StateRouted)
		if !ok || i.RoutingDecision.Outcome != "" {
			t.Errorf("%s: the second decision = %+v; want none", mode, i.RoutingDecision)
		}
	}
}
