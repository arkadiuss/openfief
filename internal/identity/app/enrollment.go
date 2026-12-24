package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// A session adds a passkey in three steps (D-183): BeginPasskeyEnrollment has
// the browser create the new one, SignPasskeyEnrollment checks it, keeps it
// aside and asks a passkey the owner already has to sign exactly it, and
// FinishPasskeyEnrollment stores it once that signature verifies. A link takes
// two: BeginEnrollmentLink and FinishEnrollmentLink. Each step belongs to the
// session that began it, what is signed stays in the core between the steps, so
// the last one takes the signature alone, and a finished signature is no passkey
// check: it opens nothing else.

// pendingPasskey is a new passkey kept aside until it is signed, and the nonce
// of the challenge: the state of a CeremonyPasskeySignature.
type pendingPasskey struct {
	Nonce   []byte      `json:"nonce"`
	Passkey keptPasskey `json:"passkey"`
}

// keptPasskey is identity.Passkey as a ceremony's state keeps it: the same
// fields, so one converts to the other and a new field can't be left out.
type keptPasskey struct {
	CredentialID      []byte    `json:"credentialId"`
	Name              string    `json:"name"`
	RPID              string    `json:"rpId"`
	PublicKey         []byte    `json:"publicKey"`
	AttestationType   string    `json:"attestationType"`
	AttestationFormat string    `json:"attestationFormat"`
	AAGUID            []byte    `json:"aaguid"`
	SignCount         uint32    `json:"signCount"`
	Transports        []string  `json:"transports"`
	UserVerified      bool      `json:"userVerified"`
	BackupEligible    bool      `json:"backupEligible"`
	BackupState       bool      `json:"backupState"`
	CreatedAt         time.Time `json:"createdAt"`
	LastUsedAt        time.Time `json:"lastUsedAt"`
	PersonID          string    `json:"personId"`
	DisabledAt        time.Time `json:"disabledAt"`
}

// pendingLink is an enrollment link kept aside until it is signed, and the
// nonce of the challenge: the state of a CeremonyLinkSignature. It has no key:
// that is made when the link is issued.
type pendingLink struct {
	Nonce     []byte                    `json:"nonce"`
	ID        identity.EnrollmentCodeID `json:"id"`
	Origin    string                    `json:"origin"`
	CreatedAt time.Time                 `json:"createdAt"`
	ExpiresAt time.Time                 `json:"expiresAt"`
	IssuedBy  identity.ActorKind        `json:"issuedBy"`
	Viewer    *keptInvite               `json:"viewer,omitempty"`
}

// keptInvite is identity.ViewerInvite as a ceremony's state keeps it.
type keptInvite struct {
	Name    string       `json:"name"`
	Targets []keptTarget `json:"targets"`
}

// keptTarget is identity.GrantTarget as a ceremony's state keeps it.
type keptTarget struct {
	Kind identity.GrantTargetKind `json:"kind"`
	ID   string                   `json:"id"`
}

// BeginPasskeyEnrollment starts adding a passkey in the owner session of token
// on the allowed origin text: the browser creates it with the options returned,
// and SignPasskeyEnrollment takes it. Without a passkey of the owner's on that
// host there is nothing to sign with, and it fails with ErrNoPasskeyHere.
func (a *Auth) BeginPasskeyEnrollment(ctx context.Context, origin, token string) (Started, error) {
	o, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return Started{}, err
	}
	person, keys, err := a.signers(ctx, o)
	if err != nil {
		return Started{}, err
	}
	begun, err := a.ceremonies.BeginRegistration(o, &person, keys)
	if err != nil {
		return Started{}, fmt.Errorf("beginning a passkey's enrollment: %w", err)
	}
	c, err := a.sessionCeremony(identity.CeremonyPasskeyEnrollment, o, s.ID)
	if err != nil {
		return Started{}, err
	}
	c.State = begun.State
	return a.startCeremony(ctx, &c, begun.Options)
}

