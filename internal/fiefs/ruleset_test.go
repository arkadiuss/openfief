package fiefs_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// isin parses an ISIN or fails the test.
func isin(t *testing.T, code string) ledger.ISIN {
	t.Helper()
	i, err := ledger.ParseISIN(code)
	if err != nil {
		t.Fatalf("ParseISIN(%q): %v", code, err)
	}
	return i
}

// listing is the instrument symbol/ISIN of the tests' ISINs.
func listing(t *testing.T, code, symbol string) ledger.Instrument {
	t.Helper()
	return ledger.Instrument{ISIN: isin(t, code), Symbol: symbol}
}

// ruleSpec is a rule set's parameters with everything set, changed by change.
func ruleSpec(t *testing.T, change func(*fiefs.RuleSpec)) *fiefs.RuleSpec {
	t.Helper()
	s := &fiefs.RuleSpec{
		Instruments: []ledger.Instrument{listing(t, "PLTEST000028", "TESTB"), listing(t, "PLTEST000010", "TESTA")},
		Sides:       []fiefs.Side{fiefs.SideSell, fiefs.SideBuy},
		MaxNotional: pln(t, "500.50"), Expires: time.Date(2027, 1, 31, 18, 0, 0, 0, time.FixedZone("CET", 3600)),
		BandPercent: kernel.NewDecimal(250, -2), MaxIntents: 10, Window: time.Hour, MinTurnover: pln(t, "100000"),
	}
	change(s)
	return s
}

// ruleSet is the rule set of ruleSpec.
func ruleSet(t *testing.T, change func(*fiefs.RuleSpec)) *fiefs.RuleSet {
	t.Helper()
	r, err := fiefs.NewRuleSet(ruleSpec(t, change), currency(t, "PLN"))
	if err != nil {
		t.Fatalf("NewRuleSet: %v", err)
	}
	return &r
}

func same(*fiefs.RuleSpec) {}

func TestRuleSetNeedsEveryParameterInRange(t *testing.T) {
	t.Parallel()
	usd := kernel.NewMoney(kernel.NewDecimal(1, 0), currency(t, "USD"))
	for name, change := range map[string]func(*fiefs.RuleSpec){
		"nothing set":                    func(s *fiefs.RuleSpec) { *s = fiefs.RuleSpec{} },
		"no instrument":                  func(s *fiefs.RuleSpec) { s.Instruments = nil },
		"an empty instrument":            func(s *fiefs.RuleSpec) { s.Instruments = []ledger.Instrument{{}} },
		"an instrument without a symbol": func(s *fiefs.RuleSpec) { s.Instruments[0].Symbol = "" },
		"an instrument without an ISIN":  func(s *fiefs.RuleSpec) { s.Instruments[0].ISIN = ledger.ISIN{} },
		"a comma in a symbol":            func(s *fiefs.RuleSpec) { s.Instruments[0].Symbol = "A,PLTEST000010/B" },
		"a new line in a symbol":         func(s *fiefs.RuleSpec) { s.Instruments[0].Symbol = "A\nsides=sell" },
		"a space after a symbol":         func(s *fiefs.RuleSpec) { s.Instruments[0].Symbol = "A " },
		"a letter outside ASCII":         func(s *fiefs.RuleSpec) { s.Instruments[0].Symbol = "\u0410" },
		"a symbol of 65 letters":         func(s *fiefs.RuleSpec) { s.Instruments[0].Symbol = strings.Repeat("A", 65) },
		"an instrument twice":            func(s *fiefs.RuleSpec) { s.Instruments[1] = s.Instruments[0] },
		"no side":                        func(s *fiefs.RuleSpec) { s.Sides = nil },
		"an unknown side":                func(s *fiefs.RuleSpec) { s.Sides = []fiefs.Side{"short"} },
		"a side twice":                   func(s *fiefs.RuleSpec) { s.Sides[1] = s.Sides[0] },
		"no maximum notional":            func(s *fiefs.RuleSpec) { s.MaxNotional = kernel.Money{} },
		"a maximum notional of zero":     func(s *fiefs.RuleSpec) { s.MaxNotional = pln(t, "0") },
		"a negative maximum notional":    func(s *fiefs.RuleSpec) { s.MaxNotional = pln(t, "-1") },
		"a notional in another currency": func(s *fiefs.RuleSpec) { s.MaxNotional = usd },
		"no expiry":                      func(s *fiefs.RuleSpec) { s.Expires = time.Time{} },
		"an expiry within a second":      func(s *fiefs.RuleSpec) { s.Expires = s.Expires.Add(time.Millisecond) },
		"an expiry past year 9999":       func(s *fiefs.RuleSpec) { s.Expires = s.Expires.AddDate(9000, 0, 0) },
		"no band":                        func(s *fiefs.RuleSpec) { s.BandPercent = kernel.Decimal{} },
		"a negative band":                func(s *fiefs.RuleSpec) { s.BandPercent = percent(-1) },
		"a band of 100":                  func(s *fiefs.RuleSpec) { s.BandPercent = percent(100) },
		"no number of intents":           func(s *fiefs.RuleSpec) { s.MaxIntents = 0 },
		"no window":                      func(s *fiefs.RuleSpec) { s.Window = 0 },
		"a window past a week":           func(s *fiefs.RuleSpec) { s.Window = fiefs.MaxRateWindow + time.Second },
		"a negative window":              func(s *fiefs.RuleSpec) { s.Window = -time.Hour },
		"a window within a second":       func(s *fiefs.RuleSpec) { s.Window = 1500 * time.Millisecond },
		"no minimum turnover":            func(s *fiefs.RuleSpec) { s.MinTurnover = kernel.Money{} },
		"a negative minimum turnover":    func(s *fiefs.RuleSpec) { s.MinTurnover = pln(t, "-1") },
		"a turnover in another currency": func(s *fiefs.RuleSpec) { s.MinTurnover = usd },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, err := fiefs.NewRuleSet(ruleSpec(t, change), currency(t, "PLN"))
			if !errors.Is(err, fiefs.ErrInvalidRuleSet) || !r.IsZero() {
				t.Errorf("NewRuleSet = %v, %v; want none and ErrInvalidRuleSet", r, err)
			}
		})
	}
	if _, err := fiefs.NewRuleSet(ruleSpec(t, same), kernel.Currency{}); !errors.Is(err, fiefs.ErrInvalidRuleSet) {
		t.Errorf("with no lease's currency: %v, want ErrInvalidRuleSet", err)
	}
	// Zero is the owner's word for a rule switched off, unlike nothing (D-273).
	if r := ruleSet(t, func(s *fiefs.RuleSpec) { s.MinTurnover = pln(t, "0") }); r.IsZero() {
		t.Error("a minimum turnover of zero is refused")
	}
}

