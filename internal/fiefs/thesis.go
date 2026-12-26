package fiefs

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// ThesisVersion is the text of a thesis a fief is approved with: its version's number
// and the hash of its text, which the owner signs with the rest (D-244). The fief keeps
// both as what the owner read, and follows the thesis as it is now.
type ThesisVersion struct {
	// Number is the version's number, from 1.
	Number int
	// SHA256 is the SHA-256 of the version's text, in lower-case hexadecimal. The
	// thesis context says how a text is hashed.
	SHA256 string
}

// Check fails with ErrInvalidFief unless v names a version and a text's hash.
func (v ThesisVersion) Check() error {
	hash, err := hex.DecodeString(v.SHA256)
	if v.Number < 1 || err != nil || len(hash) != sha256.Size || hex.EncodeToString(hash) != v.SHA256 {
		return fmt.Errorf("%w: it names no version of a thesis", ErrInvalidFief)
	}
	return nil
}