// EnrollmentToSign is a new passkey waiting for its signature, and the ceremony
// that signs it.
type EnrollmentToSign struct {
	Started

	Passkey identity.Passkey
}

// SignPasskeyEnrollment verifies credential, the passkey the browser created for
// the enrollment ceremonyID, and starts the signature that adds it as name
// (empty names it after the host): the options ask one of the owner's passkeys
// on the host to sign that credential ID, public key, host and name, in this
// session. The new passkey is not stored and can't sign anything in.
func (a *Auth) SignPasskeyEnrollment(ctx context.Context, origin, token, ceremonyID string, credential []byte, name string) (EnrollmentToSign, error) {
	o, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return EnrollmentToSign{}, err
	}
	if name, err = passkeyName(name, o); err != nil {
		return EnrollmentToSign{}, err
	}
	begun, err := a.takeOwn(ctx, ceremonyID, identity.CeremonyPasskeyEnrollment, o, s.ID)
	if err != nil {
		return EnrollmentToSign{}, err
	}
	person, keys, err := a.signers(ctx, o)
	if err != nil {
		return EnrollmentToSign{}, err
	}
	p, err := a.createdPasskey(&begun, &person, keys, credential, name)
	if err != nil {
		return EnrollmentToSign{}, err
	}
	c, err := a.sessionCeremony(identity.CeremonyPasskeySignature, o, s.ID)
	if err != nil {
		return EnrollmentToSign{}, err
	}
	state := pendingPasskey{Passkey: keptPasskey(p)}
	if state.Nonce, err = a.signingNonce(); err != nil {
		return EnrollmentToSign{}, err
	}
	request := identity.PasskeyEnrollment{Session: s.ID, Origin: o, Passkey: p, ExpiresAt: c.ExpiresAt}
	challenge, err := request.Challenge(state.Nonce)
	if err != nil {
		return EnrollmentToSign{}, fmt.Errorf("signing a new passkey: %w", err)
	}
	st, err := a.startSignature(ctx, &c, keys, challenge, state)
	if err != nil {
		return EnrollmentToSign{}, err
	}
	return EnrollmentToSign{Started: st, Passkey: p}, nil
}

// FinishPasskeyEnrollment verifies credential, the signature of the passkey kept
// aside in the ceremony ceremonyID, and stores that passkey, with its audit
// entry and its announcement, in one transaction with the signing passkey's
// use: if that one was removed meanwhile, nothing is stored.
func (a *Auth) FinishPasskeyEnrollment(ctx context.Context, origin, token, ceremonyID string, credential []byte) (identity.Passkey, error) {
	o, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return identity.Passkey{}, err
	}
	c, err := a.takeOwn(ctx, ceremonyID, identity.CeremonyPasskeySignature, o, s.ID)
	if err != nil {
		return identity.Passkey{}, err
	}
	var state pendingPasskey
	if jsonErr := json.Unmarshal(c.State, &state); jsonErr != nil {
		return identity.Passkey{}, fmt.Errorf("reading a new passkey kept aside: %w", jsonErr)
	}
	p := identity.Passkey(state.Passkey)
	request := identity.PasskeyEnrollment{Session: s.ID, Origin: o, Passkey: p, ExpiresAt: c.ExpiresAt}
	challenge, err := request.Challenge(state.Nonce)
	if err != nil {
		return identity.Passkey{}, fmt.Errorf("signing a new passkey: %w", err)
	}
	by, err := a.signature(ctx, o, challenge, credential)
	if err != nil {
		return identity.Passkey{}, err
	}
	p.CreatedAt = a.nowSecond()
	err = within(ctx, a.store, func(ctx context.Context) error {
		if useErr := a.useSigner(ctx, &s, by); useErr != nil {
			return useErr
		}
		return a.addOwnerPasskey(ctx, ownerActor(&s), &p, identity.WaySession)
	})
	if err != nil {
		return identity.Passkey{}, err
	}
	return p, nil
}

