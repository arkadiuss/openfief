package identity

import (
	"bytes"
	"errors"
	"fmt"
	"time"
)

// Errors about enrollment codes and ceremonies.
var (
	// ErrMalformedEnrollmentCode reports text that is not an enrollment code.
	ErrMalformedEnrollmentCode = errors.New("malformed enrollment code")
	// ErrEnrollmentCodeUsed reports an enrollment code that was used.
	ErrEnrollmentCodeUsed = errors.New("enrollment code already used")
	// ErrEnrollmentCodeCancelled reports an enrollment code the owner
	// cancelled before it was used.
	ErrEnrollmentCodeCancelled = errors.New("enrollment code cancelled")
	// ErrEnrollmentCodeExpired reports an enrollment code used at or after
	// its expiry.
	ErrEnrollmentCodeExpired = errors.New("enrollment code expired")
	// ErrEnrollmentCodeWrongOrigin reports an enrollment code used on
	// another origin than the one it was issued for.
	ErrEnrollmentCodeWrongOrigin = errors.New("enrollment code issued for another origin")
	// ErrInvalidEnrollmentTTL reports a lifetime that is not positive or
	// exceeds MaxEnrollmentTTL.
	ErrInvalidEnrollmentTTL = errors.New("invalid enrollment link lifetime")
	// ErrCeremonyExpired reports a WebAuthn ceremony finished at or after
	// its expiry.
	ErrCeremonyExpired = errors.New("ceremony expired")
	// ErrCeremonyMismatch reports a ceremony finished as the other kind, or
	// on another origin than it began on.
	ErrCeremonyMismatch = errors.New("ceremony does not match")
)

const (
	// EnrollmentPrefix starts every enrollment code.
	EnrollmentPrefix = "ofenroll_"
	// EnrollPath is the built-in UI's enrollment page; the code follows in
	// the URL fragment.
	EnrollPath = "/enroll"
	// DefaultEnrollmentTTL is how long an enrollment link lasts by default.
	DefaultEnrollmentTTL = 15 * time.Minute
	// DefaultInviteTTL is how long the link that invites a viewer lasts by
	// default: an hour, while the owner may choose 15 minutes or 24 hours.
	// Like any enrollment link it is one-time, and the owner signs it with a
	// passkey when they issue it (D-183).
	DefaultInviteTTL = time.Hour
	// MaxEnrollmentTTL is the longest an enrollment link may last.
	MaxEnrollmentTTL = 24 * time.Hour
	// CeremonyTTL is how long a WebAuthn ceremony may take, begin to finish.
	CeremonyTTL = 5 * time.Minute
	// CeremonyIDBytes is the number of random bytes in a ceremony ID.
	CeremonyIDBytes = 16
)

// EnrollmentCodeID identifies an enrollment code. It is not secret.
type EnrollmentCodeID string

// EnrollmentCode is a one-time permission to create a passkey on one
// origin (D-60): the CLI issues one for localhost, and an owner session
// one for a new host. Only the hash of its key is stored.
type EnrollmentCode struct {
	ID        EnrollmentCodeID
	Origin    Origin
	CreatedAt time.Time
	ExpiresAt time.Time
	// UsedAt is when a passkey was created with it; zero while unused.
	UsedAt time.Time
	// CancelledAt is when it was cancelled before it was used, by the owner or
	// with the passkey that signed it (EndsWith); zero otherwise. A cancelled
	// code is refused like an expired one.
	CancelledAt time.Time
	// Viewer is set on a link that invites a viewer: using it creates that
	// viewer with those grants and their first passkey, and signs them in
	// with a read session. Nil on a link for the owner's own passkey.
	Viewer *ViewerInvite
	// IssuedBy is who issued it: ActorAdmin for the command line's one-time link, ActorOwner for one the owner issued in a session. Empty on a code
	// from before the core kept it.
	IssuedBy ActorKind
	// SignedBy is the credential ID of the owner's passkey that signed it
	// (D-183); nil on the command line's and on a code from before the core kept
	// it.
	SignedBy []byte
}

// NewEnrollmentCode returns a code with id for origin, created at now and
// lasting ttl, which must be positive and at most MaxEnrollmentTTL.
func NewEnrollmentCode(id EnrollmentCodeID, origin Origin, now time.Time, ttl time.Duration) (EnrollmentCode, error) {
	if !isHexID(string(id)) {
		return EnrollmentCode{}, fmt.Errorf("%w: bad ID", ErrMalformedEnrollmentCode)
	}
	if origin.IsZero() {
		return EnrollmentCode{}, fmt.Errorf("%w: no origin", ErrInvalidOrigin)
	}
	if ttl <= 0 || ttl > MaxEnrollmentTTL {
		return EnrollmentCode{}, fmt.Errorf("%w: %s, want more than 0 and at most %s", ErrInvalidEnrollmentTTL, ttl, MaxEnrollmentTTL)
	}
	return EnrollmentCode{ID: id, Origin: origin, CreatedAt: now, ExpiresAt: now.Add(ttl)}, nil
}

