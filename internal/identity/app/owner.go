package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// DefaultScriptTokenTTL is how long a script token created without a
// lifetime lasts.
const DefaultScriptTokenTTL = 30 * 24 * time.Hour

// CreateScriptToken issues a read-only script token (D-27) for an owner
// session (author decision, auth split: script tokens come from a logged-in
// session) with a passkey check in the last five minutes (D-183), as spec
// says: lasting spec.TTL, or DefaultScriptTokenTTL when it is zero, with the
// MCP flag and the grants spec names (D-210; see Grants.IssueTokenWith). It
// returns the token and its secret, shown only here.
func (a *Auth) CreateScriptToken(ctx context.Context, origin, token string, spec NewToken) (identity.ScriptToken, string, error) {
	s, err := a.recentOwner(ctx, origin, token)
	if err != nil {
		return identity.ScriptToken{}, "", err
	}
	if spec.TTL == 0 {
		spec.TTL = DefaultScriptTokenTTL
	}
	var (
		tok    identity.ScriptToken
		secret string
	)
	switch {
	case a.grants != nil:
		tok, secret, err = a.grants.IssueTokenWith(ctx, ownerActor(&s), &spec)
	case len(spec.Targets) > 0:
		err = errNoGrants
	default:
		tok, secret, err = IssueTokenWith(ctx, a.store, a.tokens, ownerActor(&s), spec.Name, spec.TTL, spec.MCPAllowed)
	}
	if errors.Is(err, identity.ErrInvalidName) || errors.Is(err, identity.ErrInvalidTTL) {
		return identity.ScriptToken{}, "", fmt.Errorf("%w: %w", ErrInvalidRequest, err)
	}
	if err != nil {
		return identity.ScriptToken{}, "", err
	}
	return tok, secret, nil
}

// TokenAccess is a script token with the grants in force that say what it may
// view (D-210).
type TokenAccess struct {
	Token  identity.ScriptToken
	Grants []identity.Grant
}

// ScriptTokens returns every script token, each with its grants in force, for
// an owner session.
func (a *Auth) ScriptTokens(ctx context.Context, origin, token string) ([]TokenAccess, error) {
	if _, _, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner); err != nil {
		return nil, err
	}
	toks, err := a.tokens.List(ctx)
	if err != nil {
		return nil, err
	}
	var grants []identity.Grant
	if a.grants != nil {
		if grants, err = a.grants.List(ctx, identity.GrantMatch{}, true); err != nil {
			return nil, err
		}
	}
	out := make([]TokenAccess, 0, len(toks))
	for i := range toks {
		out = append(out, TokenAccess{Token: toks[i], Grants: grantsOf(grants, identity.GrantHolder{Kind: identity.GrantHolderScriptToken, ID: string(toks[i].ID)})})
	}
	return out, nil
}

// ViewPluginAccess is an installed view plugin with the grants in force that
// say what it may view (D-210).
type ViewPluginAccess struct {
	Instance string
	Grants   []identity.Grant
}

// ViewPlugins returns the installed view plugins that read with their own
// identity, each with its grants in force, for an owner session: not the
// built-in UI, which reads as the signed-in person. An error wrapping
// ErrDirectoryUnknown says the core can't read the installed plugins now.
func (a *Auth) ViewPlugins(ctx context.Context, origin, token string) ([]ViewPluginAccess, error) {
	if _, _, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner); err != nil {
		return nil, err
	}
	if a.grants == nil {
		return nil, errNoGrants
	}
	return a.grants.ViewPluginAccess(ctx)
}

// UpdateGrants adds and removes the grants of a script token or a view plugin
// for an owner session, as Grants.UpdateGrants does, and returns the grants it
// holds afterwards.
func (a *Auth) UpdateGrants(ctx context.Context, origin, token string, holder identity.GrantHolder, add, remove []identity.GrantTarget) ([]identity.Grant, error) {
	_, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return nil, err
	}
	if a.grants == nil {
		return nil, errNoGrants
	}
	return a.grants.UpdateGrants(ctx, ownerActor(&s), holder, add, remove)
}

// GrantsEnforced reports whether grants limit what holders view now (see
// Grants.Enforced); false without the grant use cases.
func (a *Auth) GrantsEnforced() bool { return a.grants != nil && a.grants.Enforced() }

// grantsOf returns the grants of holder among grants, in their order.
func grantsOf(grants []identity.Grant, holder identity.GrantHolder) []identity.Grant {
	var out []identity.Grant
	for i := range grants {
		if grants[i].Holder == holder {
			out = append(out, grants[i])
		}
	}
	return out
}

// RevokeScriptToken revokes the script token id for an owner session.
func (a *Auth) RevokeScriptToken(ctx context.Context, origin, token, id string) error {
	_, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return err
	}
	tid, err := identity.ParseScriptTokenID(id)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidRequest, err)
	}
	if a.grants != nil {
		err = a.grants.RevokeToken(ctx, ownerActor(&s), tid)
	} else {
		err = RevokeToken(ctx, a.store, a.tokens, ownerActor(&s), tid)
	}
	if errors.Is(err, ErrUnknownToken) {
		return fmt.Errorf("%w: %w", ErrNotFound, err)
	}
	return err
}