// NewLink is the enrollment link the owner asks for.
type NewLink struct {
	// Target is the origin it works on, another allowed one; empty is the
	// owner's own.
	Target string
	// TTL is how long it lasts; zero is identity.DefaultEnrollmentTTL, and
	// identity.DefaultInviteTTL for a viewer's.
	TTL time.Duration
	// Viewer is who it invites (D-65, D-210), whose grants' targets must exist;
	// nil for a passkey of the owner's.
	Viewer *identity.ViewerInvite
}

// LinkToSign is an enrollment link waiting for its signature, and the ceremony
// that signs it.
type LinkToSign struct {
	Started

	Code identity.EnrollmentCode
}

// BeginEnrollmentLink starts issuing the link spec asks for in the owner session
// of token on the allowed origin text: the options ask one of the owner's
// passkeys on the host to sign the link's kind, ID, origin, host and expiry,
// and for a viewer their name and grants. Nothing is issued yet.
func (a *Auth) BeginEnrollmentLink(ctx context.Context, origin, token string, spec NewLink) (LinkToSign, error) {
	o, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return LinkToSign{}, err
	}
	code, err := a.linkCode(ctx, o, &s, &spec)
	if err != nil {
		return LinkToSign{}, err
	}
	_, keys, err := a.signers(ctx, o)
	if err != nil {
		return LinkToSign{}, err
	}
	c, err := a.sessionCeremony(identity.CeremonyLinkSignature, o, s.ID)
	if err != nil {
		return LinkToSign{}, err
	}
	state := pendingLink{
		ID: code.ID, Origin: code.Origin.String(), CreatedAt: code.CreatedAt, ExpiresAt: code.ExpiresAt, IssuedBy: code.IssuedBy, Viewer: keepInvite(code.Viewer),
	}
	if state.Nonce, err = a.signingNonce(); err != nil {
		return LinkToSign{}, err
	}
	request := identity.LinkIssue{Session: s.ID, Origin: o, Code: code, ExpiresAt: c.ExpiresAt}
	challenge, err := request.Challenge(state.Nonce)
	if err != nil {
		return LinkToSign{}, fmt.Errorf("signing an enrollment link: %w", err)
	}
	st, err := a.startSignature(ctx, &c, keys, challenge, state)
	if err != nil {
		return LinkToSign{}, err
	}
	return LinkToSign{Started: st, Code: code}, nil
}

// FinishEnrollmentLink verifies credential, the signature of the link kept aside
// in the ceremony ceremonyID, and issues that link: it is shown only here.
func (a *Auth) FinishEnrollmentLink(ctx context.Context, origin, token, ceremonyID string, credential []byte) (EnrollmentLink, error) {
	o, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return EnrollmentLink{}, err
	}
	c, err := a.takeOwn(ctx, ceremonyID, identity.CeremonyLinkSignature, o, s.ID)
	if err != nil {
		return EnrollmentLink{}, err
	}
	var state pendingLink
	if jsonErr := json.Unmarshal(c.State, &state); jsonErr != nil {
		return EnrollmentLink{}, fmt.Errorf("reading an enrollment link kept aside: %w", jsonErr)
	}
	target, err := a.origin(state.Origin)
	if err != nil {
		return EnrollmentLink{}, err
	}
	code := identity.EnrollmentCode{
		ID: state.ID, Origin: target, CreatedAt: state.CreatedAt, ExpiresAt: state.ExpiresAt, IssuedBy: state.IssuedBy, Viewer: state.Viewer.invite(),
	}
	if !a.now().Before(code.ExpiresAt) {
		return EnrollmentLink{}, fmt.Errorf("%w: the link expired before it was signed", ErrCeremony)
	}
	request := identity.LinkIssue{Session: s.ID, Origin: o, Code: code, ExpiresAt: c.ExpiresAt}
	challenge, err := request.Challenge(state.Nonce)
	if err != nil {
		return EnrollmentLink{}, fmt.Errorf("signing an enrollment link: %w", err)
	}
	by, err := a.signature(ctx, o, challenge, credential)
	if err != nil {
		return EnrollmentLink{}, err
	}
	code.SignedBy = by.used.CredentialID
	var out EnrollmentLink
	err = within(ctx, a.store, func(ctx context.Context) error {
		if useErr := a.useSigner(ctx, &s, by); useErr != nil {
			return useErr
		}
		var issueErr error
		out, issueErr = issueLink(ctx, a.store, a.random, &code, ownerActor(&s), a.now())
		return issueErr
	})
	if err != nil {
		return EnrollmentLink{}, err
	}
	return out, nil
}

