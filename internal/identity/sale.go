package identity

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// saleChallengeV1 names the encoding of what the owner signs to sell what fiefs hold
// (signingChallenge).
const saleChallengeV1 = "openfief.sale.v1"

// SaleOrder is the owner's sale of what fiefs hold as they sign it with a passkey, before anything
// is sold (D-266, D-271): the percentage and the holdings they were shown, not the prices beside
// them. The fiefs and execution contexts own what it means; here it is only what is signed.
type SaleOrder struct {
	// Session is the owner session it is given in, and Origin where.
	Session SessionID
	Origin  Origin
	// BelowPercent is how far below its latest quote each holding may sell, in percent, as the
	// shortest decimal.
	BelowPercent string
	// Holdings are what is sold, in the order they were shown.
	Holdings []SaleOrderHolding
	// ExpiresAt is when the signature comes too late.
	ExpiresAt time.Time
}

// SaleOrderHolding is a fief's holding as the owner was shown it. Every number is the shortest
// decimal.
type SaleOrderHolding struct {
	Fief   string `json:"fief"`
	ISIN   string `json:"isin"`
	Symbol string `json:"symbol"`
	Units  string `json:"units"`
	// Pricing says how it is priced: fiefs.SalePricing's words.
	Pricing string `json:"pricing"`
	// Price and Currency are the price the owner gave it, both empty when they gave none.
	Price    string `json:"price,omitempty"`
	Currency string `json:"currency,omitempty"`
}

// texts are the parts of the holding, in the order they are signed.
func (h *SaleOrderHolding) texts() []string {
	return []string{h.Fief, h.ISIN, h.Symbol, h.Units, h.Pricing, h.Price, h.Currency}
}

// ValidateContent returns nil for a sale of at least one holding that names every part of each, and
// otherwise an error wrapping ErrInvalidSigning.
func (s *SaleOrder) ValidateContent() error {
	if !signable(s.BelowPercent) || len(s.Holdings) == 0 {
		return fmt.Errorf("%w: a sale names its percentage and what it sells", ErrInvalidSigning)
	}
	for i := range s.Holdings {
		if err := s.Holdings[i].validate(); err != nil {
			return err
		}
	}
	return nil
}

// validate returns nil for a holding that names every part, and otherwise an error wrapping
// ErrInvalidSigning.
func (h *SaleOrderHolding) validate() error {
	needed := []string{h.Fief, h.ISIN, h.Symbol, h.Units, h.Pricing}
	if slices.ContainsFunc(needed, func(s string) bool { return !signable(s) }) {
		return fmt.Errorf("%w: a sale names each holding, its fief, its units and how it is priced", ErrInvalidSigning)
	}
	if (h.Price != "" || h.Currency != "") && (!signable(h.Price) || !signable(h.Currency)) {
		return fmt.Errorf("%w: a holding's price has a currency", ErrInvalidSigning)
	}
	return nil
}

// signable reports a text that names something: not empty, and one no other bytes read the same as.
func signable(s string) bool {
	return s != "" && utf8.ValidString(s) && !strings.ContainsRune(s, 0)
}

// Challenge returns the WebAuthn challenge the owner's passkey signs to sell: the SHA-256 of the
// encoding's name, the session, the origin, the percentage, how many holdings there are and the
// fief, ISIN, symbol, units, pricing, price and currency of each, the expiry and nonce, encoded as
// PasskeyEnrollment.Challenge's.
func (s *SaleOrder) Challenge(nonce []byte) ([]byte, error) {
	if s.Session == "" || s.Origin.IsZero() || s.ExpiresAt.IsZero() {
		return nil, fmt.Errorf("%w: a sale has a session, an origin and an expiry", ErrInvalidSigning)
	}
	if err := s.ValidateContent(); err != nil {
		return nil, err
	}
	parts := [][]byte{
		[]byte(s.Session), []byte(s.Origin.String()), []byte(s.BelowPercent), strconv.AppendInt(nil, int64(len(s.Holdings)), signingDecimal),
	}
	for i := range s.Holdings {
		for _, text := range s.Holdings[i].texts() {
			parts = append(parts, []byte(text))
		}
	}
	return signingChallenge(saleChallengeV1, nonce, append(parts, signedTime(s.ExpiresAt))...)
}
