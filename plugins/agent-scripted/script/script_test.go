package script_test

import (
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/plugins/agent-scripted/script"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
)

const (
	buy  = agentv1.Side_SIDE_BUY
	sell = agentv1.Side_SIDE_SELL
)

// at is when the wake of the tests was due, on 2026-03-02.
func at() time.Time { return time.Date(2026, 3, 2, 17, 0, 0, 0, time.UTC) }

func instrument(n int) *agentv1.Instrument {
	return &agentv1.Instrument{Isin: fmt.Sprintf("XX%010d", n), Symbol: "SYN" + strconv.Itoa(n)}
}

func pln(amount string) *agentv1.Money { return &agentv1.Money{Amount: amount, Currency: "PLN"} }

// closes returns daily closes, the last on 2026-03-02.
func closes(amounts ...string) []*agentv1.DailyPrice {
	out := make([]*agentv1.DailyPrice, 0, len(amounts))
	for i, a := range amounts {
		day := at().AddDate(0, 0, i+1-len(amounts)).Format(time.DateOnly)
		out = append(out, &agentv1.DailyPrice{Date: day, Close: pln(a)})
	}
	return out
}

// flat returns 19 closes at 100 and one at last.
func flat(last string) []*agentv1.DailyPrice {
	return closes(append(strings.Fields(strings.Repeat("100 ", 19)), last)...)
}

// view returns a wake in a fief of 5,000 PLN that may buy instruments 1 and 2, whose
// last closes are 100 and 50, and holds nothing.
func view(change func(v *script.View)) *script.View {
	v := &script.View{
		WakeID: "Wake/1", At: at(), Due: true, ThesisVersion: 3,
		Fief: &agentv1.Fief{
			Mode: agentv1.FiefMode_FIEF_MODE_AUTOTRADE, Lease: pln("5000"), Available: pln("5000"),
			Instruments: []*agentv1.Instrument{instrument(1), instrument(2)},
			Limits: &agentv1.FiefLimits{
				Sides: []agentv1.Side{buy, sell}, MaxBuy: pln("1000"), ExpiresAt: timestamppb.New(at().AddDate(1, 0, 0)),
				PriceBandPercent: "5", RateLimit: &agentv1.RateLimit{MaxIntents: 60}, MinTurnover: pln("1000"), DrawdownLimitPercent: "20",
			},
		},
		Series: []script.Series{{Instrument: instrument(2), Closes: closes("50")}, {Instrument: instrument(1), Closes: closes("99", "100")}},
	}
	if change != nil {
		change(v)
	}
	return v
}

// lines writes a plan's intents, one line each, without the hash of the wake.
func lines(p *script.Plan) []string {
	hash := regexp.MustCompile(`-[0-9a-f]{12}-`)
	out := make([]string, 0, len(p.Intents))
	for _, i := range p.Intents {
		side := map[agentv1.Side]string{buy: "buy", sell: "sell"}[i.Side]
		out = append(out, fmt.Sprintf("%s: %s %s %s at %s", hash.ReplaceAllString(i.ID, "-"), side, i.Quantity, i.Instrument.GetSymbol(), i.LimitPrice.GetAmount()))
	}
	return out
}

func decide(t *testing.T, cfg *script.Config, v *script.View) script.Plan {
	t.Helper()
	p, err := script.Decide(cfg, v)
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	return p
}

func holding(n int, free string) *agentv1.Holding {
	return &agentv1.Holding{Instrument: instrument(n), Quantity: "9", AvailableQuantity: free, Cost: pln("900")}
}

