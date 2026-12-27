package approvals

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func leaseChange() LeaseChange {
	return LeaseChange{
		Fief: "fief-1", Agent: "agent-1", Sleeve: "sleeve-1", Thesis: Thesis{ID: "a1", Version: 3, SHA256: strings.Repeat("0a", 32)}, Account: "account-1",
		From: Amount{Amount: "5000", Currency: "PLN"}, To: Amount{Amount: "6000.5", Currency: "PLN"},
		Mode: "autotrade", Gains: "compound", Ceiling: &Amount{Amount: "9000", Currency: "PLN"},
	}
}

func modeChange() ModeChange {
	l := leaseChange()
	return ModeChange{Fief: l.Fief, Agent: l.Agent, Sleeve: l.Sleeve, Thesis: l.Thesis, Account: l.Account, From: "approve_each", To: "autotrade", Gains: "sweep", Lease: &l.From}
}

func agentPlugin() AgentPlugin {
	return AgentPlugin{UID: "uid-1", Image: `"registry.example/agent:1"`, Installed: "2026-11-01T09:00:00Z"}
}

func newFief() NewFief {
	l := leaseChange()
	return NewFief{
		Fief: l.Fief, Agent: l.Agent, Plugin: agentPlugin(), Sleeve: l.Sleeve, Thesis: l.Thesis, Account: l.Account, Lease: l.From,
		Mode: "approve_each", Gains: "compound", Ceiling: &Amount{Amount: "9000", Currency: "PLN"}, DrawdownLimit: "20", RuleSet: ruleSetText,
	}
}

// ruleSetText and ruleChangeText are texts as the fiefs write them.
const (
	ruleSetText    = "fiefs.rule-set.v1\ninstruments=PL0000000001/AAA,PL0000000002/B B\nsides=buy,sell\nmax_notional=2000 PLN\nexpires=2026-12-31T12:00:00Z\nband_percent=10\nmax_intents=100\nwindow_seconds=3600\nmin_turnover=0 PLN\n"
	ruleChangeText = "fiefs.rule-change.v1\nseen=2\n" + ruleSetText
)

// inJSON is a text as a content has it.
func inJSON(s string) string { return strings.ReplaceAll(s, "\n", `\n`) }

func ruleChange() RuleChange {
	l := leaseChange()
	return RuleChange{
		Fief: l.Fief, Agent: l.Agent, Sleeve: l.Sleeve, Thesis: l.Thesis, Account: l.Account, Mode: l.Mode,
		Rules: Rules{Now: strings.Replace(ruleSetText, "=2000", "=1000", 1), Change: ruleChangeText},
	}
}

func settingsChange() SettingsChange {
	l := leaseChange()
	return SettingsChange{
		Fief: l.Fief, Agent: l.Agent, Sleeve: l.Sleeve, Thesis: l.Thesis, Account: l.Account, Mode: l.Mode, Lease: &l.From,
		Was: Settings{Gains: "sweep", DrawdownLimit: "20"}, To: Settings{Gains: "compound", Ceiling: l.Ceiling, DrawdownLimit: "15"},
	}
}

func reapproval() Reapproval {
	l, pln := leaseChange(), func(n string) Amount { return Amount{Amount: n, Currency: "PLN"} }
	ceiling := pln("9000")
	return Reapproval{
		Fief: l.Fief, Agent: l.Agent, Plugin: agentPlugin(), Sleeve: l.Sleeve, Thesis: l.Thesis, Account: l.Account,
		Suspension: Suspension{Cause: "lease_breach", Change: 14, Breaches: 2, Differences: 3, Kills: 4, Compared: "2026-12-01T08:30:00Z", Standing: []Difference{
			{Kind: "missing_units", Intent: `""`, Order: `""`, ISIN: "PL0000000001", Symbol: `"AAA"`, Short: "1"},
			{Kind: "other_terms", Intent: `"buy-2"`, Order: `""`, ISIN: "PL0000000001", Symbol: `"AAA"`, Units: "4", Limit: &ceiling},
		}}, Lease: l.From,
		Was:   Autonomy{Mode: "autotrade", Gains: "compound", Ceiling: &ceiling, DrawdownLimit: "20"},
		To:    Autonomy{Mode: "approve_each", Gains: "sweep", DrawdownLimit: "30"},
		Worth: Worth{Oldest: "2026-11-30", Peak: pln("5600"), Value: pln("4900"), Fall: "12.5"}, RestoreExitReserve: true, Rules: Rules{Now: ruleSetText},
		SettledOrders: []SettledOrder{{Intent: `"buy-1"`, Side: "buy", ISIN: "PL0000000001", Symbol: `"AAA"`, Units: "5", Filled: "3", Limit: pln("100")}},
		AnsweredFills: []AnsweredFill{{Fill: `"exec-1"`, Order: `"order-1"`, Account: `"account-1"`, Side: "", ISIN: "", Symbol: `""`, Units: "1", Price: pln("101")}},
	}
}

