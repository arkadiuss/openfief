package execution_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ruleNow is the time the rules are evaluated at.
func ruleNow() time.Time { return time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC) }

// ago returns an intent of the agent's submitted each of ds before ruleNow.
func ago(ds ...time.Duration) *execution.Activity {
	a := &execution.Activity{}
	for n, d := range ds {
		a.Submitted = append(a.Submitted, execution.Submission{Intent: execution.IntentID(fmt.Sprintf("other-%d", n)), At: ruleNow().Add(-d)})
	}
	return a
}

// inUSD returns amount in USD.
func inUSD(t *testing.T, amount string) kernel.Money {
	t.Helper()
	c, err := kernel.ParseCurrency("USD")
	if err != nil {
		t.Fatal(err)
	}
	m, err := kernel.ParseMoney(amount, c)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// ruleParams are parameters of every built-in rule that allow ruleState's
// intent, a buy of 10 units of TESTA at 100 PLN.
func ruleParams() map[execution.RuleID]execution.RuleParams {
	return map[execution.RuleID]execution.RuleParams{
		execution.RuleAllowList:        {execution.ParamInstruments: "PLTEST000010/TESTA"},
		execution.RulePriceBand:        {execution.ParamWidthPercent: "5"},
		execution.RuleRateLimit:        {execution.ParamMaxIntents: "2", execution.ParamWindow: "1h"},
		execution.RuleMinimumLiquidity: {execution.ParamMinTurnover: "50000", execution.ParamCurrency: "PLN"},
	}
}

// ruleState is a state every built-in rule allows a buy of 10 units of TESTA
// at 100 PLN in: a fief with its 5,000 PLN lease unused, a quote of 100 PLN, a
// turnover of 50,000 PLN and no earlier intent.
func ruleState(t *testing.T) *execution.RuleState {
	t.Helper()
	return &execution.RuleState{
		Fief:      activeFief(t),
		Now:       ruleNow(),
		Quotes:    map[ledger.Instrument]fiefs.Quote{instrument(t): {Price: pln(t, "100"), Basis: fiefs.QuoteSession}},
		Turnovers: map[ledger.Instrument]execution.Turnover{instrument(t): traded(t, "50000")},
		Activity:  &execution.Activity{},
	}
}

// buying is a submitted buy of request's units and instrument.
func buying(t *testing.T) *execution.Intent {
	t.Helper()
	return &execution.Intent{Request: *request(t), State: execution.StateSubmitted}
}

// ruleCase is an intent and a state, each changed from one every rule allows,
// and whether the rule still allows it.
type ruleCase struct {
	name   string
	params execution.RuleParams
	change func(i *execution.Intent, s *execution.RuleState)
	allow  bool
}

// policyOf returns a policy of the built-in rule id alone, with params.
func policyOf(id execution.RuleID, params execution.RuleParams) *execution.Policy {
	rules := slices.DeleteFunc(execution.BuiltInRules(), func(r execution.Rule) bool { return r.ID() != id })
	return &execution.Policy{Version: "policy-1", Rules: rules, Params: map[execution.RuleID]execution.RuleParams{id: params}}
}

// checkRule evaluates a policy of the built-in rule id alone on each case, with the
// parameters of ruleParams where a case has none of its own.
func checkRule(t *testing.T, id execution.RuleID, tests []ruleCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			params, i, s := tt.params, buying(t), ruleState(t)
			if params == nil {
				params = ruleParams()[id]
			}
			if tt.change != nil {
				tt.change(i, s)
			}
			want := execution.OutcomeDeny
			if tt.allow {
				want = execution.OutcomeAllow
			}
			if got, err := policyOf(id, params).Evaluate(i, s); err != nil || got.Outcome != want || !slices.Equal(got.Rules, []execution.RuleID{id}) {
				t.Fatalf("Evaluate = %+v, %v; want %s", got, err, want)
			}
		})
	}
}

// sell makes i a sale.
func sell(i *execution.Intent, _ *execution.RuleState) { i.Side = execution.SideSell }