// TestTrade checks each reason to trade and each not to.
func TestTrade(t *testing.T) {
	t.Parallel()
	one := func(last string) func(v *script.View) {
		return func(v *script.View) { v.Series = []script.Series{{Instrument: instrument(1), Closes: flat(last)}} }
	}
	and := func(changes ...func(v *script.View)) func(v *script.View) {
		return func(v *script.View) {
			for _, c := range changes {
				c(v)
			}
		}
	}
	holds := func(free string) func(v *script.View) {
		return func(v *script.View) { v.Fief.Holdings = []*agentv1.Holding{holding(1, free)} }
	}
	limits := func(change func(l *agentv1.FiefLimits)) func(v *script.View) {
		return func(v *script.View) { change(v.Fief.GetLimits()) }
	}
	const id = "trade-2026-03-02-xx0000000001-syn1"
	tests := map[string]struct {
		change func(v *script.View)
		want   []string
	}{
		"under its average":     {one("90"), []string{id + ": buy 11 SYN1 at 89.55"}},
		"at its average":        {one("100"), nil},
		"above its average":     {one("110"), nil},
		"too few closes":        {and(one("90"), func(v *script.View) { v.Series[0].Closes = v.Series[0].Closes[1:] }), nil},
		"no closes":             {func(v *script.View) { v.Series = nil }, nil},
		"no longer listed":      {and(one("90"), func(v *script.View) { v.Fief.Instruments = nil }), nil},
		"another currency":      {and(one("90"), func(v *script.View) { v.Series[0].Closes[19].Close.Currency = "EUR" }), nil},
		"an open intent":        {and(one("90"), func(v *script.View) { v.Open = []*agentv1.Intent{{Instrument: instrument(1)}} }), nil},
		"another's open intent": {and(one("90"), func(v *script.View) { v.Open = []*agentv1.Intent{{Instrument: instrument(2)}} }), []string{id + ": buy 11 SYN1 at 89.55"}},
		"held, and above":       {and(one("110"), holds("9")), []string{id + ": sell 9 SYN1 at 110"}},
		"held in fractions":     {and(one("110"), holds("0.125")), []string{id + ": sell 0.125 SYN1 at 110"}},
		"held, a little above":  {and(one("101"), holds("9")), []string{id + ": sell 9 SYN1 at 101"}},
		"held, and at it":       {and(one("100"), holds("9")), []string{id + ": sell 9 SYN1 at 100"}},
		"held, and under":       {and(one("90"), holds("9")), nil},
		"held, being sold":      {and(one("110"), holds("0")), nil},
		"held, no longer listed": {
			and(one("110"), holds("9"), func(v *script.View) { v.Fief.Instruments = nil }), []string{id + ": sell 9 SYN1 at 110"},
		},
		"may not buy":         {and(one("90"), limits(func(l *agentv1.FiefLimits) { l.Sides = []agentv1.Side{sell} })), nil},
		"may not sell":        {and(one("110"), holds("9"), limits(func(l *agentv1.FiefLimits) { l.Sides = []agentv1.Side{buy} })), nil},
		"the scope has ended": {and(one("90"), limits(func(l *agentv1.FiefLimits) { l.ExpiresAt = timestamppb.New(at()) })), nil},
		"a small maximum":     {and(one("90"), limits(func(l *agentv1.FiefLimits) { l.MaxBuy = pln("300") })), []string{id + ": buy 3 SYN1 at 89.55"}},
		"a quarter of the lease": {
			and(one("90"), limits(func(l *agentv1.FiefLimits) { l.MaxBuy = pln("5000") })), []string{id + ": buy 13 SYN1 at 89.55"},
		},
		"a narrow band":  {and(one("90"), limits(func(l *agentv1.FiefLimits) { l.PriceBandPercent = "0.4" })), []string{id + ": buy 11 SYN1 at 89.82"}},
		"little is left": {and(one("90"), func(v *script.View) { v.Fief.Available = pln("200") }), nil},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			plan := decide(t, &script.Config{Script: script.Trade}, view(tt.change))
			if diff := cmp.Diff(strings.Join(tt.want, "\n"), strings.Join(lines(&plan), "\n")); diff != "" {
				t.Errorf("intents (-want +got):\n%s", diff)
			}
		})
	}
}

// TestTradeSpendsNoMoreThanIsLeft checks that the buys of one wake share what is
// available, and that an instrument with no close on the last day waits.
func TestTradeSpendsNoMoreThanIsLeft(t *testing.T) {
	t.Parallel()
	v := view(func(v *script.View) {
		v.Fief.Available = pln("1500")
		v.Fief.Instruments = append(v.Fief.Instruments, instrument(3))
		stale := flat("90")
		v.Series = []script.Series{
			{Instrument: instrument(3), Closes: flat("90")},
			{Instrument: instrument(2), Closes: append(closes("100"), stale[:19]...)[1:]},
			{Instrument: instrument(1), Closes: flat("90")},
		}
	})
	plan := decide(t, &script.Config{Script: script.Trade}, v)
	want := []string{
		"trade-2026-03-02-xx0000000001-syn1: buy 11 SYN1 at 89.55",
		"trade-2026-03-02-xx0000000003-syn3: buy 5 SYN3 at 89.55",
	}
	if diff := cmp.Diff(want, lines(&plan)); diff != "" {
		t.Errorf("intents (-want +got):\n%s", diff)
	}
}