// Way returns how a passkey made with c was added.
func (c *EnrollmentCode) Way() PasskeyWay {
	switch c.IssuedBy {
	case ActorAdmin, ActorSystem:
		return WayCommandLine
	case ActorOwner:
		return WayOwnerLink
	case ActorViewer, ActorEnrollmentCode, ActorAnonymous, ActorOperator, ActorScriptToken, ActorAgent, ActorBroker:
	}
	return WayLink
}

// WithViewer makes c the invitation of invite's viewer, which must be valid.
func (c *EnrollmentCode) WithViewer(invite *ViewerInvite) error {
	if err := invite.Validate(); err != nil {
		return err
	}
	v := *invite
	v.Targets = append([]GrantTarget(nil), invite.Targets...)
	c.Viewer = &v
	return nil
}

// Pending reports whether c can still be used at now: not used, not cancelled
// and not expired.
func (c *EnrollmentCode) Pending(now time.Time) bool {
	return c.UsedAt.IsZero() && c.CancelledAt.IsZero() && now.Before(c.ExpiresAt)
}

// Invites reports whether c is a viewer's invitation.
func (c *EnrollmentCode) Invites() bool { return c.Viewer != nil }

// OwnersOwn reports whether c lets whoever opens it add a passkey of the
// owner's and was issued in a session. One from before the core kept who issued
// it counts as such: a link it can't place is one to show and to end. The
// command line's is not: it is the way back in, from outside any session.
func (c *EnrollmentCode) OwnersOwn() bool { return !c.Invites() && c.Way() != WayCommandLine }

// EndsWith reports whether c, unused, ends when the owner removes the passkey
// signer, or, with a nil signer, signs out everywhere. Each of the owner's own
// links issued in a session does: it stands for the owner, and whoever they shut
// out may have issued it. A viewer's invitation ends only with the passkey that
// signed it: it lets nobody act as the owner, and most were sent to someone who
// has nothing to do with it.
func (c *EnrollmentCode) EndsWith(signer []byte) bool {
	if c.Invites() {
		return len(signer) > 0 && bytes.Equal(c.SignedBy, signer)
	}
	return c.OwnersOwn()
}

// Check returns nil when c may be used at now on origin. Otherwise, in this
// order: ErrEnrollmentCodeUsed, ErrEnrollmentCodeCancelled,
// ErrEnrollmentCodeExpired, ErrEnrollmentCodeWrongOrigin.
func (c *EnrollmentCode) Check(now time.Time, origin Origin) error {
	switch {
	case !c.UsedAt.IsZero():
		return ErrEnrollmentCodeUsed
	case !c.CancelledAt.IsZero():
		return ErrEnrollmentCodeCancelled
	case !now.Before(c.ExpiresAt):
		return ErrEnrollmentCodeExpired
	case origin != c.Origin:
		return ErrEnrollmentCodeWrongOrigin
	}
	return nil
}

// FormatEnrollmentCode returns the code id with key: EnrollmentPrefix, the
// ID, "_" and the key in unpadded base64url.
func FormatEnrollmentCode(id EnrollmentCodeID, key []byte) string {
	return formatSecret(EnrollmentPrefix, string(id), key)
}

// ParseEnrollmentCode splits a code written by FormatEnrollmentCode into
// its ID and key. Its errors never contain the code.
func ParseEnrollmentCode(code string) (EnrollmentCodeID, []byte, error) {
	parts, err := parseSecret(EnrollmentPrefix, code, ErrMalformedEnrollmentCode)
	if err != nil {
		return "", nil, err
	}
	return EnrollmentCodeID(parts.id), parts.key, nil
}

// EnrollmentURL returns the enrollment link for code on origin:
// origin, EnrollPath and the code in the fragment, which browsers never
// send to a server.
func EnrollmentURL(origin Origin, code string) string {
	return origin.String() + EnrollPath + "#code=" + code
}

// CeremonyKind is which WebAuthn ceremony a Ceremony is.
type CeremonyKind int

