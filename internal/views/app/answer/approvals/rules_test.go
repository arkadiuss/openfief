package approvals

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

// TestRuleTextsAreRead checks what the texts of a rule set and of a change of one say.
func TestRuleTextsAreRead(t *testing.T) {
	t.Parallel()
	want := RuleSet{
		Instruments: []Listed{{"PL0000000001", "AAA"}, {"PL0000000002", "B B"}}, Sides: []string{"buy", "sell"}, MaxNotional: Amount{"2000", "PLN"},
		Expires: time.Date(2026, time.December, 31, 12, 0, 0, 0, time.UTC), BandPercent: "10", MaxIntents: 100, Window: time.Hour, MinTurnover: Amount{"0", "PLN"},
	}
	if got, err := ReadRuleSet(ruleSetText); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("ReadRuleSet = %+v, %v; want %+v", got, err, want)
	}
	if seen, got, err := ReadRuleChange(ruleChangeText); err != nil || seen != 2 || !reflect.DeepEqual(got, want) {
		t.Errorf("ReadRuleChange = %d, %+v, %v; want 2 and %+v", seen, got, err, want)
	}
}

// TestRuleTextsHaveOneForm checks that a text of a rule set that the fiefs wouldn't write is
// refused in each content, and that the error quotes none of it (GR-12).
func TestRuleTextsHaveOneForm(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct{ old, with string }{
		"another format":               {"rule-set.v1", "rule-set.v2"},
		"a parameter it doesn't know":  {"sides=", "colour=red\nsides="},
		"a parameter left out":         {"sides=buy,sell\n", ""},
		"a parameter said twice":       {"sides=buy,sell\n", "sides=buy,sell\nsides=buy\n"},
		"more after it":                {"min_turnover=0 PLN\n", "min_turnover=0 PLN\nx"},
		"no end":                       {"min_turnover=0 PLN\n", "min_turnover=0 PLN"},
		"no instrument":                {"instruments=PL0000000001/AAA,PL0000000002/B B", "instruments="},
		"an instrument without symbol": {"PL0000000001/AAA", "PL0000000001/"},
		"an ISIN alone":                {"PL0000000001/AAA", "PL0000000001"},
		"a symbol with a space at end": {"/B B", "/B "},
		"a symbol that hides a sign":   {"/B B", "/B\u202eB"},
		"an instrument twice":          {"PL0000000002/B B", "PL0000000001/AAA"},
		"another order":                {"PL0000000001/AAA,PL0000000002/B B", "PL0000000002/B B,PL0000000001/AAA"},
		"another side":                 {"buy,sell", "buy,hold"},
		"the sides turned round":       {"buy,sell", "sell,buy"},
		"no side":                      {"buy,sell", ""},
		"a trailing zero":              {"=2000 PLN", "=2000.0 PLN"},
		"no currency":                  {"=2000 PLN", "=2000"},
		"another zone":                 {"12:00:00Z", "13:00:00+01:00"},
		"parts of a second":            {"12:00:00Z", "12:00:00.5Z"},
		"no such day":                  {"12-31", "12-32"},
		"a number that isn't one":      {"=10\n", "=ten\n"},
		"a leading zero":               {"=100\n", "=0100\n"},
		"a count below zero":           {"=100\n", "=-100\n"},
		"no window":                    {"=3600", "=0"},
		"a window without end":         {"=3600", "=9223372036854775807"},
	} {
		bad := strings.Replace(ruleSetText, tt.old, tt.with, 1)
		if bad == ruleSetText {
			t.Fatalf("%s changes nothing", name)
		}
		fief, change, again := newFief(), ruleChange(), reapproval()
		fief.RuleSet, change.Rules.Change, again.Rules.Now = bad, strings.Replace(ruleChangeText, ruleSetText, bad, 1), bad
		now := ruleChange()
		now.Rules.Now = bad
		_, err1 := Encode(fief)
		_, err2 := Encode(change)
		_, err3 := Encode(again)
		_, err4 := Encode(now)
		for i, err := range []error{err1, err2, err3, err4} {
			if !errors.Is(err, ErrContent) || strings.Contains(err.Error(), "PL000") {
				t.Errorf("%s in content %d: %v, want ErrContent that quotes nothing", name, i, err)
			}
		}
	}
	for name, text := range map[string]string{
		"no version seen":    strings.Replace(ruleChangeText, "seen=2\n", "", 1),
		"a version below 0":  strings.Replace(ruleChangeText, "seen=2", "seen=-2", 1),
		"another format":     strings.Replace(ruleChangeText, "change.v1", "change.v2", 1),
		"a rule set alone":   ruleSetText,
		"no rule set":        "fiefs.rule-change.v1\nseen=2\n",
		"nothing":            "",
		"nothing of its own": "\n",
	} {
		c := ruleChange()
		c.Rules.Change = text
		if _, err := Encode(c); !errors.Is(err, ErrContent) {
			t.Errorf("a change with %s: %v, want ErrContent", name, err)
		}
	}
	none := reapproval()
	none.Rules = Rules{}
	if _, err := Encode(none); !errors.Is(err, ErrContent) {
		t.Errorf("a reapproval without any rules: %v, want ErrContent", err)
	}
}