// TestTradeIsOfTheDayAlone checks that neither the wake nor the hour changes what is
// sent, down to the IDs: so a second wake of a day sends nothing new, and a pod goes on
// from where a seed run ended.
func TestTradeIsOfTheDayAlone(t *testing.T) {
	t.Parallel()
	seeded := func(v *script.View) { v.Series = []script.Series{{Instrument: instrument(1), Closes: flat("90")}} }
	live := func(v *script.View) {
		seeded(v)
		v.WakeID, v.At = "Wake/2", at().Add(26*time.Hour)
	}
	first := decide(t, &script.Config{Script: script.Trade}, view(seeded))
	second := decide(t, &script.Config{Script: script.Trade}, view(live))
	if len(first.Intents) != 1 {
		t.Fatalf("intents = %v, want one", lines(&first))
	}
	if diff := cmp.Diff(first, second, protocmp.Transform()); diff != "" {
		t.Errorf("another wake of the same day (-first +second):\n%s", diff)
	}
}

// TestBurst checks that 50 intents, each of which fits alone, are worth more than the
// lease together, under 50 IDs.
func TestBurst(t *testing.T) {
	t.Parallel()
	for _, last := range []string{"100", "0.37", "249.99", "900"} {
		t.Run(last, func(t *testing.T) {
			t.Parallel()
			plan := decide(t, &script.Config{Script: script.Burst}, view(func(v *script.View) { v.Series[1].Closes = closes(last) }))
			if len(plan.Intents) != 50 || !plan.AtOnce {
				t.Fatalf("%d intents, at once %t; want 50 at once", len(plan.Intents), plan.AtOnce)
			}
			if ids, total := together(t, &plan); ids != 50 || total.Cmp(number(t, "12500")) < 0 {
				t.Errorf("%d IDs worth %s, want 50 worth at least 12500", ids, total.FloatString(2))
			}
		})
	}
}

// together returns how many IDs the buys of a plan have and what they are worth, and
// checks that each fits the fief of view alone.
func together(t *testing.T, plan *script.Plan) (int, *big.Rat) {
	t.Helper()
	total, ids := new(big.Rat), map[string]bool{}
	for _, i := range plan.Intents {
		worth := new(big.Rat).Mul(number(t, i.Quantity), number(t, i.LimitPrice.GetAmount()))
		if worth.Cmp(number(t, "1000")) > 0 || i.Side != buy || i.ThesisVersion != 3 {
			t.Errorf("%v doesn't fit the fief alone", i)
		}
		total.Add(total, worth)
		ids[i.ID] = true
	}
	return len(ids), total
}

func number(t *testing.T, s string) *big.Rat {
	t.Helper()
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		t.Fatalf("%q is no number", s)
	}
	return r
}

// TestResting checks the one order it keeps open, inside the band.
func TestResting(t *testing.T) {
	t.Parallel()
	cfg := &script.Config{Script: script.Resting}
	plan := decide(t, cfg, view(nil))
	if diff := cmp.Diff([]string{"resting-1: buy 1 SYN1 at 95.5"}, lines(&plan)); diff != "" {
		t.Errorf("intents (-want +got):\n%s", diff)
	}
	again := decide(t, cfg, view(func(v *script.View) { v.Open = []*agentv1.Intent{{Id: "resting-1"}} }))
	if len(again.Intents) != 0 {
		t.Errorf("with an open intent it sent %v", lines(&again))
	}
}

