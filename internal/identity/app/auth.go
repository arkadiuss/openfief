package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// Error classes of the auth use cases. Every error they return wraps one of
// these, or is a store failure; the API adapter maps them to status codes.
var (
	// ErrInvalidSession reports a session token that is malformed, unknown,
	// not matching, revoked, expired or from another host: log in again.
	ErrInvalidSession error = &kernel.RefusalError{
		Text:   "invalid session",
		Public: "Your session has ended, so nothing was changed. Sign in again.",
	}
	// ErrForbidden reports a request that is understood but not allowed: an
	// origin off the allow-list, a session without the scope, an invalid
	// enrollment code, or demo sessions while they are off.
	ErrForbidden error = &kernel.RefusalError{
		Text:   "forbidden",
		Public: "You may not do this, so nothing was changed. Sign in as the owner.",
	}
	// ErrEnrollmentLink reports, with ErrForbidden, an enrollment link that can't
	// be used: malformed, unknown, used, cancelled, expired or of another origin.
	// Its text doesn't say which.
	ErrEnrollmentLink error = &kernel.RefusalError{
		Text:   "enrollment link not usable",
		Public: "This link can't be used: it was used already, has expired or is for another address. Ask for a new one, or make one on the command line if you are setting OpenFief up.",
	}
	// ErrAuthenticationFailed reports a login whose assertion does not
	// verify, names an unknown passkey or a passkey of another host, or
	// whose signature counter went backwards.
	ErrAuthenticationFailed error = &kernel.RefusalError{
		Text:   "authentication failed",
		Public: "You weren't signed in. Try again, with a passkey made on this host.",
	}
	// ErrRegistrationFailed reports a new credential that does not verify.
	ErrRegistrationFailed error = &kernel.RefusalError{
		Text:   "registration failed",
		Public: "The passkey wasn't added. Start again, and use a new link if you came by one.",
	}
	// ErrCeremony reports a ceremony that is unknown, used, expired, or
	// finished as another kind or on another origin: begin again.
	ErrCeremony error = &kernel.RefusalError{
		Text:   "ceremony not usable",
		Public: "This was started too long ago or used already, so nothing was changed. Start again.",
	}
	// ErrInvalidRequest reports a bad argument, such as a token name or a
	// lifetime out of range.
	ErrInvalidRequest error = &kernel.RefusalError{
		Text:   "invalid request",
		Public: "Something in the form is missing or can't be right, so nothing was changed. Check it and try again.",
	}
	// ErrNotFound reports a passkey or script token that does not exist.
	ErrNotFound error = &kernel.RefusalError{
		Text:   "not found",
		Public: "This doesn't exist any more, so nothing was changed. Reload the page.",
	}
	// ErrPasskeyCheckRequired reports an action D-183 protects, asked in a
	// session without a passkey check in the last five minutes: the owner
	// confirms with their passkey (BeginPasskeyCheck, FinishPasskeyCheck)
	// and asks again.
	ErrPasskeyCheckRequired error = &kernel.RefusalError{
		Text:   "passkey check required",
		Public: "This needs your passkey again, so nothing was changed yet. Confirm with your passkey and try again.",
	}
	// ErrSignatureRequired reports an owner's passkey or an enrollment link
	// asked for with a session alone, as a UI from before D-183's signature
	// does. That page shows the owner this text, so it says what to do.
	ErrSignatureRequired error = &kernel.RefusalError{
		Text:   "adding a passkey or making an enrollment link now needs a signature by a passkey you already have: update the OpenFief UI, then try again",
		Public: "This needs a signature by a passkey you already have, so nothing was added. Update the OpenFief UI, then try again.",
	}
	// ErrNoPasskeyHere reports something to sign on a host where the owner has
	// no passkey.
	ErrNoPasskeyHere error = &kernel.RefusalError{
		Text:   "you have no passkey on this host to confirm with: open OpenFief on a host where you have one, or use the command line's one-time link",
		Public: "You have no passkey on this host to confirm with, so nothing was added. Open OpenFief on a host where you have one, or use the command line's one-time link.",
	}
	// ErrSignatureRefused reports a signature that does not verify, or not for
	// exactly this passkey or link: nothing was added, begin again.
	ErrSignatureRefused error = &kernel.RefusalError{
		Text:   "your passkey did not confirm this: nothing was added or issued, start again",
		Public: "Your passkey did not confirm this, so nothing was added or issued. Start again.",
	}
)

