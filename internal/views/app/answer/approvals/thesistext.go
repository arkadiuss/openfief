package approvals

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
)

// thesisTextFormat names the way ThesisText.SHA256 writes a text down.
const thesisTextFormat = "openfief.thesis.text.v1"

// ThesisText is what one version of a thesis says, as the page shows it to the owner who
// signs its hash.
type ThesisText struct {
	Statement   string
	Instruments []string
	// Horizon is long_term or short_term.
	Horizon      string
	Invalidation []string
	Sources      []string
}

// SHA256 returns the hash that Thesis.SHA256 holds of this text, worked out as the core
// does it (thesis.Draft.SHA256), which a test compares: the page takes nobody's word that
// a text is the one the owner signs.
func (t *ThesisText) SHA256() string {
	h := sha256.New()
	write := func(s string) { h.Write([]byte(strconv.Itoa(len(s)) + ":" + s)) } // a hash never fails
	list := func(items []string) {
		write(strconv.Itoa(len(items)))
		for _, it := range items {
			write(it)
		}
	}
	write(thesisTextFormat)
	write(t.Statement)
	list(t.Instruments)
	write(t.Horizon)
	list(t.Invalidation)
	list(t.Sources)
	return hex.EncodeToString(h.Sum(nil))
}