// TestRuleSetCanonical pins the text an approval of a rule set covers. It changes only
// with a new fiefs.RuleSetFormat.
func TestRuleSetCanonical(t *testing.T) {
	t.Parallel()
	const want = `fiefs.rule-set.v1
instruments=PLTEST000010/TESTA,PLTEST000028/TESTB
sides=buy,sell
max_notional=500.5 PLN
expires=2027-01-31T17:00:00Z
band_percent=2.5
max_intents=10
window_seconds=3600
min_turnover=100000 PLN
`
	r := ruleSet(t, same)
	if diff := cmp.Diff(want, r.Canonical()); diff != "" {
		t.Errorf("Canonical (-want +got):\n%s", diff)
	}
	again := ruleSet(t, func(s *fiefs.RuleSpec) {
		slices.Reverse(s.Instruments)
		slices.Reverse(s.Sides)
		s.MaxNotional, s.Expires = pln(t, "500.5"), s.Expires.UTC()
	})
	if !r.Equal(again) {
		t.Errorf("the same rule set written another way isn't equal:\n%s", again.Canonical())
	}
	if none := (&fiefs.RuleSet{}); none.Canonical() != "" || none.Equal(r) {
		t.Error("no rule set has a text, or equals one")
	}
}

// TestRuleChangeCanonical pins the text an approval of a change of a rule set covers,
// which says the version the owner saw. It changes only with a new
// fiefs.RuleChangeFormat.
func TestRuleChangeCanonical(t *testing.T) {
	t.Parallel()
	c := &fiefs.RuleChange{Seen: 3, To: *ruleSet(t, same)}
	if want := "fiefs.rule-change.v1\nseen=3\n" + c.To.Canonical(); c.Canonical() != want {
		t.Errorf("Canonical =\n%s", c.Canonical())
	}
	if none := (&fiefs.RuleChange{Seen: 3}); none.Canonical() != "" {
		t.Error("a change to no rule set has a text")
	}
}

