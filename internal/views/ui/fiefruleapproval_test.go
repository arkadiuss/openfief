package ui

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// signedRuleSet is the text of a rule set of two instruments, with the lines given in
// place of its own.
func signedRuleSet(lines ...string) string {
	out := []string{
		"fiefs.rule-set.v1", "instruments=PL0000000001/AAA,PL0000000002/B&B", "sides=buy,sell", "max_notional=2000 PLN", "expires=2026-12-31T12:00:00Z",
		"band_percent=10", "max_intents=7", "window_seconds=3600", "min_turnover=1000 PLN", "",
	}
	for _, l := range lines {
		name, _, _ := strings.Cut(l, "=")
		for i := range out {
			if l != "" && strings.HasPrefix(out[i], name+"=") {
				out[i] = l
			}
		}
	}
	return strings.Join(out, "\n")
}

func signedLooserRules() approvals.RuleChange {
	return approvals.RuleChange{
		Fief: "fief-1", Agent: "agent-1", Sleeve: "sleeve-1", Thesis: signedThesis(), Account: "account-1", Mode: "autotrade",
		Rules: approvals.Rules{Now: signedRuleSet(), Change: "fiefs.rule-change.v1\nseen=3\n" + signedRuleSet("max_notional=3000 PLN")},
	}
}

// otherRules are other values of each line of a rule set's text.
func otherRules() []string {
	return []string{
		"instruments=PL0000000001/AAA,PL0000000002/BBC", "instruments=PL0000000001/AAA,PL0000000003/B&B", "instruments=PL0000000001/AAA",
		"sides=buy", "sides=sell", "max_notional=2000.01 PLN", "max_notional=2000 EUR", "expires=2026-12-31T12:00:01Z", "band_percent=10.5",
		"max_intents=1", "window_seconds=3601", "window_seconds=60", "min_turnover=1001 PLN", "min_turnover=0 PLN",
	}
}

// TestRulesSayAllThatIsSigned changes each part of a looser rule set, and each line of the
// rule set in each content that has one, and checks that the words change with it (D-244).
func TestRulesSayAllThatIsSigned(t *testing.T) {
	t.Parallel()
	checkEveryPartSaid(t, approvals.KindRuleChange, signedLooserRules(), map[string]any{
		"Fief": "fief-2", "Agent": "agent-2", "Sleeve": "sleeve-2", "Account": "account-2", "Mode": "approve_each",
		"Thesis.ID": "00000000000000a2", "Thesis.Version": 4, "Thesis.SHA256": strings.Repeat("0b", 32),
		"Rules.Now": signedRuleSet("max_intents=9"), "Rules.Change": "fiefs.rule-change.v1\nseen=4\n" + signedRuleSet("max_notional=3000 PLN"),
	})
	fief, change, again := signedNewFief(), signedLooserRules(), signedReapproval()
	saidOfFief, _ := wordsOf(t, approvals.KindNewFief, fief)
	saidOfChange, _ := wordsOf(t, approvals.KindRuleChange, change)
	saidOfAgain, _ := wordsOf(t, approvals.KindReapproval, again)
	seen := map[string]bool{}
	for _, line := range otherRules() {
		fief.RuleSet, change.Rules.Now, again.Rules.Change = signedRuleSet(line), signedRuleSet(line), "fiefs.rule-change.v1\nseen=3\n"+signedRuleSet(line)
		ofFief, ok1 := wordsOf(t, approvals.KindNewFief, fief)
		ofChange, ok2 := wordsOf(t, approvals.KindRuleChange, change)
		ofAgain, ok3 := wordsOf(t, approvals.KindReapproval, again)
		if !ok1 || !ok2 || !ok3 || reflect.DeepEqual(ofFief, saidOfFief) || reflect.DeepEqual(ofChange, saidOfChange) || reflect.DeepEqual(ofAgain, saidOfAgain) {
			t.Errorf("the views say the same with %s", line)
		}
		name, _, _ := strings.Cut(line, "=")
		seen[name] = true
	}
	if len(seen) != 8 {
		t.Errorf("the test changes %v, want each of the 8 parameters", slices.Sorted(maps.Keys(seen)))
	}
}

// TestRuleChangeInWords checks how the words set the new rules against those there were:
// each instrument that comes, stays and goes, and a fief that had none that hold.
func TestRuleChangeInWords(t *testing.T) {
	t.Parallel()
	c := signedLooserRules()
	c.Rules.Change = "fiefs.rule-change.v1\nseen=3\n" + signedRuleSet("instruments=PL0000000001/AAA,PL0000000003/CCC", "sides=buy", "min_turnover=0 PLN")
	words, _ := wordsOf(t, approvals.KindRuleChange, c)
	for _, want := range []ApprovalFact{
		{"Its rules so far", "Version 3 of them, which you saw"},
		{"Instrument it may trade", `PL0000000001 ("AAA") (as before)`},
		{"Instrument it may trade", `PL0000000003 ("CCC"). Before: not allowed`},
		{"Instrument it may no longer trade", `PL0000000002 ("B&B")`},
		{"Sides", "Its agent can only buy. Before: Its agent can buy and sell"},
		{"Largest order", "2000 PLN at its limit price (as before)"},
		{"Turnover of an instrument", "Not looked at: you set the least at 0 PLN. Before: At least 1000 PLN a day on average over the last 20 trading days"},
	} {
		if !slices.Contains(words.Facts, want) {
			t.Errorf("the view doesn't say %+v:\n%+v", want, words.Facts)
		}
	}
	for seen, want := range map[string]string{
		"seen=0": "None that hold, so its agent can send no orders",
		"seen=2": "None that hold, so its agent can send no orders. Version 2 of them holds no longer or can't be read",
	} {
		c.Rules = approvals.Rules{Change: "fiefs.rule-change.v1\n" + seen + "\n" + signedRuleSet()}
		words, _ = wordsOf(t, approvals.KindRuleChange, c)
		if !slices.Contains(words.Facts, ApprovalFact{"Its rules so far", want}) || !slices.Contains(words.Facts, ApprovalFact{"Instrument it may trade", `PL0000000001 ("AAA")`}) {
			t.Errorf("without rules that hold, and %s, the view says %+v", seen, words.Facts)
		}
	}
	c.Mode = "yolo"
	if words, ok := wordsOf(t, approvals.KindRuleChange, c); ok {
		t.Errorf("in an unknown mode the view says %+v", words)
	}
}
