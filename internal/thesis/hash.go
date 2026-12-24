package thesis

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
)

// textFormat names the way SHA256 writes a draft down. Another way gets another name,
// so no hash of one is ever taken for one of the other.
const textFormat = "openfief.thesis.text.v1"

// SHA256 returns the SHA-256 of what d says, in lower-case hexadecimal: every field of
// it, each text with its length before it and each list with its number of items, so no
// two drafts that differ anywhere are written down the same. The owner's approval of a
// new fief signs it (D-244), and it is worked out again from the stored version when
// the approval is taken, so it must never change for a stored draft.
func (d *Draft) SHA256() string {
	h := sha256.New()
	text := func(s string) { h.Write([]byte(strconv.Itoa(len(s)) + ":" + s)) } // a hash never fails
	list := func(items []string) {
		text(strconv.Itoa(len(items)))
		for _, it := range items {
			text(it)
		}
	}
	text(textFormat)
	text(d.Statement)
	list(d.Instruments)
	text(string(d.Horizon))
	list(d.Invalidation)
	list(d.Sources)
	return hex.EncodeToString(h.Sum(nil))
}