func TestRuleSetNeverChanges(t *testing.T) {
	t.Parallel()
	spec := ruleSpec(t, same)
	r, err := fiefs.NewRuleSet(spec, currency(t, "PLN"))
	if err != nil {
		t.Fatal(err)
	}
	want := r.Canonical()
	spec.Instruments[0], spec.Sides[0] = listing(t, "PLTEST000036", "TESTC"), "short"
	got := r.Spec()
	got.Instruments[0], got.Sides[0] = listing(t, "PLTEST000036", "TESTC"), "short"
	if r.Canonical() != want {
		t.Errorf("the rule set changed to\n%s", r.Canonical())
	}
}

// TestRuleSetLoosened changes a parameter each way: one way loosens it, and the way back
// tightens it.
func TestRuleSetLoosened(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		change              func(*fiefs.RuleSpec)
		loosened, tightened []fiefs.RuleParameter
	}{
		"nothing":              {same, nil, nil},
		"an instrument more":   {func(s *fiefs.RuleSpec) { s.Instruments = append(s.Instruments, listing(t, "PLTEST000036", "TESTC")) }, params(fiefs.ParameterInstruments), nil},
		"an instrument less":   {func(s *fiefs.RuleSpec) { s.Instruments = s.Instruments[:1] }, nil, params(fiefs.ParameterInstruments)},
		"another instrument":   {func(s *fiefs.RuleSpec) { s.Instruments[0] = listing(t, "PLTEST000036", "TESTC") }, params(fiefs.ParameterInstruments), params(fiefs.ParameterInstruments)},
		"another listing too":  {func(s *fiefs.RuleSpec) { s.Instruments = append(s.Instruments, listing(t, "PLTEST000010", "TESTA.X")) }, params(fiefs.ParameterInstruments), nil},
		"another listing":      {func(s *fiefs.RuleSpec) { s.Instruments[1].Symbol = "TESTA.X" }, params(fiefs.ParameterInstruments), params(fiefs.ParameterInstruments)},
		"a side less":          {func(s *fiefs.RuleSpec) { s.Sides = s.Sides[:1] }, nil, params(fiefs.ParameterSides)},
		"a higher notional":    {func(s *fiefs.RuleSpec) { s.MaxNotional = pln(t, "500.51") }, params(fiefs.ParameterMaxNotional), nil},
		"a lower notional":     {func(s *fiefs.RuleSpec) { s.MaxNotional = pln(t, "500.49") }, nil, params(fiefs.ParameterMaxNotional)},
		"a later expiry":       {func(s *fiefs.RuleSpec) { s.Expires = s.Expires.Add(time.Second) }, params(fiefs.ParameterExpires), nil},
		"an earlier expiry":    {func(s *fiefs.RuleSpec) { s.Expires = s.Expires.Add(-time.Second) }, nil, params(fiefs.ParameterExpires)},
		"a wider band":         {func(s *fiefs.RuleSpec) { s.BandPercent = percent(3) }, params(fiefs.ParameterBandPercent), nil},
		"a narrower band":      {func(s *fiefs.RuleSpec) { s.BandPercent = percent(2) }, nil, params(fiefs.ParameterBandPercent)},
		"more intents":         {func(s *fiefs.RuleSpec) { s.MaxIntents++ }, params(fiefs.ParameterMaxIntents), nil},
		"fewer intents":        {func(s *fiefs.RuleSpec) { s.MaxIntents-- }, nil, params(fiefs.ParameterMaxIntents)},
		"a shorter window":     {func(s *fiefs.RuleSpec) { s.Window -= time.Second }, params(fiefs.ParameterWindow), nil},
		"a longer window":      {func(s *fiefs.RuleSpec) { s.Window += time.Second }, nil, params(fiefs.ParameterWindow)},
		"a lower turnover":     {func(s *fiefs.RuleSpec) { s.MinTurnover = pln(t, "99999") }, params(fiefs.ParameterMinTurnover), nil},
		"the turnover's off":   {func(s *fiefs.RuleSpec) { s.MinTurnover = pln(t, "0") }, params(fiefs.ParameterMinTurnover), nil},
		"a higher turnover":    {func(s *fiefs.RuleSpec) { s.MinTurnover = pln(t, "100001") }, nil, params(fiefs.ParameterMinTurnover)},
		"one of each":          {func(s *fiefs.RuleSpec) { s.MaxIntents, s.BandPercent = 1, percent(3) }, params(fiefs.ParameterBandPercent), params(fiefs.ParameterMaxIntents)},
		"half the rate, twice": {func(s *fiefs.RuleSpec) { s.MaxIntents, s.Window = 5, s.Window/2 }, params(fiefs.ParameterWindow), params(fiefs.ParameterMaxIntents)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			was, next := ruleSet(t, same), ruleSet(t, tt.change)
			got := [][]fiefs.RuleParameter{was.Loosened(next), was.Tightened(next), next.Loosened(was)}
			for i, want := range [][]fiefs.RuleParameter{tt.loosened, tt.tightened, tt.tightened} {
				if !slices.Equal(got[i], want) {
					t.Errorf("loosened, tightened and loosened on the way back = %v; want %v, %v, %v", got, tt.loosened, tt.tightened, tt.tightened)
				}
			}
		})
	}
}

