package fiefs_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// thesisText is a version of a thesis that a fief is approved with.
func thesisText() fiefs.ThesisVersion {
	return fiefs.ThesisVersion{Number: 1, SHA256: strings.Repeat("0a", 32)}
}

// TestApprovalNamesTheThesisVersion checks that a fief is approved with a version of its
// thesis and the hash of that version's text, or not at all.
func TestApprovalNamesTheThesisVersion(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		edit func(*fiefs.ThesisVersion)
		want error
	}{
		"both":              {func(*fiefs.ThesisVersion) {}, nil},
		"none":              {func(v *fiefs.ThesisVersion) { *v = fiefs.ThesisVersion{} }, fiefs.ErrInvalidFief},
		"no number":         {func(v *fiefs.ThesisVersion) { v.Number = 0 }, fiefs.ErrInvalidFief},
		"no hash":           {func(v *fiefs.ThesisVersion) { v.SHA256 = "" }, fiefs.ErrInvalidFief},
		"half a hash":       {func(v *fiefs.ThesisVersion) { v.SHA256 = v.SHA256[:32] }, fiefs.ErrInvalidFief},
		"a hash in capital": {func(v *fiefs.ThesisVersion) { v.SHA256 = strings.ToUpper(v.SHA256) }, fiefs.ErrInvalidFief},
		"no hash at all":    {func(v *fiefs.ThesisVersion) { v.SHA256 = strings.Repeat("zz", 32) }, fiefs.ErrInvalidFief},
	} {
		terms := fiefs.Terms{
			Approval: "passkey-0", Account: "account-1", Connection: fiefs.ConnectionTrading,
			Mode: fiefs.ModeApproveEach, DrawdownLimit: percent(50), Thesis: thesisText(),
		}
		tt.edit(&terms.Thesis)
		if _, err := fiefIn(t, fiefs.StateProposed).Approve(&terms); !errors.Is(err, tt.want) {
			t.Errorf("approving with %s: %v, want %v", name, err, tt.want)
		}
	}
}