// The bytes of a content in each format. An open request keeps the ones it was made with,
// so a test that needs another text here needs another format.
const (
	newFiefText = `{"fief":"fief-1","agent":"agent-1","agentPlugin":{"uid":"uid-1","imageQuoted":"\"registry.example/agent:1\"","installedAt":"2026-11-01T09:00:00Z"},"sleeve":"sleeve-1","thesis":{"id":"a1","version":3,"textSha256":"0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a"},` +
		`"account":"account-1","lease":{"amount":"5000","currency":"PLN"},"mode":"approve_each","gains":"compound","ceiling":{"amount":"9000","currency":"PLN"},"drawdownLimitPercent":"20","ruleSet":"`
	leaseText = `{"fief":"fief-1","agent":"agent-1","sleeve":"sleeve-1","thesis":{"id":"a1","version":3,"textSha256":"0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a"},` +
		`"account":"account-1","from":{"amount":"5000","currency":"PLN"},"to":{"amount":"6000.5","currency":"PLN"},"mode":"autotrade","gains":"compound","ceiling":{"amount":"9000","currency":"PLN"}}`
	modeText = `{"fief":"fief-1","agent":"agent-1","sleeve":"sleeve-1","thesis":{"id":"a1","version":3,"textSha256":"0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a"},` +
		`"account":"account-1","from":"approve_each","to":"autotrade","gains":"sweep","lease":{"amount":"5000","currency":"PLN"},"ceiling":null}`
	rulesText = `{"fief":"fief-1","agent":"agent-1","sleeve":"sleeve-1","thesis":{"id":"a1","version":3,"textSha256":"0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a"},` +
		`"account":"account-1","mode":"autotrade","rules":{"now":"WAS","change":"CHANGE"}}`
	settingsText = `{"fief":"fief-1","agent":"agent-1","sleeve":"sleeve-1","thesis":{"id":"a1","version":3,"textSha256":"0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a"},` +
		`"account":"account-1","mode":"autotrade","lease":{"amount":"5000","currency":"PLN"},"was":{"gains":"sweep","ceiling":null,"drawdownLimitPercent":"20"},` +
		`"to":{"gains":"compound","ceiling":{"amount":"9000","currency":"PLN"},"drawdownLimitPercent":"15"}}`
	reapprovalText = `{"fief":"fief-1","agent":"agent-1","agentPlugin":{"uid":"uid-1","imageQuoted":"\"registry.example/agent:1\"","installedAt":"2026-11-01T09:00:00Z"},"sleeve":"sleeve-1","thesis":{"id":"a1","version":3,"textSha256":"0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a0a"},` +
		`"account":"account-1","suspension":{"cause":"lease_breach","fiefChange":14,"breaches":2,"differences":3,` +
		`"comparedAt":"2026-12-01T08:30:00Z","standingDifferences":[{"kind":"missing_units","intentQuoted":"\"\"","orderQuoted":"\"\"","isin":"PL0000000001","symbolQuoted":"\"AAA\"","currency":"","brokerHasLess":"1","orderUnits":"","orderLimit":null},` +
		`{"kind":"other_terms","intentQuoted":"\"buy-2\"","orderQuoted":"\"\"","isin":"PL0000000001","symbolQuoted":"\"AAA\"","currency":"","brokerHasLess":"","orderUnits":"4","orderLimit":{"amount":"9000","currency":"PLN"}}],"kills":4},"lease":{"amount":"5000","currency":"PLN"},` +
		`"was":{"mode":"autotrade","gains":"compound","ceiling":{"amount":"9000","currency":"PLN"},"drawdownLimitPercent":"20"},` +
		`"to":{"mode":"approve_each","gains":"sweep","ceiling":null,"drawdownLimitPercent":"30"},` +
		`"worth":{"oldestPrice":"2026-11-30","peak":{"amount":"5600","currency":"PLN"},"value":{"amount":"4900","currency":"PLN"},"fallPercent":"12.5"},` +
		`"topUp":null,"restoreExitReserve":true,"rules":{"now":"RULES","change":""},` +
		`"settledOrders":[{"intentQuoted":"\"buy-1\"","side":"buy","isin":"PL0000000001","symbolQuoted":"\"AAA\"","units":"5","filledUnits":"3","limit":{"amount":"100","currency":"PLN"}}],` +
		`"answeredFills":[{"fillQuoted":"\"exec-1\"","orderQuoted":"\"order-1\"","accountQuoted":"\"account-1\"","side":"","isin":"","symbolQuoted":"\"\"","units":"1","price":{"amount":"101","currency":"PLN"}}]}`
)