// TestAllowListRule checks that only a listed instrument may be bought, its ISIN and its
// symbol both, and that the list is nothing to a sale.
func TestAllowListRule(t *testing.T) {
	t.Parallel()
	checkRule(t, execution.RuleAllowList, []ruleCase{
		{"the only one listed", nil, nil, true},
		{"one of two listed", execution.RuleParams{execution.ParamInstruments: "US0378331005/OTHER, PLTEST000010/TESTA"}, nil, true},
		{"another is listed", execution.RuleParams{execution.ParamInstruments: "US0378331005/OTHER"}, nil, false},
		{"a sale of one that isn't", execution.RuleParams{execution.ParamInstruments: "US0378331005/OTHER"}, sell, true},
		{"another symbol of a listed ISIN", nil, func(i *execution.Intent, _ *execution.RuleState) { i.Instrument.Symbol = "TESTX" }, false},
		{"no instrument", nil, func(i *execution.Intent, _ *execution.RuleState) { i.Instrument = ledger.Instrument{} }, false},
	})
}

// TestLimitOnlyRule checks that an intent with no limit price is denied.
func TestLimitOnlyRule(t *testing.T) {
	t.Parallel()
	limit := func(amount string) func(*execution.Intent, *execution.RuleState) {
		return func(i *execution.Intent, _ *execution.RuleState) { i.Limit = pln(t, amount) }
	}
	checkRule(t, execution.RuleLimitOnly, []ruleCase{
		{"a limit", nil, nil, true},
		{"the smallest limit", nil, limit("0.0001"), true},
		{"no limit", nil, func(i *execution.Intent, _ *execution.RuleState) { i.Limit = kernel.Money{} }, false},
		{"a zero limit", nil, limit("0"), false},
		{"a negative limit", nil, limit("-1"), false},
		{"a limit in no currency", nil, func(i *execution.Intent, _ *execution.RuleState) {
			i.Limit = kernel.NewMoney(kernel.NewDecimal(1, 0), kernel.Currency{})
		}, false},
	})
}

// lastClose returns a last close of 100 PLN.
func lastClose(t *testing.T, basis fiefs.QuoteBasis, age int) fiefs.Quote {
	t.Helper()
	return fiefs.Quote{Price: pln(t, "100"), Basis: basis, AgeTradingDays: age}
}

// TestDecisionRecordsTheBandQuote checks that every decision the price band had a
// part in says which price it used, what it was and how old, allowed or denied, and
// that one with no quote, or no price band, names none (D-278).
func TestDecisionRecordsTheBandQuote(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		quote   fiefs.Quote
		limit   string
		rule    execution.RuleID
		outcome execution.Outcome
		want    fiefs.Quote
	}{
		"allowed from the open session":       {lastClose(t, fiefs.QuoteSession, 0), "100", execution.RulePriceBand, execution.OutcomeAllow, lastClose(t, fiefs.QuoteSession, 0)},
		"allowed from the last close":         {lastClose(t, fiefs.QuoteLastClose, 0), "100", execution.RulePriceBand, execution.OutcomeAllow, lastClose(t, fiefs.QuoteLastClose, 0)},
		"allowed in a session without quotes": {lastClose(t, fiefs.QuoteLastCloseInSession, 2), "100", execution.RulePriceBand, execution.OutcomeAllow, lastClose(t, fiefs.QuoteLastCloseInSession, 2)},
		"denied past the band":                {lastClose(t, fiefs.QuoteLastClose, 1), "200", execution.RulePriceBand, execution.OutcomeDeny, lastClose(t, fiefs.QuoteLastClose, 1)},
		"denied for the price's age":          {lastClose(t, fiefs.QuoteLastCloseInSession, 6), "100", execution.RulePriceBand, execution.OutcomeDeny, lastClose(t, fiefs.QuoteLastCloseInSession, 6)},
		"denied without a quote":              {fiefs.Quote{}, "100", execution.RulePriceBand, execution.OutcomeDeny, fiefs.Quote{}},
		"no price band":                       {lastClose(t, fiefs.QuoteSession, 0), "100", execution.RuleLimitOnly, execution.OutcomeAllow, fiefs.Quote{}},
	} {
		i, s := buying(t), ruleState(t)
		i.Limit, s.Quotes[i.Instrument] = pln(t, tt.limit), tt.quote
		got, err := policyOf(tt.rule, ruleParams()[tt.rule]).Evaluate(i, s)
		if err != nil || got.Outcome != tt.outcome || !reflect.DeepEqual(got.BandQuote, tt.want) {
			t.Errorf("%s: %s from %+v, %v; want %s from %+v", name, got.Outcome, got.BandQuote, err, tt.outcome, tt.want)
		}
	}
}