// RefuseUnsignedLink is what is left of issuing a link with a session alone, as
// a UI from before D-183's signature asks: it refuses the owner session of
// token with ErrSignatureRequired, however recent its passkey check, and any
// other caller as ever.
func (a *Auth) RefuseUnsignedLink(ctx context.Context, origin, token string) error {
	if _, _, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner); err != nil {
		return err
	}
	return ErrSignatureRequired
}

// AddedPasskeys returns the record of every passkey the owner got since the core
// keeps them, oldest first, for the attention items that announce them (D-183).
// It checks no session: only the core's own checks call it.
func (a *Auth) AddedPasskeys(ctx context.Context) ([]identity.AddedPasskey, error) {
	added, err := a.store.AddedPasskeys(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the passkeys added: %w", err)
	}
	return added, nil
}

// MayDismissAddedPasskey reports whether the owner session of token on the
// allowed origin text may dismiss the notice of the added passkey id
// (identity.AddedPasskey.DismissableBy). An unknown one fails with ErrNotFound.
func (a *Auth) MayDismissAddedPasskey(ctx context.Context, origin, token, id string) (bool, error) {
	_, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return false, err
	}
	added, err := a.AddedPasskeys(ctx)
	if err != nil {
		return false, err
	}
	i := slices.IndexFunc(added, func(p identity.AddedPasskey) bool { return p.ID == id })
	if i < 0 {
		return false, fmt.Errorf("%w: no record of an added passkey", ErrNotFound)
	}
	keys, err := a.store.Passkeys(ctx)
	if err != nil {
		return false, fmt.Errorf("listing passkeys: %w", err)
	}
	return added[i].DismissableBy(s.PasskeyID, ownersPasskeys(keys)), nil
}

// linkCode returns the code of the link spec asks for in session s on o, with
// the viewer's grants checked.
func (a *Auth) linkCode(ctx context.Context, o identity.Origin, s *identity.Session, spec *NewLink) (identity.EnrollmentCode, error) {
	target, ttl := o, spec.TTL
	if spec.Target != "" {
		var err error
		if target, err = a.origin(spec.Target); err != nil {
			return identity.EnrollmentCode{}, err
		}
	}
	if spec.Viewer == nil {
		if ttl == 0 {
			ttl = identity.DefaultEnrollmentTTL
		}
		return newLinkCode(a.random, a.now(), a.cfg.Origins, target, ttl, ownerActor(s))
	}
	if ttl == 0 {
		ttl = identity.DefaultInviteTTL
	}
	invite, err := a.checkedInvite(ctx, spec.Viewer)
	if err != nil {
		return identity.EnrollmentCode{}, err
	}
	c, err := newLinkCode(a.random, a.now(), a.cfg.Origins, target, ttl, ownerActor(s))
	if err != nil {
		return identity.EnrollmentCode{}, err
	}
	if err := c.WithViewer(&invite); err != nil {
		return identity.EnrollmentCode{}, fmt.Errorf("%w: %w", ErrInvalidRequest, err)
	}
	return c, nil
}