// The ceremony kinds. The zero CeremonyKind is none.
const (
	// CeremonyRegistration creates a passkey.
	CeremonyRegistration CeremonyKind = iota + 1
	// CeremonyLogin logs in with one.
	CeremonyLogin
	// CeremonyPasskeyCheck asserts a passkey again in a session that is
	// signed in already, before an action D-183 protects.
	CeremonyPasskeyCheck
	// CeremonyApproval signs one approval request with a passkey (D-244).
	CeremonyApproval
	// CeremonyPasskeyEnrollment creates another passkey of the owner's in their
	// session. What it creates is kept aside, and stored only once a passkey the
	// owner already has signed it (CeremonyPasskeySignature).
	CeremonyPasskeyEnrollment
	// CeremonyPasskeySignature signs one new passkey (PasskeyEnrollment).
	CeremonyPasskeySignature
	// CeremonyLinkSignature signs one enrollment link (LinkIssue).
	CeremonyLinkSignature
	// CeremonyKillSignature signs one kill (KillOrder, D-275).
	CeremonyKillSignature
	// CeremonyRevocationSignature signs the revoking of one fief (RevocationOrder, D-239).
	CeremonyRevocationSignature
	// CeremonySaleSignature signs one sale of what fiefs hold (SaleOrder, D-271).
	CeremonySaleSignature
)

// String returns the kind's name, such as "registration".
func (k CeremonyKind) String() string {
	if name, known := ceremonyNames()[k]; known {
		return name
	}
	return fmt.Sprintf("CeremonyKind(%d)", int(k))
}

// ceremonyNames are the kinds' names.
func ceremonyNames() map[CeremonyKind]string {
	return map[CeremonyKind]string{
		CeremonyRegistration:        "registration",
		CeremonyLogin:               "login",
		CeremonyPasskeyCheck:        "passkey-check",
		CeremonyApproval:            "approval",
		CeremonyPasskeyEnrollment:   "passkey-enrollment",
		CeremonyPasskeySignature:    "passkey-signature",
		CeremonyLinkSignature:       "link-signature",
		CeremonyKillSignature:       "kill-signature",
		CeremonyRevocationSignature: "revocation-signature",
		CeremonySaleSignature:       "sale-signature",
	}
}

// ParseCeremonyKind parses a kind as String writes it.
func ParseCeremonyKind(s string) (CeremonyKind, error) {
	for k, name := range ceremonyNames() {
		if s == name {
			return k, nil
		}
	}
	return 0, fmt.Errorf("%w: unknown kind %q", ErrCeremonyMismatch, s)
}

// Ceremony is a WebAuthn ceremony between its begin and finish steps: the
// relying party's state (the challenge and what it expects), kept by the
// core so the browser can't change it, and used once.
type Ceremony struct {
	ID     string
	Kind   CeremonyKind
	Origin Origin
	// State is the WebAuthn library's ceremony state, opaque here. A
	// signature's is what is signed and the nonce of its challenge, which the
	// finish step makes again (PasskeyEnrollment, LinkIssue, KillOrder, RevocationOrder), and an approval's
	// the nonce alone: the request is stored (ApprovalRequest.Challenge).
	State []byte
	// EnrollmentCode is the code a registration began with; empty for any
	// other ceremony.
	EnrollmentCode EnrollmentCodeID
	// Session is the owner session that adds a passkey, issues a link,
	// approves a request, kills or revokes, the only one that may finish the ceremony; empty
	// otherwise.
	Session SessionID
	// Approval is the request an approval's ceremony signs; empty otherwise.
	Approval ApprovalID
	// PersonID and PersonHandle name the viewer a registration begun with a
	// viewer's enrollment code creates, and the user handle the browser was
	// told to give their passkey; empty for the owner's.
	PersonID     string
	PersonHandle []byte
	CreatedAt    time.Time
	ExpiresAt    time.Time
}

// NewCeremony returns a ceremony of kind on origin with state, begun at now
// and lasting CeremonyTTL.
func NewCeremony(id string, kind CeremonyKind, origin Origin, state []byte, now time.Time) Ceremony {
	return Ceremony{ID: id, Kind: kind, Origin: origin, State: state, CreatedAt: now, ExpiresAt: now.Add(CeremonyTTL)}
}

// Check returns nil when c may be finished at now as kind on origin;
// otherwise ErrCeremonyExpired or ErrCeremonyMismatch.
func (c *Ceremony) Check(now time.Time, kind CeremonyKind, origin Origin) error {
	switch {
	case !now.Before(c.ExpiresAt):
		return ErrCeremonyExpired
	case c.Kind != kind:
		return fmt.Errorf("%w: a %s ceremony finished as %s", ErrCeremonyMismatch, c.Kind, kind)
	case c.Origin != origin:
		return fmt.Errorf("%w: begun on another origin", ErrCeremonyMismatch)
	}
	return nil
}