// TestPriceBandRule checks the band at, just inside and just past both edges,
// and that it measures from the last close up to five trading days old and denies
// with an older price or none (D-243, D-278).
func TestPriceBandRule(t *testing.T) {
	t.Parallel()
	limit := func(amount string) func(*execution.Intent, *execution.RuleState) {
		return func(i *execution.Intent, _ *execution.RuleState) { i.Limit = pln(t, amount) }
	}
	quoted := func(q fiefs.Quote) func(*execution.Intent, *execution.RuleState) {
		return func(i *execution.Intent, s *execution.RuleState) { s.Quotes[i.Instrument] = q }
	}
	third := execution.RuleParams{execution.ParamWidthPercent: "3.3"}
	checkRule(t, execution.RulePriceBand, []ruleCase{
		{"at the quote", nil, nil, true},
		{"at the upper edge", nil, limit("105"), true},
		{"past the upper edge", nil, limit("105.0001"), false},
		{"at the lower edge", nil, limit("95"), true},
		{"past the lower edge", nil, limit("94.9999"), false},
		{"a sale past the lower edge", nil, func(i *execution.Intent, s *execution.RuleState) { sell(i, s); limit("94.9999")(i, s) }, false},
		{"a sale past the upper edge", nil, func(i *execution.Intent, s *execution.RuleState) { sell(i, s); limit("105.0001")(i, s) }, false},
		{"at the edge of a fractional width", third, limit("103.3"), true},
		{"past the edge of a fractional width", third, limit("103.30000001"), false},
		{"no quote", nil, func(_ *execution.Intent, s *execution.RuleState) { s.Quotes = nil }, false},
		{"the last close", nil, quoted(lastClose(t, fiefs.QuoteLastClose, 0)), true},
		{"past the edge from the last close", nil, func(i *execution.Intent, s *execution.RuleState) {
			quoted(lastClose(t, fiefs.QuoteLastClose, 0))(i, s)
			limit("105.0001")(i, s)
		}, false},
		{"the last close in a session, five trading days old", nil, quoted(lastClose(t, fiefs.QuoteLastCloseInSession, 5)), true},
		{"the last close in a session, six trading days old", nil, quoted(lastClose(t, fiefs.QuoteLastCloseInSession, 6)), false},
		{"the last close outside a session, six trading days old", nil, quoted(lastClose(t, fiefs.QuoteLastClose, 6)), false},
		{"a quote of no basis", nil, quoted(fiefs.Quote{Price: pln(t, "100")}), false},
		{"a zero quote", nil, quoted(fiefs.Quote{Price: pln(t, "0"), Basis: fiefs.QuoteSession}), false},
		{"a negative quote", nil, quoted(fiefs.Quote{Price: pln(t, "-100"), Basis: fiefs.QuoteSession}), false},
		{"a quote in another currency", nil, quoted(fiefs.Quote{Price: inUSD(t, "100"), Basis: fiefs.QuoteSession}), false},
		{"no limit", nil, func(i *execution.Intent, _ *execution.RuleState) { i.Limit = kernel.Money{} }, false},
	})
}