// AuthConfig is what the auth use cases are configured with.
type AuthConfig struct {
	// Origins is the allow-list of origins the owner's browser may use.
	Origins identity.Origins
	// Sessions is how long sessions last.
	Sessions identity.SessionPolicy
	// DemoSessions turns the demo authenticator on; it works only on a
	// database with the demo marker as well.
	DemoSessions bool
}

// Auth is the authentication use cases (author decision, auth split):
// authenticators prove who is at the browser, always the owner (GR-2), and
// with what scope; Auth then issues an opaque, revocable session, and lets
// an owner session manage passkeys, script tokens and enrollment links.
type Auth struct {
	store      AuthStore
	ceremonies Ceremonies
	tokens     *Tokens
	demo       DemoMarker
	cfg        AuthConfig
	now        func() time.Time
	random     io.Reader
	grants     *Grants
	outbox     ChangeOutbox
	kinds      ApprovalKinds
	// contexts opens the transactions in which contexts' takers and enders run.
	contexts  ApprovalStore
	callbacks *Callbacks
	// later runs what is written after a call's answer, and unaudited hears why
	// such a write failed (WithUnaudited).
	later     afterAnswers
	unaudited func(error)
}

// AuthOption configures the auth use cases.
type AuthOption func(*Auth)

// WithChangeOutbox gives the auth use cases the outbox that keeps the owner's
// changes in the other contexts together with their audit entries
// (RecordOwnerChange). Without it such a change is refused as unavailable.
func WithChangeOutbox(o ChangeOutbox) AuthOption {
	return func(a *Auth) { a.outbox = o }
}

// WithGrants gives the auth use cases the owner's grants (D-209): the
// owner's session can then create, revoke and list them, and revoking a
// script token ends its grants. Without them, those calls are refused.
func WithGrants(g *Grants) AuthOption {
	return func(a *Auth) { a.grants = g }
}

// NewAuth returns the auth use cases over store, ceremonies, the script
// token use cases and the demo marker, reading the time from now and
// secrets from random; a nil random is crypto/rand.Reader.
func NewAuth(store AuthStore, ceremonies Ceremonies, tokens *Tokens, demo DemoMarker, cfg AuthConfig, now func() time.Time, random io.Reader, opts ...AuthOption) (*Auth, error) {
	if err := cfg.Sessions.Validate(); err != nil {
		return nil, fmt.Errorf("auth: %w", err)
	}
	if len(cfg.Origins.List()) == 0 {
		return nil, fmt.Errorf("auth: %w: no allowed origins", identity.ErrInvalidOrigin)
	}
	if random == nil {
		random = rand.Reader
	}
	a := &Auth{store: store, ceremonies: ceremonies, tokens: tokens, demo: demo, cfg: cfg, now: now, random: random, contexts: store, callbacks: NewCallbacks(0, 0, nil)}
	for _, o := range opts {
		o(a)
	}
	if err := a.kinds.Validate(); err != nil {
		return nil, fmt.Errorf("auth: %w", err)
	}
	return a, nil
}

// Authenticated is what an authenticator proved: the owner, with the scope
// the session gets.
type Authenticated struct {
	Owner identity.Owner
	// Person is the ID of the person who proved it: the owner's when empty.
	// A viewer's session has read scope.
	Person        string
	Scope         identity.SessionScope
	Authenticator identity.Authenticator
	// Passkey is the credential ID of the passkey that proved it; nil for
	// another authenticator.
	Passkey []byte
	// by is that passkey before and after this use, which is recorded with the
	// session (issueSession); nil when the use needs no record.
	by *signer
}

// Proof is what the browser sends to finish an authentication: the
// ceremony and its credential, for a passkey; nothing, for the demo.
type Proof struct {
	CeremonyID string
	Credential []byte
}