// params lists parameters.
func params(p ...fiefs.RuleParameter) []fiefs.RuleParameter { return p }

func TestRuleSetLoosenedWhereNothingCompares(t *testing.T) {
	t.Parallel()
	was := ruleSet(t, same)
	if got := (&fiefs.RuleSet{}).Loosened(was); !slices.Equal(got, fiefs.RuleParameters()) {
		t.Errorf("the first rule set loosens %v, want everything", got)
	}
	usd := currency(t, "USD")
	other, err := fiefs.NewRuleSet(ruleSpec(t, func(s *fiefs.RuleSpec) {
		s.MaxNotional, s.MinTurnover = kernel.NewMoney(percent(1), usd), kernel.NewMoney(kernel.NewDecimal(1, 9), usd)
	}), usd)
	if err != nil {
		t.Fatal(err)
	}
	if got := was.Loosened(&other); !slices.Equal(got, params(fiefs.ParameterMaxNotional, fiefs.ParameterMinTurnover)) {
		t.Errorf("amounts in another currency loosen %v, want both amounts", got)
	}
}

func TestChangeRules(t *testing.T) {
	t.Parallel()
	active := activeWith(t, &fiefs.Terms{})
	suspended := then(t)(active.Suspend(fiefs.SuspensionKill))
	proposed := fiefIn(t, fiefs.StateProposed)
	was, none := ruleSet(t, same), &fiefs.RuleSet{}
	looser := ruleSet(t, func(s *fiefs.RuleSpec) { s.MaxIntents, s.BandPercent = 1, percent(3) })
	tighter := ruleSet(t, func(s *fiefs.RuleSpec) { s.MaxIntents = 1 })
	usd := currency(t, "USD")
	other, err := fiefs.NewRuleSet(ruleSpec(t, func(s *fiefs.RuleSpec) {
		s.MaxNotional, s.MinTurnover = kernel.NewMoney(percent(1), usd), kernel.NewMoney(percent(1), usd)
	}), usd)
	if err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct {
		f       *fiefs.Fief
		was, to *fiefs.RuleSet
		by      fiefs.Approval
		want    error
	}{
		"tighter":                            {active, was, tighter, "", nil},
		"looser without an approval":         {active, was, looser, "", fiefs.ErrApprovalNeeded},
		"looser with one":                    {active, was, looser, "passkey-1", nil},
		"the first without an approval":      {active, none, was, "", fiefs.ErrApprovalNeeded},
		"the first with one":                 {active, none, was, "passkey-1", nil},
		"none any more":                      {active, was, none, "passkey-1", fiefs.ErrInvalidRuleSet},
		"in another currency than the lease": {active, was, &other, "passkey-1", fiefs.ErrInvalidRuleSet},
		"tighter while suspended":            {suspended, was, tighter, "", nil},
		"looser while suspended":             {suspended, was, looser, "passkey-1", fiefs.ErrNotActive},
		"tighter while proposed":             {proposed, was, tighter, "passkey-1", fiefs.ErrTransition},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := tt.f.ChangeRules(tt.was, tt.to, tt.by)
			if !errors.Is(err, tt.want) {
				t.Fatalf("ChangeRules: %v, want %v", err, tt.want)
			}
			if err == nil && (got.State != tt.f.State || got.Suspension != tt.f.Suspension) {
				t.Errorf("the fief is %s for %q, want it as it was", got.State, got.Suspension)
			}
		})
	}
}
