package main

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/plugins/agent-scripted/script"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

// refusalsNow is when the scripted agent of these tests is awake.
func refusalsNow() time.Time { return time.Date(2026, 3, 2, 17, 0, 0, 0, time.UTC) }

// refusalsWorld is a fief of the scripted agent, as the rules see it.
type refusalsWorld struct {
	thick, thin, unlisted ledger.Instrument
	spec                  fiefs.RuleSpec
}

// newRefusalsWorld returns a fief that may buy a much and a little traded instrument of
// the demo's, and not a third.
func newRefusalsWorld(t *testing.T) *refusalsWorld {
	t.Helper()
	all, err := demo.Instruments()
	if err != nil {
		t.Fatal(err)
	}
	var in []ledger.Instrument
	for i := range all {
		if all[i].Currency.String() == "PLN" {
			in = append(in, all[i].Instrument)
		}
	}
	if len(in) < 3 {
		t.Fatalf("the demo has %d instruments in PLN, want 3", len(in))
	}
	return &refusalsWorld{
		thick: in[0], thin: in[1], unlisted: in[2],
		spec: fiefs.RuleSpec{
			Instruments: in[:2], Sides: []fiefs.Side{fiefs.SideBuy, fiefs.SideSell}, MaxNotional: zloty(t, "1000"),
			Expires: refusalsNow().AddDate(1, 0, 0), BandPercent: decimal(t, "5"), MaxIntents: 8, Window: time.Hour,
			MinTurnover: zloty(t, "10000"),
		},
	}
}

// refusalsPrice is the last close of each of the three.
const refusalsPrice = "60.00"

// intents returns what the script sends in the fief, told as the core tells an agent.
func (w *refusalsWorld) intents(t *testing.T) []*openfief.NewIntent {
	t.Helper()
	named := func(in ledger.Instrument) *agentv1.Instrument {
		return &agentv1.Instrument{Isin: in.ISIN.String(), Symbol: in.Symbol}
	}
	pln := func(amount string) *agentv1.Money { return &agentv1.Money{Amount: amount, Currency: "PLN"} }
	sides := map[fiefs.Side]agentv1.Side{fiefs.SideBuy: agentv1.Side_SIDE_BUY, fiefs.SideSell: agentv1.Side_SIDE_SELL}
	view := &script.View{
		WakeID: "wake-1", At: refusalsNow(), Due: true, ThesisVersion: 1,
		Fief: &agentv1.Fief{
			Lease: pln("5000"), Available: pln("5000"),
			Limits: &agentv1.FiefLimits{
				MaxBuy: pln(w.spec.MaxNotional.Amount().String()), ExpiresAt: timestamppb.New(w.spec.Expires),
				PriceBandPercent: w.spec.BandPercent.String(),
				RateLimit:        &agentv1.RateLimit{MaxIntents: int32(w.spec.MaxIntents)}, //nolint:gosec // a small number of the test's
			},
		},
	}
	for _, s := range w.spec.Sides {
		view.Fief.Limits.Sides = append(view.Fief.Limits.Sides, sides[s])
	}
	for _, in := range w.spec.Instruments {
		view.Fief.Instruments = append(view.Fief.Instruments, named(in))
		view.Series = append(view.Series, script.Series{
			Instrument: named(in), Closes: []*agentv1.DailyPrice{{Date: "2026-03-02", Close: pln(refusalsPrice)}},
		})
	}
	plan, err := script.Decide(&script.Config{
		Script: script.Refusals, LowTurnoverISIN: w.thin.ISIN.String(),
		Unlisted: &script.Unlisted{Instrument: named(w.unlisted), LimitPrice: refusalsPrice},
	}, view)
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	return plan.Intents
}

// state is what the rules read, with nothing sent yet: each instrument at its price, and
// the thin one with a hundredth of the others' turnover.
func (w *refusalsWorld) state(t *testing.T) *execution.RuleState {
	t.Helper()
	s := &execution.RuleState{
		Fief: activeFiefOf(t, "5000"), Now: refusalsNow(), Activity: &execution.Activity{},
		Quotes: map[ledger.Instrument]fiefs.Quote{}, Turnovers: map[ledger.Instrument]execution.Turnover{},
	}
	first, err := kernel.ParseDate("2026-01-05")
	if err != nil {
		t.Fatal(err)
	}
	for in, volume := range map[ledger.Instrument]int64{w.thick: 10_000, w.thin: 100, w.unlisted: 10_000} {
		s.Quotes[in] = fiefs.Quote{Price: zloty(t, refusalsPrice), Basis: fiefs.QuoteSession}
		days := make([]execution.TradingDay, 0, 20)
		for n := range 20 {
			days = append(days, execution.TradingDay{
				Date: first.AddDays(n), Volume: kernel.NewQuantity(kernel.NewDecimal(volume, 0)), Close: zloty(t, refusalsPrice),
			})
		}
		s.Turnovers[in] = execution.Turnover{Days: days}
	}
	return s
}