// Authenticator proves who is at the browser on origin (author decision,
// auth split). Every authenticator resolves to the single owner.
type Authenticator interface {
	Authenticate(ctx context.Context, origin identity.Origin, proof Proof) (Authenticated, error)
}

// NewSession is a session just issued, with its token, shown only once.
type NewSession struct {
	Session identity.Session
	Token   string
}

// Login runs authenticator on the allowed origin text with proof and, when
// it succeeds, issues a session on that origin's host. Either way it writes
// an audit entry (D-211): the session and its sign-in commit together, and a
// refusal is recorded on its own (see refused).
func (a *Auth) Login(ctx context.Context, authenticator Authenticator, origin string, proof Proof) (NewSession, error) {
	o, err := a.origin(origin)
	if err != nil {
		return NewSession{}, a.refused(ctx, err)
	}
	got, err := authenticator.Authenticate(ctx, o, proof)
	if err != nil {
		return NewSession{}, a.refused(ctx, fmt.Errorf("authenticating: %w", err))
	}
	ns, err := a.issueSession(ctx, &got, o)
	if err != nil {
		return NewSession{}, a.refused(ctx, err)
	}
	return ns, nil
}

// Session returns the session of token when it may be used now on origin's
// host for what want allows, recording its use. Otherwise it fails with an
// error wrapping ErrInvalidSession or, for a valid session without the
// scope, ErrForbidden. A zero origin skips the host check. A session of the
// demo authenticator is one only while demo sessions are available: it ends
// with the demo, however long it still had to run.
func (a *Auth) Session(ctx context.Context, origin identity.Origin, token string, want identity.SessionScope) (identity.Session, error) {
	id, key, err := identity.ParseSessionToken(token)
	if err != nil {
		return identity.Session{}, fmt.Errorf("%w: %w", ErrInvalidSession, err)
	}
	s, hash, err := a.store.Session(ctx, id)
	if errors.Is(err, ErrUnknownSession) {
		return identity.Session{}, fmt.Errorf("%w: unknown", ErrInvalidSession)
	}
	if err != nil {
		return identity.Session{}, fmt.Errorf("checking a session: %w", err)
	}
	if !identity.KeyMatches(key, hash) {
		return identity.Session{}, fmt.Errorf("%w: key does not match", ErrInvalidSession)
	}
	now := a.now().UTC()
	if err := a.checkUsable(ctx, &s, origin, want, now); err != nil {
		return identity.Session{}, err
	}
	touched, store := s.Touched(now)
	if store {
		if err := a.store.TouchSession(ctx, s.ID, touched.LastSeenAt); err != nil {
			return identity.Session{}, fmt.Errorf("recording a session's use: %w", err)
		}
	}
	return touched, nil
}

// Logout revokes the session of token, of any scope.
func (a *Auth) Logout(ctx context.Context, origin, token string) error {
	_, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeRead)
	if err != nil {
		return err
	}
	err = within(ctx, a.store, func(ctx context.Context) error {
		if revokeErr := a.store.RevokeSession(ctx, s.ID, a.now().UTC()); revokeErr != nil {
			return fmt.Errorf("revoking the session: %w", revokeErr)
		}
		return a.record(ctx, ownerActor(&s), identity.ActionSignOut, identity.OutcomeOK, identity.Ref{Kind: identity.RefSession, ID: string(s.ID)})
	})
	if err != nil {
		return fmt.Errorf("logging out: %w", err)
	}
	return nil
}

// WhoAmI returns the owner and the session of token, of any scope.
func (a *Auth) WhoAmI(ctx context.Context, origin, token string) (identity.Owner, identity.Session, error) {
	owner, s, _, err := a.Identify(ctx, origin, token)
	return owner, s, err
}