// TestRateLimitRule checks a limit of two intents an hour at its edges, and
// that an unread activity or a missing time denies.
func TestRateLimitRule(t *testing.T) {
	t.Parallel()
	after := func(a *execution.Activity) func(*execution.Intent, *execution.RuleState) {
		return func(_ *execution.Intent, s *execution.RuleState) { s.Activity = a }
	}
	checkRule(t, execution.RuleRateLimit, []ruleCase{
		{"the first intent", nil, nil, true},
		{"one before it", nil, after(ago(time.Minute)), true},
		{"two before it", nil, after(ago(time.Minute, 2*time.Minute)), false},
		{"three before it", nil, after(ago(0, 0, time.Minute)), false},
		{"one of two exactly a window ago", nil, after(ago(time.Minute, time.Hour)), false},
		{"one of two just past the window", nil, after(ago(time.Minute, time.Hour+time.Nanosecond)), true},
		{"one of two dated after now", nil, after(ago(time.Minute, -time.Minute)), false},
		{"activity not read", nil, after(nil), false},
		{"an intent with no time", nil, after(&execution.Activity{Submitted: []execution.Submission{{Intent: "other-1"}}}), false},
		{"an intent with no ID", nil, after(&execution.Activity{Submitted: []execution.Submission{{At: ruleNow()}}}), false},
		{"itself and one before it", nil, after(&execution.Activity{Submitted: []execution.Submission{{Intent: "intent-1", At: ruleNow()}, {Intent: "other-1", At: ruleNow()}}}), true},
		{"sent once before under its own ID", nil, after(&execution.Activity{Repeats: []time.Time{ruleNow().Add(-time.Minute)}}), true},
		{"sent twice before under its own ID", nil, after(&execution.Activity{Repeats: []time.Time{ruleNow(), ruleNow().Add(-time.Hour)}}), false},
		{"sent before the window too", nil, after(&execution.Activity{Repeats: []time.Time{ruleNow(), ruleNow().Add(-2 * time.Hour)}}), true},
		{"sent before at no time", nil, after(&execution.Activity{Repeats: []time.Time{{}}}), false},
		{"no current time", nil, func(_ *execution.Intent, s *execution.RuleState) { s.Now = time.Time{} }, false},
	})
}

// TestNoLeverageRule checks a buy at and past what the lease has available,
// and a sale at and past the units no other sale reserved.
func TestNoLeverageRule(t *testing.T) {
	t.Parallel()
	limit := func(m kernel.Money) func(*execution.Intent, *execution.RuleState) {
		return func(i *execution.Intent, _ *execution.RuleState) { i.Limit = m }
	}
	quantity := func(n int64) func(*execution.Intent, *execution.RuleState) {
		return func(i *execution.Intent, _ *execution.RuleState) { i.Quantity = units(n) }
	}
	selling := func(n, reserved int64) func(*execution.Intent, *execution.RuleState) {
		return func(i *execution.Intent, s *execution.RuleState) {
			sell(i, s)
			i.Quantity = units(n)
			s.Fief = holding(t, fiefs.ModeAutotrade)
			if reserved > 0 {
				s.Fief = withSaleReserved(t, reserved)
			}
		}
	}
	checkRule(t, execution.RuleNoLeverage, []ruleCase{
		{"well within the lease", nil, nil, true},
		{"exactly what is available", nil, limit(pln(t, "500")), true},
		{"just past what is available", nil, limit(pln(t, "500.0001")), false},
		{"in another currency", nil, limit(inUSD(t, "1")), false},
		{"no limit", nil, limit(kernel.Money{}), false},
		{"no units", nil, quantity(0), false},
		{"negative units", nil, quantity(-1), false},
		{"every unit held sold", nil, selling(10, 0), true},
		{"one more than held", nil, selling(11, 0), false},
		{"every unit not reserved sold", nil, selling(6, 4), true},
		{"a unit another sale reserved", nil, selling(7, 4), false},
		{"a sale of what the fief doesn't hold", nil, sell, false},
		{"neither a buy nor a sale", nil, func(i *execution.Intent, _ *execution.RuleState) { i.Side = "short" }, false},
		{"no fief", nil, func(_ *execution.Intent, s *execution.RuleState) { s.Fief = nil }, false},
		{"another fief", nil, func(i *execution.Intent, _ *execution.RuleState) { i.Fief = "fief-2" }, false},
	})
}