// EnrollmentLink is a one-time link for creating a passkey on one origin.
type EnrollmentLink struct {
	URL       string
	ExpiresAt time.Time
	// ViewerName is the name of the viewer it invites; empty for the owner's.
	ViewerName string
}

// IssueEnrollmentLink stores a one-time enrollment code for creating a
// passkey on origin and returns its link (D-60), recording in the audit log,
// in the same transaction, that actor issued it (D-211), with secrets from random
// (crypto/rand.Reader when nil), issued at now and lasting ttl, or
// identity.DefaultEnrollmentTTL when ttl is zero. It checks no session and
// asks for no signature: core enroll-link calls it, the break-glass way in that
// prints the first link; a session issues one with BeginEnrollmentLink and
// FinishEnrollmentLink. allowed is the core's one setting of
// the origins it accepts, which serving reads too (D-126): an origin not on
// it is refused with an error wrapping ErrForbidden and
// identity.ErrOriginNotAllowed, and nothing is stored, since a passkey made
// there could never sign in.
func IssueEnrollmentLink(ctx context.Context, store AuthStore, random io.Reader, now time.Time, allowed identity.Origins, origin identity.Origin, ttl time.Duration, actor identity.Actor) (EnrollmentLink, error) {
	if random == nil {
		random = rand.Reader
	}
	if ttl == 0 {
		ttl = identity.DefaultEnrollmentTTL
	}
	c, err := newLinkCode(random, now, allowed, origin, ttl, actor)
	if err != nil {
		return EnrollmentLink{}, err
	}
	return issueLink(ctx, store, random, &c, actor, now)
}

// newLinkCode returns a new enrollment code for origin, which must be on
// allowed, issued by actor at now and lasting ttl. It has no key yet
// (issueLink).
func newLinkCode(random io.Reader, now time.Time, allowed identity.Origins, origin identity.Origin, ttl time.Duration, actor identity.Actor) (identity.EnrollmentCode, error) {
	if !slices.Contains(allowed.List(), origin) {
		return identity.EnrollmentCode{}, fmt.Errorf("%w: %w: %s; the core accepts %s", ErrForbidden, identity.ErrOriginNotAllowed, origin, allowed)
	}
	id := make([]byte, identity.IDBytes)
	if _, err := io.ReadFull(random, id); err != nil {
		return identity.EnrollmentCode{}, fmt.Errorf("issuing an enrollment link: random ID: %w", err)
	}
	c, err := identity.NewEnrollmentCode(identity.EnrollmentCodeID(hex.EncodeToString(id)), origin, now.UTC().Truncate(time.Second), ttl)
	if err != nil {
		return identity.EnrollmentCode{}, fmt.Errorf("%w: %w", ErrInvalidRequest, err)
	}
	c.IssuedBy = actor.Kind
	return c, nil
}

// issueLink makes c's key, stores the code with the key's hash and the audit
// entry that actor issued it at now, and returns the link, the only place the
// key is.
func issueLink(ctx context.Context, store AuthStore, random io.Reader, c *identity.EnrollmentCode, actor identity.Actor, now time.Time) (EnrollmentLink, error) {
	key := make([]byte, identity.KeyBytes)
	if _, err := io.ReadFull(random, key); err != nil {
		return EnrollmentLink{}, fmt.Errorf("issuing an enrollment link: random key: %w", err)
	}
	if err := storeLink(ctx, store, c, identity.HashKey(key), actor, now.UTC().Truncate(time.Second)); err != nil {
		return EnrollmentLink{}, fmt.Errorf("issuing an enrollment link: %w", err)
	}
	out := EnrollmentLink{URL: identity.EnrollmentURL(c.Origin, identity.FormatEnrollmentCode(c.ID, key)), ExpiresAt: c.ExpiresAt}
	if c.Viewer != nil {
		out.ViewerName = c.Viewer.Name
	}
	return out, nil
}

// storeLink stores the enrollment code c with its key's hash and the audit
// entry that actor issued it at now, in one transaction.
func storeLink(ctx context.Context, store AuthStore, c *identity.EnrollmentCode, keyHash []byte, actor identity.Actor, now time.Time) error {
	refs := []identity.Ref{{Kind: identity.RefEnrollmentCode, ID: string(c.ID)}}
	if by := (&identity.Passkey{CredentialID: c.SignedBy}).ID(); by != "" {
		refs = append(refs, identity.Ref{Kind: identity.RefPasskey, ID: by})
	}
	entry, err := identity.NewAuditEntry(now, actor, identity.ActionEnrollmentLinkIssued, identity.OutcomeOK, refs...)
	if err != nil {
		return fmt.Errorf("building an audit entry: %w", err)
	}
	return within(ctx, store, func(ctx context.Context) error {
		if saveErr := store.SaveEnrollmentCode(ctx, c, keyHash); saveErr != nil {
			return fmt.Errorf("saving the enrollment code: %w", saveErr)
		}
		if appendErr := store.AppendAudit(ctx, &entry); appendErr != nil {
			return fmt.Errorf("appending the audit entry: %w", appendErr)
		}
		return nil
	})
}