// Identify returns the owner, the session of token, of any scope, and the
// person the session is of.
func (a *Auth) Identify(ctx context.Context, origin, token string) (identity.Owner, identity.Session, identity.Person, error) {
	_, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeRead)
	if err != nil {
		return identity.Owner{}, identity.Session{}, identity.Person{}, err
	}
	owner, err := a.store.Owner(ctx)
	if err != nil {
		return identity.Owner{}, identity.Session{}, identity.Person{}, fmt.Errorf("loading the owner: %w", err)
	}
	person := identity.OwnerPerson(&owner)
	if s.OfViewer() {
		if person, err = a.store.Person(ctx, s.Person()); err != nil {
			return identity.Owner{}, identity.Session{}, identity.Person{}, fmt.Errorf("loading the session's person: %w", err)
		}
		person.Handle = nil
	}
	return owner, s, person, nil
}

// SignedOut is what SignOutEverywhere ended.
type SignedOut struct {
	// Sessions is how many sessions it revoked.
	Sessions int
	// Approvals is how many approvals it took back that nothing had used, and requests it
	// ended.
	Approvals int
	// Invites are the invitations of viewers it left that can still be used, oldest
	// first.
	Invites []Invite
}

// SignOutEverywhere revokes every session, on every host and of either
// scope, the owner session of token among them (D-183), and returns how
// many it revoked. With withdraw it also takes the approvals back (D-276), which a
// session that ends does not: every open request ends, no approval that wasn't used
// yet can be, and what a used one did is undone as far as nothing acted on it
// (ApprovalRules.Voider), whichever passkey signed it. The owner's own unused links that a session issued are cancelled with them
// (endLinks): each is a way back in. Viewers' invitations stay, and it returns those
// that can still be used. It needs an owner session but no recent
// passkey check: it only takes ways in away.
func (a *Auth) SignOutEverywhere(ctx context.Context, origin, token string, withdraw bool) (SignedOut, error) {
	_, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return SignedOut{}, err
	}
	var (
		out   SignedOut
		voids []identity.ApprovalID
	)
	err = within(ctx, a.store, func(ctx context.Context) error {
		var revokeErr error
		if out.Sessions, revokeErr = a.store.RevokeSessions(ctx, a.now().UTC()); revokeErr != nil {
			return fmt.Errorf("revoking every session: %w", revokeErr)
		}
		if withdraw {
			var endErr error
			if voids, endErr = a.endRound(ctx); endErr != nil {
				return endErr
			}
		}
		if recordErr := a.record(ctx, ownerActor(&s), identity.ActionSignOutEverywhere, identity.OutcomeOK); recordErr != nil {
			return recordErr
		}
		if endErr := a.endLinks(ctx, &s, nil); endErr != nil {
			return endErr
		}
		var listErr error
		out.Invites, listErr = a.pendingInvites(ctx)
		return listErr
	})
	if err != nil {
		return SignedOut{}, fmt.Errorf("signing out everywhere: %w", err)
	}
	if withdraw {
		a.letGoSoon(ctx, voids...)
		out.Approvals = a.withdrawVoidSoon(ctx, ownerActor(&s))
	}
	return out, nil
}

// Principal is who a read API bearer token stands for: the owner or a viewer
// through a session, or a script token.
type Principal struct {
	// Session is the session's ID; empty for a script token.
	Session identity.SessionID
	// Viewer is the ID of the viewer whose session it is; empty for the
	// owner's, a demo session and a script token.
	Viewer string
	// ScriptToken is the script token's ID; empty for a session.
	ScriptToken identity.ScriptTokenID
	// Demo is whether the session came from the demo authenticator.
	Demo bool
	// Owner is whether the session is the owner's own: not a viewer's and
	// not the demo's. Only PrincipalOfSession sets it, so a Principal built
	// by hand is never the owner.
	Owner bool
}

// PrincipalOfSession returns who the session s stands for: the viewer whose
// session it is, the demo, or the owner. Every Principal of a session is
// built here, so none can leave out who the session is of.
func PrincipalOfSession(s *identity.Session) Principal {
	p := Principal{Session: s.ID, Demo: s.Authenticator == identity.AuthenticatorDemo}
	if s.OfViewer() {
		p.Viewer = s.Person()
	}
	p.Owner = p.Viewer == "" && !p.Demo
	return p
}

