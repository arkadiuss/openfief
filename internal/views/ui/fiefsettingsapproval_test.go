package ui

import (
	"slices"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// signedLooserSettings has the gains of a fief compound and narrows its drawdown limit.
func signedLooserSettings() approvals.SettingsChange {
	return approvals.SettingsChange{
		Fief: "fief-1", Agent: "agent-1", Sleeve: "sleeve-1", Thesis: signedThesis(), Account: "account-1", Mode: "autotrade",
		Lease: &approvals.Amount{Amount: "5000", Currency: "PLN"},
		Was:   approvals.Settings{Gains: "sweep", DrawdownLimit: "20"},
		To:    approvals.Settings{Gains: "compound", Ceiling: &approvals.Amount{Amount: "9000", Currency: "PLN"}, DrawdownLimit: "15"},
	}
}

// signedHigherCeiling raises the ceiling of a fief whose gains compound, and widens its limit.
func signedHigherCeiling() approvals.SettingsChange {
	c := signedLooserSettings()
	c.Lease, c.Was, c.To.DrawdownLimit = nil, approvals.Settings{Gains: "compound", Ceiling: &approvals.Amount{Amount: "6000", Currency: "PLN"}, DrawdownLimit: "20"}, "30"
	return c
}

// TestSettingsSayAllThatIsSigned changes each part of looser settings and checks that the words
// change with it (D-244).
func TestSettingsSayAllThatIsSigned(t *testing.T) {
	t.Parallel()
	others := func(more ...string) map[string]any {
		out := map[string]any{
			"Fief": "fief-2", "Agent": "agent-2", "Sleeve": "sleeve-2", "Account": "account-2", "Mode": "approve_each",
			"Thesis.ID": "00000000000000a2", "Thesis.Version": 4, "Thesis.SHA256": strings.Repeat("0b", 32),
			"Was.Gains": "none", "Was.DrawdownLimit": "21", "To.Gains": "sweep", "To.DrawdownLimit": "16", "To.Ceiling.Amount": "9000.01", "To.Ceiling.Currency": "EUR",
		}
		for _, money := range more {
			out[money+".Amount"], out[money+".Currency"] = "5000.01", "EUR"
		}
		return out
	}
	checkEveryPartSaid(t, approvals.KindSettingsChange, signedLooserSettings(), others("Lease"), "Was.Ceiling.Amount", "Was.Ceiling.Currency")
	checkEveryPartSaid(t, approvals.KindSettingsChange, signedHigherCeiling(), others("Was.Ceiling"), "Lease.Amount", "Lease.Currency")
}

// TestSettingsChangeInWords checks that each setting is said beside what it was, and that only a
// narrower drawdown limit is said to suspend a fief that is past it.
func TestSettingsChangeInWords(t *testing.T) {
	t.Parallel()
	const suspends = "it is suspended at once"
	words, ok := wordsOf(t, approvals.KindSettingsChange, signedLooserSettings())
	if !ok || !strings.Contains(words.Does, suspends) {
		t.Errorf("with a narrower limit the view says %+v", words)
	}
	if want := (ApprovalFact{limitLabel, changedWords("20% below its highest value", "15% below its highest value")}); !slices.Contains(words.Facts, want) {
		t.Errorf("the view doesn't say %+v:\n%+v", want, words.Facts)
	}
	if words, ok = wordsOf(t, approvals.KindSettingsChange, signedHigherCeiling()); !ok || strings.Contains(words.Does, suspends) {
		t.Errorf("with a wider limit the view says %+v", words)
	}
	c := signedLooserSettings()
	c.Mode = "yolo"
	if words, ok := wordsOf(t, approvals.KindSettingsChange, c); ok {
		t.Errorf("in an unknown mode the view says %+v", words)
	}
}