// checkText checks that v is written as text, and that text reads and is written as itself.
func checkText[T Content](t *testing.T, v T, text string) {
	t.Helper()
	if got, err := Encode(v); err != nil || string(got) != text {
		t.Errorf("Encode = %s, %v\nwant %s", got, err, text)
	}
	back, err := Decode[T]([]byte(text))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if again, err := Encode(back); err != nil || string(again) != text {
		t.Errorf("read and written again it is %s, %v", again, err)
	}
}

// TestFormatsStay checks the exact text of each format.
func TestFormatsStay(t *testing.T) {
	t.Parallel()
	newFiefText := newFiefText + inJSON(ruleSetText) + `"}`
	checkText(t, newFief(), newFiefText)
	checkText(t, leaseChange(), leaseText)
	checkText(t, modeChange(), modeText)
	checkText(t, ruleChange(), strings.NewReplacer("WAS", inJSON(ruleChange().Rules.Now), "CHANGE", inJSON(ruleChangeText)).Replace(rulesText))
	checkText(t, settingsChange(), settingsText)
	checkText(t, reapproval(), strings.Replace(reapprovalText, "RULES", inJSON(ruleSetText), 1))
	sweeps := newFief()
	sweeps.Gains, sweeps.Ceiling = "sweep", nil
	checkText(t, sweeps, strings.Replace(strings.Replace(newFiefText, "compound", "sweep", 1), `{"amount":"9000","currency":"PLN"}`, "null", 1))
}

// TestNoPartHidesOrFakesAnother puts into each ID and word of each content what a page
// would show as a line of its own, or not at all: neither side takes it.
func TestNoPartHidesOrFakesAnother(t *testing.T) {
	t.Parallel()
	for _, bad := range []string{"", " ", "x\nNew lease: 1 PLN", "x\ty", "x\x00", "x\u200b", "x\u202ey", "\u0430gent", "x y", "x\u2028y", "-x"} {
		refuseIn(t, newFief(), bad)
		refuseIn(t, leaseChange(), bad)
		refuseIn(t, modeChange(), bad)
		refuseIn(t, ruleChange(), bad)
		refuseIn(t, settingsChange(), bad)
		refuseIn(t, reapproval(), bad)
	}
}

// refuseIn checks that whole isn't written with bad in any one of its texts, nor read.
func refuseIn[T Content](t *testing.T, whole T, bad string) {
	t.Helper()
	texts := 0
	for f, v := range reflect.ValueOf(whole).Fields() {
		path := []int{f.Index[0]}
		if f.Name == "Thesis" {
			path = append(path, 0) // its ID
		} else if v.Kind() != reflect.String {
			continue
		}
		texts++
		changed := reflect.New(reflect.TypeFor[T]()).Elem()
		changed.Set(reflect.ValueOf(whole))
		changed.FieldByIndex(path).SetString(bad)
		if _, err := Encode(changed.Interface().(T)); !errors.Is(err, ErrContent) { //nolint:forcetypeassert,errcheck // it was made as a T
			t.Errorf("%T with %q as its %s: %v, want ErrContent", whole, bad, f.Name, err)
		}
		raw, err := json.Marshal(changed.Interface())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Decode[T](raw); !errors.Is(err, ErrContent) {
			t.Errorf("reading %T with %q as its %s: %v, want ErrContent", whole, bad, f.Name, err)
		}
	}
	if texts < 5 {
		t.Errorf("%T: only %d texts were tried", whole, texts)
	}
}

// TestLeaseNamesTheAgentsInstall checks that no approval that leases a fief to an agent leaves
// open which install of its plugin that is, or says it in two ways.
func TestLeaseNamesTheAgentsInstall(t *testing.T) {
	t.Parallel()
	for name, edit := range map[string]func(*AgentPlugin){
		"no install":         func(p *AgentPlugin) { *p = AgentPlugin{} },
		"no UID":             func(p *AgentPlugin) { p.UID = "" },
		"a UID of two lines": func(p *AgentPlugin) { p.UID = "uid\n1" },
		"no image":           func(p *AgentPlugin) { p.Image = `""` },
		"an unquoted image":  func(p *AgentPlugin) { p.Image = "registry.example/agent:1" },
		"no time":            func(p *AgentPlugin) { p.Installed = "" },
		"the first moment":   func(p *AgentPlugin) { p.Installed = "0001-01-01T00:00:00Z" },
		"another zone":       func(p *AgentPlugin) { p.Installed = "2026-11-01T10:00:00+01:00" },
	} {
		f, again := newFief(), reapproval()
		edit(&f.Plugin)
		edit(&again.Plugin)
		if _, err := Encode(f); !errors.Is(err, ErrContent) {
			t.Errorf("a new fief with %s: %v, want ErrContent", name, err)
		}
		if _, err := Encode(again); !errors.Is(err, ErrContent) {
			t.Errorf("a reapproval with %s: %v, want ErrContent", name, err)
		}
	}
}