// activeFiefOf returns an active fief in autotrade with the lease.
func activeFiefOf(t *testing.T, lease string) *fiefs.Fief {
	t.Helper()
	l, err := fiefs.NewLease(zloty(t, lease))
	if err != nil {
		t.Fatal(err)
	}
	f, err := fiefs.Propose("fief-1", l)
	if err != nil {
		t.Fatal(err)
	}
	f, err = f.Approve(&fiefs.Terms{
		Approval: "passkey-0", Thesis: fiefs.ThesisVersion{Number: 1, SHA256: strings.Repeat("0a", 32)}, Account: demo.AgentsAccount,
		Connection: fiefs.ConnectionTrading, Mode: fiefs.ModeAutotrade, DrawdownLimit: kernel.NewDecimal(50, 0),
	})
	if err != nil {
		t.Fatal(err)
	}
	if f, err = f.Activate(); err != nil {
		t.Fatal(err)
	}
	return &f
}

// denials sends the intents one after another to the rules the core checks and returns,
// for each, its name in the script and the rules that denied it.
func (w *refusalsWorld) denials(t *testing.T) []string {
	t.Helper()
	rules, err := fiefs.NewRuleSet(&w.spec, zloty(t, "1").Currency())
	if err != nil {
		t.Fatal(err)
	}
	policy, err := execution.NewFiefPolicy(execution.PolicyVersion(1), execution.ParamsOf(&rules))
	if err != nil {
		t.Fatal(err)
	}
	s := w.state(t)
	intents := w.intents(t)
	out := make([]string, 0, len(intents))
	for _, in := range intents {
		i := &execution.Intent{Request: requestOf(t, in), State: execution.StateSubmitted}
		s.Activity.Submitted = append(s.Activity.Submitted, execution.Submission{Intent: i.ID, At: s.Now})
		d, err := policy.Evaluate(i, s)
		if err != nil {
			t.Fatalf("Evaluate: %v", err)
		}
		said := make([]string, 0, len(d.Rules))
		for _, r := range d.Rules {
			said = append(said, string(r))
		}
		if d.Outcome != execution.OutcomeDeny {
			said = []string{"allowed"}
		}
		out = append(out, strings.SplitN(in.ID, "-", 3)[2]+": "+strings.Join(said, " "))
	}
	return out
}

// requestOf reads an agent's intent as the core does.
func requestOf(t *testing.T, in *openfief.NewIntent) execution.Request {
	t.Helper()
	isin, err := ledger.ParseISIN(in.Instrument.GetIsin())
	if err != nil {
		t.Fatal(err)
	}
	quantity, err := kernel.ParseQuantity(in.Quantity)
	if err != nil {
		t.Fatal(err)
	}
	r := execution.Request{
		ID: execution.IntentID(in.ID), Fief: "fief-1", Instrument: ledger.Instrument{ISIN: isin, Symbol: in.Instrument.GetSymbol()},
		Side:     map[agentv1.Side]execution.Side{agentv1.Side_SIDE_BUY: execution.SideBuy, agentv1.Side_SIDE_SELL: execution.SideSell}[in.Side],
		Quantity: quantity, Limit: zloty(t, in.LimitPrice.GetAmount()), ThesisVersion: int(in.ThesisVersion),
	}
	if err := r.CheckSent(); err != nil {
		t.Fatalf("CheckSent: %v", err)
	}
	return r
}

// TestEachRefusalIsOfOneRule checks the scripted agent's refusals against the rules a
// fief has (D-233, second criterion): each intent is denied by the rule it is named
// after and by no other, whatever else the rules look at.
func TestEachRefusalIsOfOneRule(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		change func(s *fiefs.RuleSpec)
		want   []string
	}{
		"a fief that trades both ways": {func(*fiefs.RuleSpec) {}, []string{
			"allow-list: instrument.allow-list",
			"no-leverage: no-leverage",
			"max-notional: scope.max-notional",
			"price-band: price-band",
			"minimum-liquidity: minimum-liquidity",
			"filler-1: price-band",
			"filler-2: price-band",
			"filler-3: price-band",
			"rate-limit: rate-limit",
		}},
		"a fief that only sells": {func(s *fiefs.RuleSpec) { s.Sides = []fiefs.Side{fiefs.SideSell} }, []string{"side: scope.side"}},
		"a scope that has ended": {func(s *fiefs.RuleSpec) { s.Expires = refusalsNow() }, []string{"expiry: scope.expiry"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newRefusalsWorld(t)
			tt.change(&w.spec)
			if diff := cmp.Diff(tt.want, w.denials(t)); diff != "" {
				t.Errorf("what denied each intent (-want +got):\n%s", diff)
			}
		})
	}
}