// checkedInvite returns v with the name checked and each target one that exists.
func (a *Auth) checkedInvite(ctx context.Context, v *identity.ViewerInvite) (identity.ViewerInvite, error) {
	invite := *v
	if err := invite.Validate(); err != nil {
		return identity.ViewerInvite{}, fmt.Errorf("%w: %w", ErrInvalidRequest, err)
	}
	if len(invite.Targets) == 0 {
		return invite, nil
	}
	if a.grants == nil {
		return identity.ViewerInvite{}, errNoGrants
	}
	var err error
	if invite.Targets, err = a.grants.checkTargets(ctx, invite.Targets); err != nil {
		return identity.ViewerInvite{}, err
	}
	return invite, nil
}

// createdPasskey verifies credential, the passkey the owner's browser created
// for the ceremony begun, and returns it as name; one of keys, which the owner
// has already, is refused.
func (a *Auth) createdPasskey(begun *identity.Ceremony, owner *identity.Person, keys []identity.Passkey, credential []byte, name string) (identity.Passkey, error) {
	p, err := a.verifiedPasskey(begun.Origin, owner, begun.State, credential, name)
	if err != nil {
		return identity.Passkey{}, err
	}
	if slices.ContainsFunc(keys, func(k identity.Passkey) bool { return k.SameCredential(&p) }) {
		return identity.Passkey{}, fmt.Errorf("%w: the passkey is there already", ErrRegistrationFailed)
	}
	return p, nil
}

// signers returns the owner and the owner's passkeys on o's host, one of which
// signs; none fails with ErrNoPasskeyHere.
func (a *Auth) signers(ctx context.Context, o identity.Origin) (identity.Person, []identity.Passkey, error) {
	owner, err := a.store.Owner(ctx)
	if err != nil {
		return identity.Person{}, nil, fmt.Errorf("loading the owner: %w", err)
	}
	keys, err := a.hostPasskeys(ctx, o)
	if err != nil {
		return identity.Person{}, nil, err
	}
	if keys = ownersPasskeys(keys); len(keys) == 0 {
		return identity.Person{}, nil, ErrNoPasskeyHere
	}
	return identity.OwnerPerson(&owner), keys, nil
}

// signer is the owner's passkey that signed something, before and after its use.
type signer struct{ was, used identity.Passkey }

// signedBy returns the one of keys, on o's host, that made the verified
// assertion got, refusing a counter that went backwards.
func (a *Auth) signedBy(o identity.Origin, keys []identity.Passkey, got *Assertion) (*signer, error) {
	used, err := usedPasskey(keys, o, got, a.nowSecond())
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(keys, func(k identity.Passkey) bool { return k.SameCredential(&used) })
	return &signer{was: keys[i], used: used}, nil
}

// signature verifies that credential is a signature of challenge on o by a
// passkey the owner has there now, and returns that passkey, refusing a counter
// that went backwards.
func (a *Auth) signature(ctx context.Context, o identity.Origin, challenge, credential []byte) (*signer, error) {
	person, keys, err := a.signers(ctx, o)
	if err != nil {
		return nil, err
	}
	got, err := a.ceremonies.FinishSignature(o, &person, keys, challenge, credential)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSignatureRefused, err)
	}
	by, err := a.signedBy(o, keys, &got)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSignatureRefused, err)
	}
	return by, nil
}

// useSigner records the use of the passkey that signed in the session s, inside
// the transaction ctx carries (holdSigner). A passkey removed or used meanwhile
// refuses the signature, and a session revoked meanwhile is no longer valid.
func (a *Auth) useSigner(ctx context.Context, s *identity.Session, by *signer) error {
	err := a.holdSigner(ctx, s, by)
	switch {
	case errors.Is(err, ErrUnknownPasskey):
		return fmt.Errorf("%w: %w", ErrSignatureRefused, err)
	case errors.Is(err, ErrUnknownSession):
		return fmt.Errorf("%w: revoked meanwhile: %w", ErrInvalidSession, err)
	}
	return err
}