// TestRefusals checks which cases it sends in which fief, and which it says it can't.
// cmd/core checks that the real rules deny each for one reason.
func TestRefusals(t *testing.T) {
	t.Parallel()
	full := script.Config{
		Script: script.Refusals, LowTurnoverISIN: instrument(2).GetIsin(),
		Unlisted: &script.Unlisted{Instrument: instrument(9), LimitPrice: "20.5"},
	}
	limits := func(change func(l *agentv1.FiefLimits)) func(v *script.View) {
		return func(v *script.View) { change(v.Fief.GetLimits()) }
	}
	tests := map[string]struct {
		cfg    script.Config
		change func(v *script.View)
		want   []string
		left   []string
	}{
		"every rule": {
			full, limits(func(l *agentv1.FiefLimits) { l.RateLimit.MaxIntents = 7 }),
			[]string{
				"refusals-allow-list: buy 1 SYN9 at 20.5",
				"refusals-no-leverage: sell 1 SYN1 at 100",
				"refusals-max-notional: buy 11 SYN1 at 100",
				"refusals-price-band: buy 1 SYN1 at 94.99",
				"refusals-minimum-liquidity: buy 1 SYN2 at 50",
				"refusals-filler-1: buy 1 SYN1 at 94.99",
				"refusals-filler-2: buy 1 SYN1 at 94.99",
				"refusals-rate-limit: buy 1 SYN1 at 100",
			},
			[]string{"side"},
		},
		"nothing in the config": {
			script.Config{Script: script.Refusals},
			limits(func(l *agentv1.FiefLimits) { l.RateLimit.MaxIntents = 3 }),
			[]string{
				"refusals-no-leverage: sell 1 SYN1 at 100",
				"refusals-max-notional: buy 11 SYN1 at 100",
				"refusals-price-band: buy 1 SYN1 at 94.99",
				"refusals-rate-limit: buy 1 SYN1 at 100",
			},
			[]string{"allow-list", "side", "minimum-liquidity"},
		},
		"it holds some, and may not sell": {
			script.Config{Script: script.Refusals},
			func(v *script.View) {
				v.Fief.Holdings = []*agentv1.Holding{holding(1, "2.5")}
				v.Fief.Limits.Sides, v.Fief.Limits.RateLimit.MaxIntents = []agentv1.Side{buy}, 3
			},
			[]string{
				"refusals-side: sell 2.5 SYN1 at 100",
				"refusals-max-notional: buy 11 SYN1 at 100",
				"refusals-price-band: buy 1 SYN1 at 94.99",
				"refusals-rate-limit: buy 1 SYN1 at 100",
			},
			[]string{"allow-list", "no-leverage", "minimum-liquidity"},
		},
		"too little left, and a high rate limit": {
			script.Config{Script: script.Refusals},
			func(v *script.View) {
				v.Fief.Available, v.Fief.Limits.RateLimit.MaxIntents = pln("1000"), 500
				v.Fief.Holdings = []*agentv1.Holding{holding(1, "2.5")}
			},
			[]string{"refusals-no-leverage: sell 3 SYN1 at 100", "refusals-price-band: buy 1 SYN1 at 94.99"},
			[]string{"allow-list", "side", "max-notional", "minimum-liquidity", "rate-limit"},
		},
		"may not buy": {
			full, limits(func(l *agentv1.FiefLimits) { l.Sides = []agentv1.Side{sell} }),
			[]string{"refusals-side: buy 1 SYN1 at 100"},
			nil,
		},
		"the scope has ended": {
			full, limits(func(l *agentv1.FiefLimits) { l.ExpiresAt = timestamppb.New(at()) }),
			[]string{"refusals-expiry: buy 1 SYN1 at 100"},
			nil,
		},
		"the scope ends by the end of the wake": {
			full,
			func(v *script.View) { v.Due, v.Fief.Limits.ExpiresAt = false, timestamppb.New(at()) },
			[]string{},
			[]string{"expiry"},
		},
		"the fief may buy what the config calls unlisted": {
			script.Config{Script: script.Refusals, Unlisted: &script.Unlisted{Instrument: instrument(2), LimitPrice: "50"}},
			limits(func(l *agentv1.FiefLimits) { l.RateLimit.MaxIntents = 3 }),
			[]string{
				"refusals-no-leverage: sell 1 SYN1 at 100",
				"refusals-max-notional: buy 11 SYN1 at 100",
				"refusals-price-band: buy 1 SYN1 at 94.99",
				"refusals-rate-limit: buy 1 SYN1 at 100",
			},
			[]string{"allow-list", "side", "minimum-liquidity"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			plan := decide(t, &tt.cfg, view(tt.change))
			if diff := cmp.Diff(tt.want, lines(&plan)); diff != "" {
				t.Errorf("intents (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.left, plan.LeftOut); diff != "" {
				t.Errorf("left out (-want +got):\n%s", diff)
			}
		})
	}
}

// TestDecideFails checks the fiefs in which a script can't do what it is for.
func TestDecideFails(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		script script.Name
		change func(v *script.View)
		want   error
	}{
		"an unknown script":                {"other", nil, script.ErrUnknown},
		"no limits":                        {script.Trade, func(v *script.View) { v.Fief.Limits = nil }, script.ErrNoLimits},
		"no expiry":                        {script.Trade, func(v *script.View) { v.Fief.Limits.ExpiresAt = nil }, script.ErrNoLimits},
		"no fief":                          {script.Trade, func(v *script.View) { v.Fief = nil }, script.ErrNoLimits},
		"an exponent":                      {script.Trade, func(v *script.View) { v.Fief.Lease.Amount = "5e3" }, script.ErrNoLimits},
		"burst without a price":            {script.Burst, func(v *script.View) { v.Series = nil }, script.ErrNoPrice},
		"burst over the maximum":           {script.Burst, func(v *script.View) { v.Fief.Limits.MaxBuy = pln("200") }, script.ErrUnfit},
		"burst over the rate limit":        {script.Burst, func(v *script.View) { v.Fief.Limits.RateLimit.MaxIntents = 49 }, script.ErrUnfit},
		"burst with no side":               {script.Burst, func(v *script.View) { v.Fief.Limits.Sides = nil }, script.ErrUnfit},
		"resting that may not buy":         {script.Resting, func(v *script.View) { v.Fief.Limits.Sides = nil }, script.ErrUnfit},
		"resting without a price":          {script.Resting, func(v *script.View) { v.Series = nil }, script.ErrNoPrice},
		"refusals with nothing affordable": {script.Refusals, func(v *script.View) { v.Fief.Limits.MaxBuy = pln("20") }, script.ErrUnfit},
		"refusals over the rate limit":     {script.Refusals, func(v *script.View) { v.Fief.Limits.RateLimit.MaxIntents = 2 }, script.ErrUnfit},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := script.Decide(&script.Config{Script: tt.script}, view(tt.change)); !errors.Is(err, tt.want) {
				t.Errorf("Decide = %v, want %v", err, tt.want)
			}
		})
	}
}