// TestModeChangeNamesTheLeaseOrItsCeiling checks that a mode change names one of the two,
// so that the owner reads one most money it is about.
func TestModeChangeNamesTheLeaseOrItsCeiling(t *testing.T) {
	t.Parallel()
	both, none := modeChange(), modeChange()
	both.Ceiling, none.Lease = both.Lease, nil
	for name, c := range map[string]ModeChange{"both": both, "neither": none} {
		if _, err := Encode(c); !errors.Is(err, ErrContent) {
			t.Errorf("with %s: %v, want ErrContent", name, err)
		}
	}
}

// TestSettingsChangeNamesTheLeaseOrItsCeiling checks that looser settings come with one of the two, so
// that the owner reads one most money they are about.
func TestSettingsChangeNamesTheLeaseOrItsCeiling(t *testing.T) {
	t.Parallel()
	both, none := settingsChange(), settingsChange()
	both.Was.Ceiling, none.Lease = both.Lease, nil
	for name, c := range map[string]SettingsChange{"both": both, "neither": none} {
		if _, err := Encode(c); !errors.Is(err, ErrContent) {
			t.Errorf("with %s: %v, want ErrContent", name, err)
		}
	}
}

// TestDecodeRefusesAnyOtherText checks that a text which isn't the one form of its content is
// refused, and that the error quotes none of it (GR-12).
func TestDecodeRefusesAnyOtherText(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct{ old, with string }{
		"a field it doesn't know":   {`"to":{`, `"note":"x","to":{`},
		"a field said twice":        {`"to":{`, `"to":{"amount":"1","currency":"PLN"},"to":{`},
		"a field left out":          {`"account":"account-1",`, ``},
		"another case":              {`"account"`, `"Account"`},
		"a space":                   {`"account":`, `"account": `},
		"more after it":             {`"}}`, `"}} `},
		"an escaped letter":         {`agent-1`, `\u0061gent-1`},
		"a trailing zero":           {`6000.5`, `6000.50`},
		"an exponent":               {`"5000"`, `"5E3"`},
		"a number that isn't text":  {`"5000"`, `5000`},
		"no number":                 {`"5000"`, `"lots"`},
		"no currency":               {`"PLN"`, `""`},
		"a currency in lower case":  {`"PLN"`, `"pln"`},
		"an empty agent":            {`"agent-1"`, `""`},
		"no version":                {`"version":3`, `"version":0`},
		"half a version":            {`"version":3`, `"version":3.5`},
		"no hash":                   {strings.Repeat("0a", 32), ``},
		"a short hash":              {strings.Repeat("0a", 32), strings.Repeat("0a", 31)},
		"a hash in upper case":      {strings.Repeat("0a", 32), strings.Repeat("0A", 32)},
		"nothing at all":            {leaseText, ``},
		"null":                      {leaseText, `null`},
		"text far beyond its limit": {`account-1`, strings.Repeat("a", MaxContent)},
	} {
		text := strings.Replace(leaseText, tt.old, tt.with, 1)
		if text == leaseText {
			t.Fatalf("%s: the text is unchanged", name)
		}
		_, err := Decode[LeaseChange]([]byte(text))
		if !errors.Is(err, ErrContent) {
			t.Errorf("with %s: %v, want ErrContent", name, err)
			continue
		}
		if strings.Contains(err.Error(), "5000") || strings.Contains(err.Error(), "agent-1") {
			t.Errorf("with %s the error quotes the content: %v", name, err)
		}
	}
	if _, err := Decode[ModeChange]([]byte(leaseText)); !errors.Is(err, ErrContent) {
		t.Errorf("a lease change read as a mode change: %v, want ErrContent", err)
	}
	for _, old := range []string{`"mode":"approve_each"`, `"gains":"compound"`, `"drawdownLimitPercent":"20"`} {
		name, _, _ := strings.Cut(old, ":")
		if _, err := Decode[NewFief]([]byte(strings.Replace(newFiefText, old, name+`:""`, 1))); !errors.Is(err, ErrContent) {
			t.Errorf("a new fief with an empty %s: %v, want ErrContent", name, err)
		}
	}
}
