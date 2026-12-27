package ui

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"strings"
	"sync"
	"time"
)

// killProofs signs, for one session, that the core said that a kill stands. The page that says so
// while the core can't is reached by its address, and nobody may make one up that tells the owner of a
// stop that never was. The key lasts as long as the process, so another one takes no proof of this one.
type killProofs struct {
	once sync.Once
	key  [32]byte
}

// killProofFor is how long a proof is good: the core answers again long before, and by then the owner
// may have cleared the kill.
const killProofFor = 15 * time.Minute

// of returns the proof that the kill k stood when the core answered the session of token now.
func (p *killProofs) of(token string, k killOf, now time.Time) string {
	at := strconv.FormatInt(now.Unix(), 10)
	return at + "." + base64.RawURLEncoding.EncodeToString(p.mac(token, k, at))
}

// good reports whether proof is one of k for the session of token, and not too old now.
func (p *killProofs) good(proof, token string, k killOf, now time.Time) bool {
	at, signed, _ := strings.Cut(proof, ".")
	mac, err := base64.RawURLEncoding.DecodeString(signed)
	if err != nil || !hmac.Equal(mac, p.mac(token, k, at)) {
		return false
	}
	unix, err := strconv.ParseInt(at, 10, 64)
	return err == nil && now.Before(time.Unix(unix, 0).Add(killProofFor))
}

// mac signs the fields, each quoted so that none can run into the next.
func (p *killProofs) mac(token string, k killOf, at string) []byte {
	p.once.Do(func() { _, _ = rand.Read(p.key[:]) }) // it never fails
	h := hmac.New(sha256.New, p.key[:])
	for _, field := range []string{"openfief kill stands", token, k.Kind, k.ID, at} {
		_, _ = h.Write([]byte(strconv.Quote(field)))
	}
	return h.Sum(nil)
}