// withSaleReserved returns an active fief holding 10 units of TESTA, n of them
// reserved for a sale.
func withSaleReserved(t *testing.T, n int64) *fiefs.Fief {
	t.Helper()
	f, err := holding(t, fiefs.ModeAutotrade).Reapprove("passkey-2", fiefs.ConnectionTrading, &fiefs.Valuation{Peak: pln(t, "5000"), Value: pln(t, "5000")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	f, err = f.ReserveSale("s-1", &fiefs.SaleReservation{Instrument: instrument(t), Units: units(n), Limit: pln(t, "100"), Fee: pln(t, "0")}, flatFee{})
	if err != nil {
		t.Fatal(err)
	}
	return &f
}

// traded returns the turnover of 20 completed trading days, each of 500 units
// at a close of a 500th of average PLN.
func traded(t *testing.T, average string) execution.Turnover {
	t.Helper()
	first, err := kernel.ParseDate("2026-01-05")
	if err != nil {
		t.Fatal(err)
	}
	price := pln(t, average).Mul(kernel.NewDecimal(2, -3))
	days := make([]execution.TradingDay, 0, 20)
	for n := range 20 {
		days = append(days, execution.TradingDay{Date: first.AddDays(n), Volume: units(500), Close: price})
	}
	return execution.Turnover{Days: days}
}

// TestMinimumLiquidityRule checks the average daily turnover of 20 completed
// trading days, volume times close, at, under and over the minimum (D-273): one
// busy day counts by its share, a day with no trade as zero, and fewer than 20
// days, or a day that can't be used, denies. A minimum of zero allows with no
// turnover at all.
func TestMinimumLiquidityRule(t *testing.T) {
	t.Parallel()
	with := func(average string, change func(d []execution.TradingDay) []execution.TradingDay) func(*execution.Intent, *execution.RuleState) {
		return func(i *execution.Intent, s *execution.RuleState) {
			v := traded(t, average)
			if change != nil {
				v.Days = change(v.Days)
			}
			s.Turnovers[i.Instrument] = v
		}
	}
	first := func(set func(d *execution.TradingDay)) func([]execution.TradingDay) []execution.TradingDay {
		return func(d []execution.TradingDay) []execution.TradingDay { set(&d[0]); return d }
	}
	off := execution.RuleParams{execution.ParamMinTurnover: "0", execution.ParamCurrency: "PLN"}
	checkRule(t, execution.RuleMinimumLiquidity, []ruleCase{
		{"exactly the minimum", nil, nil, true},
		{"over it", nil, with("50000.01", nil), true},
		{"just under it", nil, with("49999.99", nil), false},
		{"a sale under it", nil, func(i *execution.Intent, s *execution.RuleState) {
			sell(i, s)
			with("49999.99", nil)(i, s)
		}, false},
		{"one busy day lifts the average", nil, with("40000", first(func(d *execution.TradingDay) { d.Volume = units(3000) })), true},
		{"one day just too quiet", nil, with("50000", first(func(d *execution.TradingDay) { d.Volume = units(499) })), false},
		{"a day with no trade", nil, with("60000", first(func(d *execution.TradingDay) { d.Volume = units(0) })), true},
		{"19 days", nil, with("99999", func(d []execution.TradingDay) []execution.TradingDay { return d[1:] }), false},
		{"21 days", nil, with("99999", func(d []execution.TradingDay) []execution.TradingDay {
			return append(d, execution.TradingDay{Date: d[19].Date.AddDays(1), Volume: units(500), Close: pln(t, "200")})
		}), false},
		{"a day given twice", nil, with("99999", first(func(d *execution.TradingDay) { d.Date = d.Date.AddDays(1) })), false},
		{"a day with no date", nil, with("99999", first(func(d *execution.TradingDay) { d.Date = kernel.Date{} })), false},
		{"a negative volume", nil, with("99999", first(func(d *execution.TradingDay) { d.Volume = units(-1) })), false},
		{"a close of zero", nil, with("99999", first(func(d *execution.TradingDay) { d.Close = pln(t, "0") })), false},
		{"a close in another currency", nil, with("99999", first(func(d *execution.TradingDay) { d.Close = inUSD(t, "200") })), false},
		{"no turnover", nil, func(_ *execution.Intent, s *execution.RuleState) { s.Turnovers = nil }, false},
		{"switched off", off, with("0.01", nil), true},
		{"switched off, with no turnover", off, func(_ *execution.Intent, s *execution.RuleState) { s.Turnovers = nil }, true},
	})
}

// TestRulesRefuseBadParameters checks that each rule fails closed on missing,
// unreadable, out-of-range and unknown parameters (D-248), both when its
// policy is made and when a policy made by hand is evaluated.
func TestRulesRefuseBadParameters(t *testing.T) {
	t.Parallel()
	band := func(width string) execution.RuleParams {
		return execution.RuleParams{execution.ParamWidthPercent: width}
	}
	rate := func(most, window string) execution.RuleParams {
		return execution.RuleParams{execution.ParamMaxIntents: most, execution.ParamWindow: window}
	}
	liquid := func(least, currency string) execution.RuleParams {
		return execution.RuleParams{execution.ParamMinTurnover: least, execution.ParamCurrency: currency}
	}
	tests := []struct {
		name   string
		id     execution.RuleID
		params execution.RuleParams
	}{
		{"no allow-list", execution.RuleAllowList, nil},
		{"an empty allow-list", execution.RuleAllowList, execution.RuleParams{execution.ParamInstruments: ""}},
		{"a symbol on the allow-list", execution.RuleAllowList, execution.RuleParams{execution.ParamInstruments: "PLTEST000010/TESTA,TESTB"}},
		{"an instrument without a symbol", execution.RuleAllowList, execution.RuleParams{execution.ParamInstruments: "PLTEST000010"}},
		{"an allow-list ending in a comma", execution.RuleAllowList, execution.RuleParams{execution.ParamInstruments: "PLTEST000010/TESTA,"}},
		{"a parameter of limit orders only", execution.RuleLimitOnly, execution.RuleParams{"market": "yes"}},
		{"no width", execution.RulePriceBand, nil},
		{"a zero width", execution.RulePriceBand, band("0")},
		{"a negative width", execution.RulePriceBand, band("-5")},
		{"a width of 100", execution.RulePriceBand, band("100")},
		{"a width with its sign", execution.RulePriceBand, band("5%")},
		{"a misspelled parameter beside the width", execution.RulePriceBand, execution.RuleParams{execution.ParamWidthPercent: "5", "widht": "1"}},
		{"no rate limit", execution.RuleRateLimit, nil},
		{"no intents", execution.RuleRateLimit, rate("0", "1h")},
		{"negative intents", execution.RuleRateLimit, rate("-1", "1h")},
		{"a fraction of an intent", execution.RuleRateLimit, rate("1.5", "1h")},
		{"a zero window", execution.RuleRateLimit, rate("1", "0s")},
		{"a negative window", execution.RuleRateLimit, rate("1", "-1h")},
		{"a window with no unit", execution.RuleRateLimit, rate("1", "60")},
		{"a parameter of no leverage", execution.RuleNoLeverage, execution.RuleParams{"factor": "2"}},
		{"no minimum turnover", execution.RuleMinimumLiquidity, nil},
		{"a negative minimum turnover", execution.RuleMinimumLiquidity, liquid("-1", "PLN")},
		{"an unreadable minimum turnover", execution.RuleMinimumLiquidity, liquid("lots", "PLN")},
		{"no currency", execution.RuleMinimumLiquidity, liquid("1", "")},
		{"an unknown currency", execution.RuleMinimumLiquidity, liquid("1", "zloty")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			params := ruleParams()
			params[tt.id] = tt.params
			if _, err := execution.NewPolicy("policy-1", params); !errors.Is(err, execution.ErrInvalidParams) {
				t.Errorf("NewPolicy: err = %v; want ErrInvalidParams", err)
			}
			p := execution.Policy{Version: "policy-1", Rules: execution.BuiltInRules(), Params: params}
			if got, err := p.Evaluate(buying(t), ruleState(t)); !errors.Is(err, execution.ErrInvalidDecision) || !errors.Is(err, execution.ErrInvalidParams) {
				t.Errorf("Evaluate = %+v, %v; want ErrInvalidDecision and ErrInvalidParams", got, err)
			}
		})
	}
}

// allRules are the six rule types of D-242, in a decision's order.
func allRules() []execution.RuleID {
	return []execution.RuleID{
		execution.RuleAllowList, execution.RuleLimitOnly, execution.RulePriceBand,
		execution.RuleRateLimit, execution.RuleNoLeverage, execution.RuleMinimumLiquidity,
	}
}

// TestNewPolicyDecides checks that a fief's policy runs all six rules, and that
// its decision names each that matched and the policy's version (D-242).
func TestNewPolicyDecides(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		change func(i *execution.Intent, s *execution.RuleState)
		want   execution.Outcome
		ids    []execution.RuleID
	}{
		{"every rule allows", nil, execution.OutcomeAllow, allRules()},
		{"no quote", func(_ *execution.Intent, s *execution.RuleState) { s.Quotes = nil }, execution.OutcomeDeny, []execution.RuleID{execution.RulePriceBand}},
		{"no state at all", func(_ *execution.Intent, s *execution.RuleState) { *s = execution.RuleState{} }, execution.OutcomeDeny, []execution.RuleID{execution.RulePriceBand, execution.RuleRateLimit, execution.RuleNoLeverage, execution.RuleMinimumLiquidity}},
		{"nothing but an ID", func(i *execution.Intent, s *execution.RuleState) {
			*i, *s = execution.Intent{Request: execution.Request{ID: "intent-1"}}, execution.RuleState{}
		}, execution.OutcomeDeny, allRules()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p, err := execution.NewPolicy("policy-12", ruleParams())
			if err != nil {
				t.Fatal(err)
			}
			i, s := buying(t), ruleState(t)
			if tt.change != nil {
				tt.change(i, s)
			}
			got, err := p.Evaluate(i, s)
			if err != nil || got.Outcome != tt.want || !slices.Equal(got.Rules, tt.ids) || got.PolicyVersion != "policy-12" {
				t.Fatalf("Evaluate = %+v, %v; want %s naming %v", got, err, tt.want, tt.ids)
			}
		})
	}
}