// Caller returns who p is to the authorizer (D-163): a session from the
// demo authenticator is a demo session, a viewer's session the viewer, an
// owner's session the owner, and a script token itself. It fails closed: a
// session that is none of those is nobody, which the authorizer refuses.
func (p Principal) Caller() identity.Caller {
	switch {
	case p.Session != "" && p.Viewer != "":
		return identity.Caller{Holder: identity.HolderViewer, ID: p.Viewer}
	case p.Session != "" && p.Demo:
		return identity.Caller{Holder: identity.HolderDemoSession, ID: string(p.Session)}
	case p.Session != "" && p.Owner:
		return identity.Caller{Holder: identity.HolderOwner, ID: string(p.Session)}
	case p.Session != "":
		return identity.Caller{}
	case p.ScriptToken != "":
		return identity.Caller{Holder: identity.HolderScriptToken, ID: string(p.ScriptToken)}
	}
	return identity.Caller{}
}

// Authenticate checks a read API bearer token: a session of any scope (read
// is the least), or a read-scoped script token (D-27). An invalid token
// fails with an error wrapping ErrInvalidToken; a store failure with
// another error. Errors never contain the token.
func (a *Auth) Authenticate(ctx context.Context, token string) (Principal, error) {
	if strings.HasPrefix(token, identity.SessionPrefix) {
		s, err := a.Session(ctx, identity.Origin{}, token, identity.SessionScopeRead)
		if errors.Is(err, ErrInvalidSession) || errors.Is(err, ErrForbidden) {
			return Principal{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
		}
		if err != nil {
			return Principal{}, err
		}
		return PrincipalOfSession(&s), nil
	}
	if err := a.tokens.Verify(ctx, token, identity.ScopeRead); err != nil {
		return Principal{}, err
	}
	id, _, err := identity.ParseSecret(token)
	if err != nil {
		return Principal{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}
	return Principal{ScriptToken: id}, nil
}

// LoginMethods is what the login page can offer on an origin.
type LoginMethods struct {
	// PasskeyRegistered is whether a passkey exists for the origin's host.
	PasskeyRegistered bool
	// DemoSessions is whether the demo authenticator would issue a session.
	DemoSessions bool
	// DemoLoading is whether demo sessions are on but the database doesn't
	// carry the demo marker yet: the demo data is still loading.
	DemoLoading bool
}

// LoginMethods returns what the login page can offer on the allowed origin
// text.
func (a *Auth) LoginMethods(ctx context.Context, origin string) (LoginMethods, error) {
	o, err := a.origin(origin)
	if err != nil {
		return LoginMethods{}, err
	}
	keys, err := a.store.Passkeys(ctx)
	if err != nil {
		return LoginMethods{}, fmt.Errorf("listing passkeys: %w", err)
	}
	var m LoginMethods
	for i := range keys {
		if keys[i].RPID == o.RPID() {
			m.PasskeyRegistered = true
		}
	}
	demo, err := a.demoState(ctx)
	if err != nil {
		return LoginMethods{}, err
	}
	m.DemoSessions = identity.DemoSessionsAvailable(demo.sessions, demo.marked)
	m.DemoLoading = identity.DemoLoading(demo.sessions, demo.marked)
	return m, nil
}

// DemoLoading reports whether the core runs with demo sessions on while
// the database doesn't carry the demo marker yet (identity.DemoLoading):
// what the first-run wizard would write is refused until the demo loader
// has marked the database.
func (a *Auth) DemoLoading(ctx context.Context) (bool, error) {
	demo, err := a.demoState(ctx)
	if err != nil {
		return false, err
	}
	return identity.DemoLoading(demo.sessions, demo.marked), nil
}

// Demo returns the demo authenticator: a read-scoped session for the owner
// without credentials (author decision, demo read-only sessions), only when
// the core runs with demo sessions on AND the database carries the demo
// marker. Otherwise it fails with ErrForbidden.
func (a *Auth) Demo() DemoAuthenticator { return DemoAuthenticator{auth: a} }

// DemoAuthenticator is the demo authenticator (see Auth.Demo).
type DemoAuthenticator struct {
	auth *Auth
}

// Authenticate implements Authenticator: the owner, read scope, when demo
// sessions are available.
func (d DemoAuthenticator) Authenticate(ctx context.Context, _ identity.Origin, _ Proof) (Authenticated, error) {
	ok, err := d.auth.demoAvailable(ctx)
	if err != nil {
		return Authenticated{}, err
	}
	if !ok {
		return Authenticated{}, fmt.Errorf("%w: demo sessions are off", ErrForbidden)
	}
	owner, err := d.auth.ensureOwner(ctx)
	if err != nil {
		return Authenticated{}, err
	}
	return Authenticated{Owner: owner, Scope: identity.SessionScopeRead, Authenticator: identity.AuthenticatorDemo}, nil
}

// issueSession stores a new session for got on o's host, in one transaction with
// its audit entry and the use of the passkey that signed it in. So a passkey that
// was removed since it was checked signs nothing in, and one removed after ends
// this session too (RemovePasskey).
func (a *Auth) issueSession(ctx context.Context, got *Authenticated, o identity.Origin) (NewSession, error) {
	id, err := a.randomHex(identity.IDBytes)
	if err != nil {
		return NewSession{}, fmt.Errorf("issuing a session: %w", err)
	}
	key := make([]byte, identity.KeyBytes)
	if _, readErr := io.ReadFull(a.random, key); readErr != nil {
		return NewSession{}, fmt.Errorf("issuing a session: random key: %w", readErr)
	}
	s, err := identity.NewSession(identity.SessionID(id), got.Authenticator, got.Scope, o.RPID(), a.nowSecond(), a.cfg.Sessions)
	if err != nil {
		return NewSession{}, fmt.Errorf("issuing a session: %w", err)
	}
	if s, err = signedIn(&s, got); err != nil {
		return NewSession{}, fmt.Errorf("issuing a session: %w", err)
	}
	err = a.briefly(ctx, func(ctx context.Context) error {
		if got.by != nil {
			if useErr := a.usePasskey(ctx, got.by); useErr != nil {
				return useErr
			}
		}
		if saveErr := a.store.SaveSession(ctx, &s, identity.HashKey(key)); saveErr != nil {
			return fmt.Errorf("saving the session: %w", saveErr)
		}
		refs := []identity.Ref{{Kind: identity.RefSession, ID: string(s.ID)}}
		if s.OfViewer() {
			refs = append(refs, identity.Ref{Kind: identity.RefPerson, ID: s.Person()})
		}
		return a.record(ctx, ownerActor(&s), identity.ActionSignIn, identity.OutcomeOK, refs...)
	})
	if err != nil {
		return NewSession{}, fmt.Errorf("issuing a session: %w", err)
	}
	return NewSession{Session: s, Token: identity.FormatSessionToken(s.ID, key)}, nil
}

// signedIn returns s as what got proved: signed in by its passkey, which is
// the session's first passkey check (D-183), and a viewer's when a viewer
// proved it.
func signedIn(s *identity.Session, got *Authenticated) (identity.Session, error) {
	out := *s
	var err error
	if got.Passkey != nil {
		if out, err = out.SignedInWithPasskey(got.Passkey); err != nil {
			return identity.Session{}, fmt.Errorf("signing in with a passkey: %w", err)
		}
	}
	if got.Person != "" && got.Person != identity.OwnerPersonID {
		if out, err = out.ForViewer(got.Person); err != nil {
			return identity.Session{}, fmt.Errorf("a viewer's session: %w", err)
		}
	}
	return out, nil
}

// recentOwner checks the allowed origin text and the owner session of
// token on it, which must have had a passkey check within
// identity.PasskeyCheckWindow (D-183); otherwise the error wraps
// ErrPasskeyCheckRequired.
func (a *Auth) recentOwner(ctx context.Context, origin, token string) (identity.Session, error) {
	_, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return identity.Session{}, err
	}
	if err := s.CheckRecentPasskey(a.now().UTC()); err != nil {
		return identity.Session{}, fmt.Errorf("%w: %w", ErrPasskeyCheckRequired, err)
	}
	return s, nil
}

// sessionOn checks the allowed origin text and the session of token on it
// for want.
func (a *Auth) sessionOn(ctx context.Context, origin, token string, want identity.SessionScope) (identity.Origin, identity.Session, error) {
	o, err := a.origin(origin)
	if err != nil {
		return identity.Origin{}, identity.Session{}, err
	}
	s, err := a.Session(ctx, o, token, want)
	if err != nil {
		return identity.Origin{}, identity.Session{}, err
	}
	return o, s, nil
}

// origin parses text and checks it against the allow-list; a bad or
// disallowed origin is ErrForbidden.
func (a *Auth) origin(text string) (identity.Origin, error) {
	o, err := a.cfg.Origins.Allowed(text)
	if err != nil {
		return identity.Origin{}, fmt.Errorf("%w: %w", ErrForbidden, err)
	}
	return o, nil
}

// randomHex returns n random bytes in lowercase hex.
func (a *Auth) randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := io.ReadFull(a.random, b); err != nil {
		return "", fmt.Errorf("random ID: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// nowSecond returns now in UTC without its fraction of a second, as stored.
func (a *Auth) nowSecond() time.Time { return a.now().UTC().Truncate(time.Second) }

// demoAvailable reports whether both conditions for demo sessions hold:
// the configuration turns them on, and the database carries the demo
// marker (identity.DemoSessionsAvailable).
func (a *Auth) demoAvailable(ctx context.Context) (bool, error) {
	demo, err := a.demoState(ctx)
	if err != nil {
		return false, err
	}
	return identity.DemoSessionsAvailable(demo.sessions, demo.marked), nil
}

// checkUsable refuses the session s where it may not be used at now on
// origin's host for what want allows, and one of the demo authenticator
// once demo sessions aren't available.
func (a *Auth) checkUsable(ctx context.Context, s *identity.Session, origin identity.Origin, want identity.SessionScope, now time.Time) error {
	rpID := ""
	if !origin.IsZero() {
		rpID = origin.RPID()
	}
	if err := s.Check(now, rpID, want); err != nil {
		if errors.Is(err, identity.ErrSessionScope) {
			return fmt.Errorf("%w: %w", ErrForbidden, err)
		}
		return fmt.Errorf("%w: %w", ErrInvalidSession, err)
	}
	if s.Authenticator != identity.AuthenticatorDemo {
		return nil
	}
	available, err := a.demoAvailable(ctx)
	if err != nil {
		return fmt.Errorf("checking a session: %w", err)
	}
	if !available {
		return fmt.Errorf("%w: demo sessions are off", ErrInvalidSession)
	}
	return nil
}

// demoFlags is what the demo rules decide on: whether the configuration
// turns demo sessions on, and whether the database carries the demo
// marker.
type demoFlags struct {
	sessions, marked bool
}

// demoState returns the demo flags. The marker is read only when the
// configuration turns demo sessions on; otherwise it counts as absent.
func (a *Auth) demoState(ctx context.Context) (demoFlags, error) {
	if !a.cfg.DemoSessions || a.demo == nil {
		return demoFlags{}, nil
	}
	marked, err := a.demo.DemoMarked(ctx)
	if err != nil {
		return demoFlags{}, fmt.Errorf("reading the demo marker: %w", err)
	}
	return demoFlags{sessions: true, marked: marked}, nil
}

// ensureOwner returns the owner, creating them with a random handle on
// first use.
func (a *Auth) ensureOwner(ctx context.Context) (identity.Owner, error) {
	owner, err := a.store.Owner(ctx)
	if err == nil {
		return owner, nil
	}
	if !errors.Is(err, ErrNoOwner) {
		return identity.Owner{}, fmt.Errorf("loading the owner: %w", err)
	}
	handle := make([]byte, identity.OwnerHandleBytes)
	if _, readErr := io.ReadFull(a.random, handle); readErr != nil {
		return identity.Owner{}, fmt.Errorf("creating the owner: random handle: %w", readErr)
	}
	candidate, err := identity.NewOwner(handle, a.nowSecond())
	if err != nil {
		return identity.Owner{}, fmt.Errorf("creating the owner: %w", err)
	}
	owner, err = a.store.EnsureOwner(ctx, candidate)
	if err != nil {
		return identity.Owner{}, fmt.Errorf("creating the owner: %w", err)
	}
	return owner, nil
}