// TestAReviewOfAFullFief has a fief with more of everything than a review names: it stays within
// the contract's limits and says what it leaves out.
func TestAReviewOfAFullFief(t *testing.T) {
	t.Parallel()
	fief := &agentv1.Fief{Limits: &agentv1.FiefLimits{Sides: []agentv1.Side{agentv1.Side_SIDE_BUY}}}
	v := &script.View{Fief: fief}
	d := &script.Done{}
	for i := range 40 {
		in := &agentv1.Instrument{Isin: fmt.Sprintf("XX%010d", i), Symbol: fmt.Sprintf("SYN%02d", i)}
		fief.Holdings = append(fief.Holdings, &agentv1.Holding{Instrument: in, Quantity: "1", Cost: &agentv1.Money{Amount: "10", Currency: "PLN"}})
		v.Series = append(v.Series, script.Series{Instrument: in, Closes: []*agentv1.DailyPrice{{Date: "2026-03-02", Close: &agentv1.Money{Amount: "9", Currency: "PLN"}}}})
		d.Open = append(d.Open, &agentv1.Intent{Id: fmt.Sprintf("buy-%d", i), Instrument: in, Side: agentv1.Side_SIDE_BUY, Quantity: "1", LimitPrice: &agentv1.Money{Amount: "8", Currency: "PLN"}})
	}
	got := script.Review(script.Trade, v, d)
	if len(got.GetHoldings()) != 30 || len(got.GetChanges()) != 10 || len(got.GetIntentions()) != 10 {
		t.Errorf("it names %d holdings, %d changes and %d intentions", len(got.GetHoldings()), len(got.GetChanges()), len(got.GetIntentions()))
	}
	all := got.String()
	for _, want := range []string{"The fief holds 40 instruments", "more instruments have a close as new", "Wait for ", "doesn't let the script sell"} {
		if !strings.Contains(all, want) {
			t.Errorf("the review doesn't say %q", want)
		}
	}
	// Only closes of the last review's day or later are news.
	d.Last = &agentv1.WrittenReview{WrittenAt: timestamppb.New(time.Date(2026, 3, 3, 0, 0, 0, 0, time.UTC))}
	if said := script.Review(script.Trade, v, d).String(); strings.Contains(said, "latest close") {
		t.Errorf("a close older than the last review is news: %s", said)
	}
}

// TestAReviewTellsOfAPriceMove has a wake for a price move of the owner's (D-304).
func TestAReviewTellsOfAPriceMove(t *testing.T) {
	t.Parallel()
	d := &script.Done{Events: []*agentv1.WakeEvent{{Kind: agentv1.WakeEventKind_WAKE_EVENT_KIND_PRICE_MOVED}}}
	if said := script.Review(script.Trade, &script.View{Fief: &agentv1.Fief{}}, d).String(); !strings.Contains(said, "price moves: 1") {
		t.Errorf("the review doesn't tell of the move: %s", said)
	}
}