// TestNewPolicyRefuses checks that a policy needs a version and takes no
// parameters of a rule that isn't built in, that it keeps its own copy of the
// parameters, and that nothing is evaluated without an intent and a state.
func TestNewPolicyRefuses(t *testing.T) {
	t.Parallel()
	if _, err := execution.NewPolicy("", ruleParams()); !errors.Is(err, execution.ErrInvalidDecision) {
		t.Errorf("no version: err = %v; want ErrInvalidDecision", err)
	}
	unknown := ruleParams()
	unknown["owner.custom"] = execution.RuleParams{}
	if _, err := execution.NewPolicy("policy-1", unknown); !errors.Is(err, execution.ErrInvalidParams) {
		t.Errorf("an unknown rule: err = %v; want ErrInvalidParams", err)
	}
	params := ruleParams()
	p, err := execution.NewPolicy("policy-1", params)
	if err != nil {
		t.Fatal(err)
	}
	params[execution.RulePriceBand][execution.ParamWidthPercent] = "99"
	if got := p.Params[execution.RulePriceBand][execution.ParamWidthPercent]; got != "5" {
		t.Errorf("the policy's width = %s after the caller's changed; want 5", got)
	}
	for name, err := range map[string]error{
		"no intent": errOf(p.Evaluate(nil, ruleState(t))),
		"no state":  errOf(p.Evaluate(buying(t), nil)),
	} {
		if !errors.Is(err, execution.ErrInvalidDecision) {
			t.Errorf("%s: err = %v; want ErrInvalidDecision", name, err)
		}
	}
}