// holdSigner records the use of the passkey that signed, for whatever the owner
// signed, and has a removal of it and a revocation of the session s wait for the
// transaction ctx carries. It fails with ErrUnknownPasskey when the passkey was
// removed, disabled or used since it was read, and with ErrUnknownSession when
// the session was revoked. It takes the passkey, then the session, the order
// removing a passkey takes them in.
func (a *Auth) holdSigner(ctx context.Context, s *identity.Session, by *signer) error {
	if err := a.store.UsePasskey(ctx, &by.was, &by.used); err != nil {
		return fmt.Errorf("recording the passkey's use: %w", err)
	}
	return a.holdSession(ctx, s)
}

// startSignature stores c with state, and returns what the browser needs for one
// of keys to sign challenge.
func (a *Auth) startSignature(ctx context.Context, c *identity.Ceremony, keys []identity.Passkey, challenge []byte, state any) (Started, error) {
	options, err := a.ceremonies.BeginSignature(c.Origin, keys, challenge)
	if err != nil {
		return Started{}, fmt.Errorf("beginning a %s: %w", c.Kind, err)
	}
	if c.State, err = json.Marshal(state); err != nil {
		return Started{}, fmt.Errorf("beginning a %s: encoding what is signed: %w", c.Kind, err)
	}
	return a.startCeremony(ctx, c, options)
}

// startCeremony stores c and returns it with options for the browser.
func (a *Auth) startCeremony(ctx context.Context, c *identity.Ceremony, options []byte) (Started, error) {
	if err := a.store.SaveCeremony(ctx, c); err != nil {
		return Started{}, fmt.Errorf("beginning a %s: %w", c.Kind, err)
	}
	return Started{CeremonyID: c.ID, Options: options, ExpiresAt: c.ExpiresAt}, nil
}

// sessionCeremony returns a new ceremony of kind on o that only session may
// finish, begun now, to the second: its expiry is signed, so it has to come out
// of the store as it went in.
func (a *Auth) sessionCeremony(kind identity.CeremonyKind, o identity.Origin, session identity.SessionID) (identity.Ceremony, error) {
	id, err := a.randomHex(identity.CeremonyIDBytes)
	if err != nil {
		return identity.Ceremony{}, fmt.Errorf("beginning a %s: %w", kind, err)
	}
	c := identity.NewCeremony(id, kind, o, nil, a.nowSecond())
	c.Session = session
	return c, nil
}

// takeOwn is takeCeremony for one that session began.
func (a *Auth) takeOwn(ctx context.Context, id string, kind identity.CeremonyKind, o identity.Origin, session identity.SessionID) (identity.Ceremony, error) {
	c, err := a.takeCeremony(ctx, id, kind, o)
	if err != nil {
		return identity.Ceremony{}, err
	}
	if c.Session != session {
		return identity.Ceremony{}, fmt.Errorf("%w: another session began it", ErrCeremony)
	}
	return c, nil
}

// signingNonce returns the random nonce of one signature.
func (a *Auth) signingNonce() ([]byte, error) {
	b := make([]byte, identity.SigningNonceBytes)
	if _, err := io.ReadFull(a.random, b); err != nil {
		return nil, fmt.Errorf("random nonce: %w", err)
	}
	return b, nil
}

// ownersPasskeys returns those of keys that are the owner's.
func ownersPasskeys(keys []identity.Passkey) []identity.Passkey {
	return slices.DeleteFunc(slices.Clone(keys), func(k identity.Passkey) bool { return k.Person() != identity.OwnerPersonID })
}

// keepInvite returns v as a ceremony's state keeps it; nil stays nil.
func keepInvite(v *identity.ViewerInvite) *keptInvite {
	if v == nil {
		return nil
	}
	k := &keptInvite{Name: v.Name}
	for _, t := range v.Targets {
		k.Targets = append(k.Targets, keptTarget(t))
	}
	return k
}

// invite returns the invitation k keeps; nil stays nil.
func (k *keptInvite) invite() *identity.ViewerInvite {
	if k == nil {
		return nil
	}
	v := &identity.ViewerInvite{Name: k.Name}
	for _, t := range k.Targets {
		v.Targets = append(v.Targets, identity.GrantTarget(t))
	}
	return v
}
