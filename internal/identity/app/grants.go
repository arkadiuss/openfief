package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// Errors of the grant use cases. Every error they return wraps one of these
// or ErrInvalidRequest and ErrNotFound, or is a store failure.
var (
	// ErrGrantNotProjected reports a grant change that is stored, and
	// recorded in the audit log, but that the authorization model could not
	// take: SpiceDB is ahead or behind the grants table until the change is
	// made again, which is idempotent, or the core's next start reconciles
	// them. An error says what failed, never what was granted.
	ErrGrantNotProjected error = &kernel.RefusalError{
		Text:   "stored, but not passed on to the authorization model",
		Public: "The change is saved, but not yet in force: OpenFief couldn't pass it on to what checks access. It keeps trying; check again in a moment.",
	}
	// ErrDirectoryUnknown reports a holder or target the core can't tell is
	// there now, such as a plugin outside a cluster or before its cache has
	// synced. It refuses a new grant, and never revokes one.
	ErrDirectoryUnknown error = &kernel.RefusalError{
		Text:   "can't tell whether it exists yet",
		Public: "OpenFief can't tell yet whether this exists, so nothing was changed. Try again in a moment.",
	}
	// ErrTokenNotCreated reports, with ErrGrantNotProjected, a script token that
	// wasn't issued, or was revoked at once, because its grants could not reach
	// the authorization model.
	ErrTokenNotCreated error = &kernel.RefusalError{
		Text:   "no token: its grants could not reach the authorization model",
		Public: "The token wasn't created, because OpenFief couldn't reach what checks access. Try again in a moment.",
	}
	// ErrTokenLeft reports, with ErrGrantNotProjected, a script token that was
	// issued without its grants and couldn't be revoked.
	ErrTokenLeft error = &kernel.RefusalError{
		Text:   "a token was issued without its grants, and must be revoked by hand",
		Public: "The token was created but can't be used, and OpenFief couldn't take it back. Revoke it in the list of script tokens.",
	}
	// ErrTokenRevoked reports a token that was issued and then revoked
	// because its grants could not reach the authorization model, or named
	// something that was deleted, or it was revoked, meanwhile:
	// no secret is returned for it, and the token views nothing.
	ErrTokenRevoked = errors.New("issued and revoked again: its grant could not reach the authorization model")
)

// revokeTimeout bounds the revocation of a token whose grant could not be
// passed on, which runs even when the caller's own context has ended.
const revokeTimeout = 30 * time.Second

// GrantStore keeps grants (D-209): the source of truth for who may view
// what, which the authorization model only projects. A grant and its audit
// entry share a transaction (Atomic, Auditor). *identity/postgres.Store
// implements it.
type GrantStore interface {
	Atomic
	Auditor
	// SaveGrant stores g as in force. It stores nothing and returns false
	// when a grant of g's target to g's holder is in force already.
	SaveGrant(ctx context.Context, g *identity.Grant) (bool, error)
	// RevokeGrants ends, as of at, every grant in force that m selects and
	// returns them as ended. A zero m selects every grant.
	RevokeGrants(ctx context.Context, m identity.GrantMatch, at time.Time) ([]identity.Grant, error)
	// Grants returns the grants m selects, oldest first and in ID order:
	// those in force only, or the ended ones too.
	Grants(ctx context.Context, m identity.GrantMatch, inForceOnly bool) ([]identity.Grant, error)
	// RevokeReplaced ends, as of at, every grant in force of the view plugin holder that
	// install didn't get (PluginInstall.Got) and returns them as ended. It names install
	// in each of the others that names none.
	RevokeReplaced(ctx context.Context, holder identity.GrantHolder, install identity.PluginInstall, at time.Time) ([]identity.Grant, error)
	// GrantCutoverDone reports whether the cutover to SpiceDB ran (D-209).
	GrantCutoverDone(ctx context.Context) (bool, error)
	// MarkGrantCutover records that the cutover ran at at, and returns
	// false when it was recorded already.
	MarkGrantCutover(ctx context.Context, at time.Time) (bool, error)
}

// GrantProjector keeps the authorization model's copy of the grants in force
// (D-164): the relationship each grant stands for. Both calls are
// idempotent. *identity/spicedb.Syncer implements it; with the policy
// there is none, and grants are stored with no effect.
type GrantProjector interface {
	// ProjectGrants writes the relationship of each grant.
	ProjectGrants(ctx context.Context, grants []identity.Grant) error
	// UnprojectGrants removes the relationship of each grant.
	UnprojectGrants(ctx context.Context, grants []identity.Grant) error
}

// Directory says what the core's other contexts hold, so a grant never
// names a record that isn't there. cmd/core implements it over the ledger,
// the portfolio and the installed plugins.
type Directory interface {
	// TargetExists reports whether the account or sleeve t names is stored.
	// The household always is.
	TargetExists(ctx context.Context, t identity.GrantTarget) (bool, error)
	// ViewPluginInstalled returns the install of the view plugin instance with
	// this name, and whether there is one. It fails with an error wrapping
	// ErrDirectoryUnknown when the core can't tell.
	ViewPluginInstalled(ctx context.Context, instance string) (identity.PluginInstall, bool, error)
	// ViewPlugins returns the instance names of the installed view
	// plugins, those that hold or ask for the view capability, or an
	// error wrapping ErrDirectoryUnknown.
	ViewPlugins(ctx context.Context) ([]string, error)
	// AccessViewPlugins returns the instance names of the installed view
	// plugins that read with their own identity and so need grants (D-210):
	// those that hold or ask for the view capability, less the one that
	// serves browsers, which reads as the signed-in person, and any being
	// removed. It fails with an error wrapping ErrDirectoryUnknown when the
	// core can't tell.
	AccessViewPlugins(ctx context.Context) ([]string, error)
}

// Grants are the use cases of the owner's grants (D-209, D-211). Each change
// is stored with its audit entry in one transaction, so if the entry can't
// be written the grant isn't made or ended, and is then passed on to the
// authorization model.
type Grants struct {
	store  GrantStore
	tokens *Tokens
	dir    Directory
	proj   GrantProjector
	people PersonReader
	// demo says whether the database is a demo's, whose visitors can be a holder; nil where
	// they never are.
	demo DemoMarker
	now  func() time.Time
	// ping asks the authorization model whether it answers; nil with the
	// policy, which has nothing to ask.
	ping func(context.Context) error
	// enforced is whether the authorizer in use limits holders to their grants.
	enforced bool
	// behind is told that the authorization model may not hold what the table does;
	// nil when nobody repairs it.
	behind func()
	// theses are the thesis grants, whose holders are revoked with these; nil for none.
	theses *ThesisGrants
}

// NewGrants returns the grant use cases over store, checking script tokens
// with tokens and every other holder and target with dir, passing changes to
// proj (nil with the policy) and reading the time from now.
func NewGrants(store GrantStore, tokens *Tokens, dir Directory, proj GrantProjector, now func() time.Time) *Grants {
	return &Grants{store: store, tokens: tokens, dir: dir, proj: proj, now: now}
}

// PersonReader is what the grant use cases ask of the people: whether a viewer
// exists and is active. *identity/postgres.Store implements it.
type PersonReader interface {
	Person(ctx context.Context, id string) (identity.Person, error)
}

// WithPeople returns g granting to the viewers people knows: a grant names a
// viewer only while they are active. Without it, no viewer exists to grant.
func (g *Grants) WithPeople(people PersonReader) *Grants {
	g.people = people
	return g
}

// WithAuthorizer returns g knowing which authorizer answers, so Enforced says
// what it does: SpiceDB, and the policy over the grants table (GrantPolicy),
// both limit holders to their grants (D-209).
func (g *Grants) WithAuthorizer(a Authorizer) *Grants {
	g.enforced = EnforcesTokenGrants(a)
	return g
}

// Enforced reports whether the grants limit what holders view now: they do
// under either authorizer, SpiceDB or GrantPolicy (--authz=policy), which
// answers from the grants table. It is false only for an authorizer that lets
// every holder of read access view every account (Policy), or when none was
// given (WithAuthorizer).
func (g *Grants) Enforced() bool { return g.enforced }

// WithTheses returns g ending the thesis grants of a token or a viewer it revokes too.
func (g *Grants) WithTheses(theses *ThesisGrants) *Grants {
	g.theses = theses
	return g
}

// WithPing returns g asking ping, before it stores a token that is to hold
// grants, whether the authorization model answers: a model that doesn't makes
// the token's creation fail with an error wrapping ErrGrantNotProjected and
// store nothing. ping is nil with the policy.
func (g *Grants) WithPing(ping func(context.Context) error) *Grants {
	g.ping = ping
	return g
}

// WithRepair returns g telling behind, which must not block, each time a grant couldn't
// be passed on to the authorization model (ErrGrantNotProjected), or may not have been:
// whoever listens reconciles the two.
func (g *Grants) WithRepair(behind func()) *Grants {
	g.behind = behind
	return g
}

// Create grants target to holder on behalf of actor, which records it in the
// audit log in the same transaction as the grant, and passes it on to the
// authorization model. It returns the grant in force: granting what is
// granted already changes and records nothing, and only repeats the
// idempotent projection, which repairs a SpiceDB that missed it. A holder or
// target that doesn't exist fails with an error wrapping ErrNotFound, a
// malformed one, or a kind with no holder yet, with ErrInvalidRequest. What an
// uninstalled view plugin of the holder's name still held ends first.
func (g *Grants) Create(ctx context.Context, actor identity.Actor, holder identity.GrantHolder, target identity.GrantTarget) (identity.Grant, error) {
	grant, err := identity.NewGrant(holder, target, g.now().UTC().Truncate(time.Microsecond))
	if err != nil {
		return identity.Grant{}, fmt.Errorf("%w: %w", ErrInvalidRequest, err)
	}
	if requireErr := g.require(ctx, holder, target); requireErr != nil {
		return identity.Grant{}, requireErr
	}
	if _, replacedErr := g.dropReplaced(ctx, holder); replacedErr != nil {
		return identity.Grant{}, replacedErr
	}
	if bindErr := g.bind(ctx, &grant); bindErr != nil {
		return identity.Grant{}, bindErr
	}
	created, err := g.saveGrant(ctx, actor, &grant)
	if err != nil {
		return identity.Grant{}, err
	}
	if !created {
		if grant, err = g.inForceOf(ctx, holder, target); err != nil {
			return identity.Grant{}, err
		}
	}
	ended, err := g.pass(ctx, []identity.Grant{grant})
	return grant, errors.Join(goneMeanwhile(ended), err)
}

// Revoke ends the grant of target to holder on behalf of actor: the
// relationship is removed from the authorization model first, so a failure
// there changes nothing and the holder keeps no access the grants table
// has ended, and then the table and the audit entry commit together. Revoking a
// grant that ended already removes its relationship again and records
// nothing; one that never existed fails with an error wrapping ErrNotFound.
func (g *Grants) Revoke(ctx context.Context, actor identity.Actor, holder identity.GrantHolder, target identity.GrantTarget) error {
	m := identity.GrantMatch{Holder: holder, Target: target}
	if err := m.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidRequest, err)
	}
	if holder == (identity.GrantHolder{}) || target == (identity.GrantTarget{}) {
		return fmt.Errorf("%w: a grant has a holder and a target", ErrInvalidRequest)
	}
	n, err := g.revoke(ctx, actor, m)
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	ended, err := g.store.Grants(ctx, m, false)
	if err != nil {
		return fmt.Errorf("loading the grant: %w", err)
	}
	if len(ended) == 0 {
		return fmt.Errorf("%w: no such grant", ErrNotFound)
	}
	return g.settle(ctx, ended)
}

// RevokeHolder ends every grant in force of holder, each with its own audit
// entry by actor, and returns how many it ended: the grants of a script
// token that was revoked, or of a view plugin that was uninstalled (D-209). The holder
// must be gone; of a view plugin that is there again by now, installed anew, only what
// the ones before it held ends. The grants end in the table first, whether or not the authorization model
// answers, and an error wrapping ErrGrantNotProjected says that only the model may still
// hold them.
func (g *Grants) RevokeHolder(ctx context.Context, actor identity.Actor, holder identity.GrantHolder) (int, error) {
	if err := holder.Validate(); err != nil {
		return 0, fmt.Errorf("%w: %w", ErrInvalidRequest, err)
	}
	if holder.Kind == identity.GrantHolderViewPlugin {
		if install, again, err := g.dir.ViewPluginInstalled(ctx, holder.ID); err == nil && again && install.UID != "" {
			ended, endErr := g.endReplaced(ctx, actor, holder)
			return len(ended), errors.Join(endErr, g.settle(ctx, ended))
		}
	}
	return g.end(ctx, actor, identity.GrantMatch{Holder: holder})
}

// RevokeTarget ends every grant in force of target, each with its own audit
// entry by actor, and returns how many it ended: the grants of a sleeve that
// was deleted (D-120), so a sleeve created later under the same ID doesn't
// inherit them. The target must be gone, as RevokeHolder's holder.
func (g *Grants) RevokeTarget(ctx context.Context, actor identity.Actor, target identity.GrantTarget) (int, error) {
	if err := target.Validate(); err != nil {
		return 0, fmt.Errorf("%w: %w", ErrInvalidRequest, err)
	}
	return g.end(ctx, actor, identity.GrantMatch{Target: target})
}

// List returns the grants m selects, oldest first: those in force only, or
// the ended ones, the history, too.
func (g *Grants) List(ctx context.Context, m identity.GrantMatch, inForceOnly bool) ([]identity.Grant, error) {
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidRequest, err)
	}
	grants, err := g.store.Grants(ctx, m, inForceOnly)
	if err != nil {
		return nil, fmt.Errorf("listing grants: %w", err)
	}
	return grants, nil
}

// InForce returns every grant in force, which the authorization model's
// reconcile writes as relationships.
func (g *Grants) InForce(ctx context.Context) ([]identity.Grant, error) {
	all, err := g.List(ctx, identity.GrantMatch{}, true)
	if err != nil {
		return nil, err
	}
	return g.grantableHere(ctx, all)
}

// RevokeToken revokes the script token id as Tokens.Revoke does, ends its
// grants and records both in the audit log, all in one transaction (D-209,
// D-211), and then removes the grants from the authorization model: the
// token no longer authenticates, so a failure there leaves nothing viewable
// and fails with an error wrapping ErrGrantNotProjected, which the next
// start's reconcile repairs. It is RevokeToken with grants.
func (g *Grants) RevokeToken(ctx context.Context, actor identity.Actor, id identity.ScriptTokenID) error {
	holder := identity.GrantHolder{Kind: identity.GrantHolderScriptToken, ID: string(id)}
	var ended []identity.Grant
	err := within(ctx, g.store, func(ctx context.Context) error {
		if revokeErr := RevokeToken(ctx, g.store, g.tokens, actor, id); revokeErr != nil {
			return revokeErr
		}
		var endErr error
		ended, endErr = g.revokeStored(ctx, actor, identity.GrantMatch{Holder: holder})
		return endErr
	})
	if err != nil {
		return err
	}
	_, err = g.afterRevocation(ctx, actor, holder, ended)
	return err
}

// NewToken is what the owner chooses when creating a script token (D-210):
// its name, how long it lasts, whether it may use MCP (D-213), and the grants
// it starts with.
type NewToken struct {
	Name string
	// TTL is the token's lifetime, at most identity.MaxTTL.
	TTL time.Duration
	// MCPAllowed is stored with the token and changes nothing until MCP is
	// served.
	MCPAllowed bool
	// Targets are the grants the token is given: accounts, sleeves or the
	// household. None leaves a token that views nothing under SpiceDB.
	Targets []identity.GrantTarget
}

// IssueToken creates a read-only token for actor as IssueToken does and,
// when household is set, its household grant (D-209): see IssueTokenWith.
func (g *Grants) IssueToken(ctx context.Context, actor identity.Actor, name string, ttl time.Duration, household bool) (identity.ScriptToken, string, error) {
	spec := NewToken{Name: name, TTL: ttl}
	if household {
		spec.Targets = []identity.GrantTarget{identity.Household()}
	}
	return g.IssueTokenWith(ctx, actor, &spec)
}

// IssueTokenWith creates a read-only token for actor and the grants spec
// names (D-209, D-210): the token, its grants and the audit entries of all of
// them in one transaction (D-211), and then the grants are written to the
// authorization model. If that write fails, the token is revoked at once,
// with its own audit entry, no secret is returned, and the error wraps
// ErrTokenRevoked and ErrGrantNotProjected; if the revocation fails too, the
// error says the token must be revoked by hand. Before storing anything it
// checks that every target exists, as an error wrapping ErrNotFound, and,
// when the token is to hold grants, that the model answers: a model that
// doesn't fails with an error wrapping ErrGrantNotProjected and stores
// nothing. A token without grants needs nothing of the model.
func (g *Grants) IssueTokenWith(ctx context.Context, actor identity.Actor, spec *NewToken) (identity.ScriptToken, string, error) {
	targets, err := g.checkTargets(ctx, spec.Targets)
	if err != nil {
		return identity.ScriptToken{}, "", err
	}
	if len(targets) > 0 && g.ping != nil {
		if pingErr := g.ping(ctx); pingErr != nil {
			return identity.ScriptToken{}, "", fmt.Errorf("%w: %w: the authorization model does not answer: %w", ErrTokenNotCreated, ErrGrantNotProjected, pingErr)
		}
	}
	tok, secret, grants, err := g.storeToken(ctx, actor, spec, targets)
	if err != nil {
		return identity.ScriptToken{}, "", err
	}
	if len(grants) == 0 {
		return tok, secret, nil
	}
	ended, projectErr := g.pass(ctx, grants)
	if projectErr = errors.Join(goneMeanwhile(ended), projectErr); projectErr == nil {
		return tok, secret, nil
	}
	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), revokeTimeout)
	defer cancel()
	// The grants never reached the model, so the removal RevokeToken then asks of it may fail too:
	// the token is revoked in the table either way, and the model holds nothing of it.
	if revokeErr := g.RevokeToken(rctx, actor, tok.ID); revokeErr != nil && !errors.Is(revokeErr, ErrGrantNotProjected) {
		return identity.ScriptToken{ID: tok.ID}, "", fmt.Errorf("token %s was issued but its grants could not reach the authorization model, and revoking it failed, so revoke it by hand: %w: %w", tok.ID, ErrTokenLeft, errors.Join(projectErr, revokeErr))
	}
	return identity.ScriptToken{ID: tok.ID}, "", fmt.Errorf("token %s: %w: %w: %w", tok.ID, ErrTokenNotCreated, ErrTokenRevoked, projectErr)
}

// UpdateGrants changes what holder may view on behalf of actor: it ends the
// grants of each target in remove, then makes those of each target in add,
// every change an audit entry (D-211) passed on to the authorization model as
// Create and Revoke do. Everything is checked before anything changes: the
// holder must exist, as must each target to add. Removing a grant holder
// doesn't hold, and adding one it holds already, change nothing. It returns
// the grants in force afterwards. A failure part way, which only a store or
// model outage causes, leaves the changes made before it, each of them
// audited, and the error says what failed.
func (g *Grants) UpdateGrants(ctx context.Context, actor identity.Actor, holder identity.GrantHolder, add, remove []identity.GrantTarget) ([]identity.Grant, error) {
	add, err := g.checkUpdate(ctx, holder, add, remove)
	if err != nil {
		return nil, err
	}
	for _, t := range remove {
		if revokeErr := g.Revoke(ctx, actor, holder, t); revokeErr != nil && !errors.Is(revokeErr, ErrNotFound) {
			return nil, revokeErr
		}
	}
	for _, t := range add {
		if _, createErr := g.Create(ctx, actor, holder, t); createErr != nil {
			return nil, createErr
		}
	}
	return g.List(ctx, identity.GrantMatch{Holder: holder}, true)
}

// ViewPluginAccess returns the installed view plugins that read with their
// own identity, in name order, each with its grants in force (D-210). An
// error wrapping ErrDirectoryUnknown says the core can't read the plugins
// now.
func (g *Grants) ViewPluginAccess(ctx context.Context) ([]ViewPluginAccess, error) {
	names, err := g.dir.AccessViewPlugins(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the view plugins: %w", err)
	}
	inForce, err := g.List(ctx, identity.GrantMatch{}, true)
	if err != nil {
		return nil, err
	}
	slices.Sort(names)
	out := make([]ViewPluginAccess, 0, len(names))
	for _, name := range names {
		out = append(out, ViewPluginAccess{Instance: name, Grants: grantsOf(inForce, identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: name})})
	}
	return out, nil
}

// Cutover is the step D-209 describes for the day SpiceDB takes over: every
// script token that may still be used and every installed view plugin that
// has no grant yet is given the household grant, so none loses or gains
// access silently, each with its own audit entry by actor, in one
// transaction with the record that the cutover ran. It runs once: a later
// call, a later start, changes nothing, so a token created afterwards, and
// given no grant, is not given one. A token or plugin that has a grant, or
// had one the owner revoked, is left as it is. It returns how many grants it
// made, and an error wrapping ErrDirectoryUnknown, with nothing done, when
// the installed plugins can't be listed yet.
func (g *Grants) Cutover(ctx context.Context, actor identity.Actor) (int, error) {
	done, err := g.store.GrantCutoverDone(ctx)
	if err != nil {
		return 0, fmt.Errorf("cutover: %w", err)
	}
	if done {
		return 0, nil
	}
	plugins, err := g.dir.ViewPlugins(ctx)
	if err != nil {
		return 0, fmt.Errorf("cutover: listing the view plugins: %w", err)
	}
	tokens, err := g.tokens.List(ctx)
	if err != nil {
		return 0, fmt.Errorf("cutover: %w", err)
	}
	var made []identity.Grant
	err = within(ctx, g.store, func(ctx context.Context) error {
		first, markErr := g.store.MarkGrantCutover(ctx, g.now().UTC())
		if markErr != nil {
			return fmt.Errorf("recording the cutover: %w", markErr)
		}
		if !first {
			return nil
		}
		var grantErr error
		made, grantErr = g.grantHousehold(ctx, actor, g.holdersToGrant(tokens, plugins))
		return grantErr
	})
	if err != nil {
		return 0, fmt.Errorf("cutover: %w", err)
	}
	ended, err := g.pass(ctx, made)
	return len(made) - ended, err
}

// Sweep ends, on behalf of actor, the grants in force that outlived the
// holder or the target they name: a script token that is unknown or was
// revoked, a view plugin that is no longer installed, or was uninstalled before the one
// installed now got its name, a viewer who was revoked, an
// account or a sleeve that is no longer stored. The core ends them with the record as
// it goes, and this repairs what a crash or an outage in between left (D-209): an
// account or a sleeve created later under the same ID would otherwise inherit
// them. What the core can't tell is there now (ErrDirectoryUnknown) is left
// alone.
//
// It returns how many grants it ended. One that can't be ended keeps no other: the
// sweep goes on and returns every such failure. An error wrapping ErrGrantNotProjected
// says that none was left in force in the table, and that only the authorization model
// may still hold some, which a reconcile takes from it.
func (g *Grants) Sweep(ctx context.Context, actor identity.Actor) (int, error) {
	inForce, err := g.InForce(ctx)
	if err != nil {
		return 0, err
	}
	var ended []identity.Grant
	var left error
	seen := map[identity.GrantMatch]bool{}
	for i := range inForce {
		for _, side := range []identity.GrantMatch{{Holder: inForce[i].Holder}, {Target: inForce[i].Target}} {
			if seen[side] {
				continue
			}
			seen[side] = true
			of, endErr := g.endIfGone(ctx, actor, side)
			ended, left = append(ended, of...), errors.Join(left, endErr)
		}
	}
	settleErr := g.settle(ctx, ended)
	if left != nil {
		return len(ended), left // the repair was told of what settle left, and the caller must not take that for all
	}
	return len(ended), settleErr
}

// afterRevocation follows the revocation of holder, once it is committed with the end of
// the grants in ended: it passes that on, and then ends the grants that holder was given
// while the revocation was still open, which neither side saw. One given later finds
// the holder gone (pass). Their thesis grants end here too. It returns how many more it
// ended of the others.
func (g *Grants) afterRevocation(ctx context.Context, actor identity.Actor, holder identity.GrantHolder, ended []identity.Grant) (int, error) {
	settleErr := g.settle(ctx, ended)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), revokeTimeout)
	defer cancel()
	n, err := g.end(ctx, actor, identity.GrantMatch{Holder: holder})
	if err != nil && !errors.Is(err, ErrGrantNotProjected) {
		err = fmt.Errorf("%w: ending what %s was given meanwhile: %w", ErrGrantNotProjected, holder.Kind, err)
	}
	return n, errors.Join(settleErr, err, g.endTheses(ctx, actor, holder))
}

// endTheses ends the thesis grants of a holder whose revocation is stored. A failure
// says so and is no failure of the revocation: the sweep ends them.
func (g *Grants) endTheses(ctx context.Context, actor identity.Actor, holder identity.GrantHolder) error {
	if g.theses == nil {
		return nil
	}
	if _, err := g.theses.RevokeHolder(ctx, actor, holder); err != nil {
		return fmt.Errorf("%w: the thesis grants: %w", ErrGrantNotProjected, err)
	}
	return nil
}

// fellBehind tells whoever repairs the authorization model that it may lack something.
func (g *Grants) fellBehind() {
	if g.behind != nil {
		g.behind()
	}
}

// endIfGone ends, in the table, the grants in force of the one holder or target side names
// when that is certainly gone, and returns them. It asks right before it ends them: a
// sleeve made again since the sweep began keeps what it was given.
func (g *Grants) endIfGone(ctx context.Context, actor identity.Actor, side identity.GrantMatch) ([]identity.Grant, error) {
	if side.Holder.Kind == identity.GrantHolderViewPlugin {
		return g.endReplaced(ctx, actor, side.Holder)
	}
	missing, err := g.missing(ctx, side)
	if err != nil || !missing {
		return nil, err
	}
	return g.endStored(ctx, actor, side)
}

// endReplaced ends, in the table, the grants in force of the view plugin holder that were
// given to one that is uninstalled, and returns them: all when none of that name is
// installed, and else those that name another install. One that names none, made before
// the core kept it, is this install's from here on, unless it is clearly older. When the
// core can't tell what is installed, none ends.
func (g *Grants) endReplaced(ctx context.Context, actor identity.Actor, holder identity.GrantHolder) ([]identity.Grant, error) {
	install, ok, err := g.dir.ViewPluginInstalled(ctx, holder.ID)
	if errors.Is(err, ErrDirectoryUnknown) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("looking for the view plugin: %w", err)
	}
	m := identity.GrantMatch{Holder: holder}
	if !ok {
		return g.endStored(ctx, actor, m)
	}
	if install.UID == "" {
		return nil, nil
	}
	held, err := g.store.Grants(ctx, m, true)
	if err != nil {
		g.fellBehind()
		return nil, fmt.Errorf("loading the grants of a view plugin: %w", err)
	}
	if !slices.ContainsFunc(held, func(of identity.Grant) bool { return of.HolderUID != install.UID }) {
		return nil, nil
	}
	return g.endBy(ctx, actor, func(ctx context.Context) ([]identity.Grant, error) {
		return g.store.RevokeReplaced(ctx, holder, install, g.now().UTC())
	})
}

// dropReplaced ends, as the core, what earlier view plugins of holder's name still hold
// (endReplaced), passes it on, and returns it. Of another kind of holder it ends nothing.
func (g *Grants) dropReplaced(ctx context.Context, holder identity.GrantHolder) ([]identity.Grant, error) {
	if holder.Kind != identity.GrantHolderViewPlugin {
		return nil, nil
	}
	ended, err := g.endReplaced(ctx, identity.Actor{Kind: identity.ActorSystem, ID: identity.SystemActorID}, holder)
	if err != nil {
		return nil, err
	}
	return ended, g.settle(ctx, ended)
}

// bind names, in a new grant of a view plugin, the install it is given to, and fails with
// an error wrapping ErrNotFound when there is none or it has no UID: a grant that names
// none would be taken for that of a plugin installed soon after under the name. pass finds
// out if the install is gone once the grant is stored.
func (g *Grants) bind(ctx context.Context, grant *identity.Grant) error {
	if grant.Holder.Kind != identity.GrantHolderViewPlugin {
		return nil
	}
	install, ok, err := g.dir.ViewPluginInstalled(ctx, grant.Holder.ID)
	if err != nil {
		return fmt.Errorf("looking for the view plugin: %w", err)
	}
	if !ok || install.UID == "" {
		return fmt.Errorf("%w: no such %s", ErrNotFound, grant.Holder.Kind)
	}
	grant.HolderUID = install.UID
	return nil
}

// end ends the grants in force that m selects, whose holder or target is gone: first in
// the table, and then in the authorization model. The other order (revoke) would leave
// them in the table while the model doesn't answer, for whatever gets the same name later.
// It returns how many it ended, also when the model couldn't be told.
func (g *Grants) end(ctx context.Context, actor identity.Actor, m identity.GrantMatch) (int, error) {
	ended, err := g.endStored(ctx, actor, m)
	if err != nil {
		return 0, err
	}
	return len(ended), g.settle(ctx, ended)
}

// endStored ends the grants in force that m selects in the table, with an audit entry
// each, in one transaction, and returns them. When that fails, the repair is told.
func (g *Grants) endStored(ctx context.Context, actor identity.Actor, m identity.GrantMatch) ([]identity.Grant, error) {
	return g.endBy(ctx, actor, func(ctx context.Context) ([]identity.Grant, error) {
		return g.store.RevokeGrants(ctx, m, g.now().UTC())
	})
}

// endBy is endStored for the grants that end ends and returns.
func (g *Grants) endBy(ctx context.Context, actor identity.Actor, end func(context.Context) ([]identity.Grant, error)) ([]identity.Grant, error) {
	var ended []identity.Grant
	err := within(ctx, g.store, func(ctx context.Context) error {
		var endErr error
		if ended, endErr = end(ctx); endErr != nil {
			return fmt.Errorf("ending the grants: %w", endErr)
		}
		return g.recordEnded(ctx, actor, ended)
	})
	if err != nil {
		g.fellBehind()
		return nil, fmt.Errorf("ending the grants of what is gone: %w", err)
	}
	return ended, nil
}

// revoke ends the grants in force that m selects: first in the authorization
// model, then, in one transaction, in the table with an audit entry each, and
// then in the model again, since a Create may have written one in between. When the
// table's change fails, the model gets back what it lost. Whatever fails, the repair is
// told. It returns how many it ended, also when that last step fails. It is for a holder and
// a target that are still there; end is for those that are gone.
func (g *Grants) revoke(ctx context.Context, actor identity.Actor, m identity.GrantMatch) (int, error) {
	inForce, err := g.store.Grants(ctx, m, true)
	if err != nil {
		g.fellBehind()
		return 0, fmt.Errorf("loading the grants to revoke: %w", err)
	}
	if len(inForce) == 0 {
		return 0, nil
	}
	if unprojectErr := g.unproject(ctx, inForce); unprojectErr != nil {
		return 0, unprojectErr
	}
	var ended []identity.Grant
	err = within(ctx, g.store, func(ctx context.Context) error {
		var revokeErr error
		ended, revokeErr = g.revokeStored(ctx, actor, m)
		return revokeErr
	})
	if err != nil {
		g.fellBehind()
		return 0, errors.Join(fmt.Errorf("revoking: %w", err), g.settle(ctx, inForce))
	}
	return len(ended), g.settle(ctx, ended)
}

// revokeStored ends the grants in force that m selects, with an audit entry
// each, inside the transaction ctx carries, and returns them as ended.
func (g *Grants) revokeStored(ctx context.Context, actor identity.Actor, m identity.GrantMatch) ([]identity.Grant, error) {
	ended, err := g.store.RevokeGrants(ctx, m, g.now().UTC())
	if err != nil {
		return nil, fmt.Errorf("ending the grants: %w", err)
	}
	if recordErr := g.recordEnded(ctx, actor, ended); recordErr != nil {
		return nil, recordErr
	}
	return ended, nil
}

// recordEnded appends an audit entry for each of ended, inside the transaction ctx carries.
func (g *Grants) recordEnded(ctx context.Context, actor identity.Actor, ended []identity.Grant) error {
	for i := range ended {
		if err := g.record(ctx, actor, identity.ActionGrantRevoked, &ended[i]); err != nil {
			return err
		}
	}
	return nil
}

// require checks that holder and target exist, as an error wrapping
// ErrNotFound when one is not there.
func (g *Grants) require(ctx context.Context, holder identity.GrantHolder, target identity.GrantTarget) error {
	ok, err := g.holderExists(ctx, holder)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: no such %s", ErrNotFound, holder.Kind)
	}
	if ok, err = g.dir.TargetExists(ctx, target); err != nil {
		return fmt.Errorf("looking for the %s: %w", target.Kind, err)
	}
	if !ok {
		return fmt.Errorf("%w: no such %s", ErrNotFound, target.Kind)
	}
	return nil
}

// grantableHere returns grants, without those of a demo's visitors on a database that isn't a
// demo's.
func (g *Grants) grantableHere(ctx context.Context, grants []identity.Grant) ([]identity.Grant, error) {
	others := make([]identity.Grant, 0, len(grants))
	for i := range grants {
		if grants[i].Holder.Kind != identity.GrantHolderDemoSession {
			others = append(others, grants[i])
		}
	}
	if len(others) == len(grants) {
		return grants, nil
	}
	if marked, err := g.demoMarked(ctx); err != nil || !marked {
		return others, err
	}
	return grants, nil
}

// demoMarked reports whether a demo's visitors can hold a grant here: only on a database with
// the demo marker.
func (g *Grants) demoMarked(ctx context.Context) (bool, error) {
	if g.demo == nil {
		return false, nil
	}
	marked, err := g.demo.DemoMarked(ctx)
	if err != nil {
		return false, fmt.Errorf("reading the demo marker: %w", err)
	}
	return marked, nil
}

// holderExists reports whether holder is a script token that may still be
// used, an installed view plugin, an active viewer, or the visitors of a demo
// on a demo's database.
func (g *Grants) holderExists(ctx context.Context, holder identity.GrantHolder) (bool, error) {
	switch holder.Kind {
	case identity.GrantHolderScriptToken:
		tok, err := g.tokens.Get(ctx, identity.ScriptTokenID(holder.ID))
		if errors.Is(err, ErrUnknownToken) {
			return false, nil
		}
		if err != nil {
			return false, fmt.Errorf("looking for the script token: %w", err)
		}
		return tok.Status(g.now()) == "active", nil
	case identity.GrantHolderViewPlugin:
		_, ok, err := g.dir.ViewPluginInstalled(ctx, holder.ID)
		if err != nil {
			return false, fmt.Errorf("looking for the view plugin: %w", err)
		}
		return ok, nil
	case identity.GrantHolderPerson:
		return g.viewerActive(ctx, holder.ID)
	case identity.GrantHolderDemoSession:
		return g.demoMarked(ctx)
	}
	return false, nil
}

// viewerActive reports whether id is a viewer the owner has not revoked.
func (g *Grants) viewerActive(ctx context.Context, id string) (bool, error) {
	if g.people == nil {
		return false, nil
	}
	p, err := g.people.Person(ctx, id)
	if errors.Is(err, ErrUnknownPerson) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("looking for the person: %w", err)
	}
	return p.IsViewer() && p.Active(), nil
}

// record appends the entry that actor did action to grant, naming its holder
// and its target by ID, inside the transaction ctx carries.
func (g *Grants) record(ctx context.Context, actor identity.Actor, action identity.AuditAction, grant *identity.Grant) error {
	e, err := identity.NewAuditEntry(g.now(), actor, action, identity.OutcomeOK, grant.Holder.Ref(), grant.Target.Ref())
	if err != nil {
		return fmt.Errorf("building an audit entry: %w", err)
	}
	if appendErr := g.store.AppendAudit(ctx, &e); appendErr != nil {
		return fmt.Errorf("appending an audit entry: %w", appendErr)
	}
	return nil
}

// pass passes grants that were just stored on to the authorization model. First it checks
// again that the holder and the target of each exist, and ends, as the core, one whose
// don't, or that was given to a view plugin installed anew since. What deletes or revokes a holder or a target ends the grants it finds once that
// is committed (afterRevocation), so of a grant made meanwhile one of the two sees the
// other, and a name another gets later never comes with a grant. It goes on when the
// caller has gone, for revokeTimeout at most. It returns how many ended so.
func (g *Grants) pass(ctx context.Context, grants []identity.Grant) (int, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), revokeTimeout)
	defer cancel()
	core := identity.Actor{Kind: identity.ActorSystem, ID: identity.SystemActorID}
	var failed error
	ended := 0
	for i := range grants {
		missing := g.require(ctx, grants[i].Holder, grants[i].Target)
		if missing == nil {
			replaced, dropErr := g.dropReplaced(ctx, grants[i].Holder)
			failed = errors.Join(failed, dropErr)
			if slices.ContainsFunc(replaced, func(e identity.Grant) bool { return e.Target == grants[i].Target }) {
				ended++
			}
			continue
		}
		if !errors.Is(missing, ErrNotFound) {
			failed = errors.Join(failed, missing)
			continue
		}
		n, endErr := g.end(ctx, core, identity.GrantMatch{Holder: grants[i].Holder, Target: grants[i].Target})
		ended += n
		failed = errors.Join(failed, endErr)
	}
	return ended, errors.Join(failed, g.settle(ctx, grants))
}

// goneMeanwhile returns an error wrapping ErrNotFound when grants ended because their
// holder or target was gone once they were stored.
func goneMeanwhile(ended int) error {
	if ended == 0 {
		return nil
	}
	return fmt.Errorf("%w: the holder or the target was deleted meanwhile", ErrNotFound)
}

// settleRounds is how often settle reads the grants again before it gives up,
// which only a grant that is given and ended over and over meanwhile takes.
const settleRounds = 5

// settle makes the authorization model, if there is one, agree with the table
// about the holder and target of each of grants, whether or not it is in
// force by now: it writes the relationship of those in force and removes the
// others', then reads the table again, until it finds what it wrote.
//
// Every change of the table ends with it, in whichever process, so changes at
// once leave no relationship behind whatever order their calls to the model
// land in: the last write there is followed by a read that agrees with it,
// and a change stored after that read still has its own write to come. No
// lock is held, which one process couldn't hold for another. It goes on when
// the caller has gone, for revokeTimeout at most.
func (g *Grants) settle(ctx context.Context, grants []identity.Grant) error {
	if g.proj == nil || len(grants) == 0 {
		return nil
	}
	grants = oncePerSide(grants)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), revokeTimeout)
	defer cancel()
	inForce, err := g.areInForce(ctx, grants)
	for range settleRounds {
		if err != nil {
			return err
		}
		if writeErr := g.write(ctx, grants, inForce); writeErr != nil {
			return writeErr
		}
		written := inForce
		if inForce, err = g.areInForce(ctx, grants); err == nil && slices.Equal(inForce, written) {
			return nil
		}
	}
	if err != nil {
		return err
	}
	g.fellBehind()
	return fmt.Errorf("%w: it kept changing meanwhile", ErrGrantNotProjected)
}

// oncePerSide returns the first of grants for each holder and target, in their order: a
// grant that ended and was given again is in the history more than once, but SpiceDB holds
// one relationship for it and refuses a call that names one twice.
func oncePerSide(grants []identity.Grant) []identity.Grant {
	seen := make(map[identity.GrantMatch]bool, len(grants))
	out := make([]identity.Grant, 0, len(grants))
	for i := range grants {
		if m := (identity.GrantMatch{Holder: grants[i].Holder, Target: grants[i].Target}); !seen[m] {
			seen[m] = true
			out = append(out, grants[i])
		}
	}
	return out
}

// areInForce reports for each of grants whether its holder holds its target now,
// by that grant or another.
func (g *Grants) areInForce(ctx context.Context, grants []identity.Grant) ([]bool, error) {
	out := make([]bool, len(grants))
	for i := range grants {
		found, err := g.store.Grants(ctx, identity.GrantMatch{Holder: grants[i].Holder, Target: grants[i].Target}, true)
		if err != nil {
			g.fellBehind()
			return nil, fmt.Errorf("%w: reading the grants again: %w", ErrGrantNotProjected, err)
		}
		out[i] = len(found) > 0
	}
	return out, nil
}

// write writes those of grants that are in force to the authorization model and
// removes the others.
func (g *Grants) write(ctx context.Context, grants []identity.Grant, inForce []bool) error {
	var held, ended []identity.Grant
	for i := range grants {
		if inForce[i] {
			held = append(held, grants[i])
		} else {
			ended = append(ended, grants[i])
		}
	}
	if err := g.unproject(ctx, ended); err != nil {
		return fmt.Errorf("%w: %w", ErrGrantNotProjected, err)
	}
	return g.project(ctx, held)
}

// project writes grants to the authorization model, if there is one.
func (g *Grants) project(ctx context.Context, grants []identity.Grant) error {
	if g.proj == nil || len(grants) == 0 {
		return nil
	}
	if err := g.proj.ProjectGrants(ctx, grants); err != nil {
		g.fellBehind()
		return fmt.Errorf("%w: %w", ErrGrantNotProjected, err)
	}
	return nil
}

// unproject removes grants from the authorization model, if there is one.
func (g *Grants) unproject(ctx context.Context, grants []identity.Grant) error {
	if g.proj == nil || len(grants) == 0 {
		return nil
	}
	if err := g.proj.UnprojectGrants(ctx, grants); err != nil {
		g.fellBehind()
		return fmt.Errorf("removing from the authorization model: %w", err)
	}
	return nil
}

// holdersToGrant returns the script tokens that may still be used and the
// view plugins among instances, as holders.
func (g *Grants) holdersToGrant(tokens []identity.ScriptToken, instances []string) []identity.GrantHolder {
	now := g.now()
	var out []identity.GrantHolder
	for i := range tokens {
		if tokens[i].Status(now) == "active" {
			out = append(out, identity.GrantHolder{Kind: identity.GrantHolderScriptToken, ID: string(tokens[i].ID)})
		}
	}
	for _, name := range instances {
		out = append(out, identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: name})
	}
	return out
}

// grantHousehold gives the household grant, with an audit entry, to each of
// holders that has no grant at all, in force or ended, inside the transaction
// ctx carries, and returns the grants it made. It passes over a view plugin that was
// uninstalled since it was listed.
func (g *Grants) grantHousehold(ctx context.Context, actor identity.Actor, holders []identity.GrantHolder) ([]identity.Grant, error) {
	have, err := g.store.Grants(ctx, identity.GrantMatch{}, false)
	if err != nil {
		return nil, fmt.Errorf("loading the grants: %w", err)
	}
	granted := make(map[identity.GrantHolder]bool, len(have))
	for i := range have {
		granted[have[i].Holder] = true
	}
	var made []identity.Grant
	for _, h := range holders {
		if granted[h] {
			continue
		}
		grant, err := identity.NewGrant(h, identity.Household(), g.now().UTC().Truncate(time.Microsecond))
		if err != nil {
			return nil, fmt.Errorf("building a grant: %w", err)
		}
		bindErr := g.bind(ctx, &grant)
		if errors.Is(bindErr, ErrNotFound) {
			continue
		}
		if bindErr != nil {
			return nil, bindErr
		}
		created, err := g.saveGrant(ctx, actor, &grant)
		if err != nil {
			return nil, err
		}
		if created {
			made = append(made, grant)
		}
		granted[h] = true
	}
	return made, nil
}

// missing reports whether the one holder or target m names is certainly gone.
func (g *Grants) missing(ctx context.Context, m identity.GrantMatch) (bool, error) {
	if m.Holder != (identity.GrantHolder{}) {
		return g.holderGone(ctx, m.Holder)
	}
	ok, err := g.dir.TargetExists(ctx, m.Target)
	if errors.Is(err, ErrDirectoryUnknown) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("looking for the %s: %w", m.Target.Kind, err)
	}
	return !ok, nil
}

// holderGone reports whether a holder is certainly gone: a script token
// unknown or revoked (an expired one is left, as it is no event), a viewer unknown or
// revoked. Of a view plugin endReplaced finds out, and a demo's visitors never go: without the
// demo marker InForce leaves their grants out.
func (g *Grants) holderGone(ctx context.Context, h identity.GrantHolder) (bool, error) {
	switch h.Kind {
	case identity.GrantHolderScriptToken:
		tok, err := g.tokens.Get(ctx, identity.ScriptTokenID(h.ID))
		if errors.Is(err, ErrUnknownToken) {
			return true, nil
		}
		if err != nil {
			return false, fmt.Errorf("looking for the script token: %w", err)
		}
		return tok.Status(g.now()) == "revoked", nil
	case identity.GrantHolderPerson:
		return g.viewerGone(ctx, h.ID)
	case identity.GrantHolderViewPlugin, identity.GrantHolderDemoSession:
	}
	return false, nil
}

// viewerGone reports whether the viewer id is certainly gone: unknown, or revoked.
func (g *Grants) viewerGone(ctx context.Context, id string) (bool, error) {
	if g.people == nil {
		return false, nil // nobody to ask
	}
	p, err := g.people.Person(ctx, id)
	if errors.Is(err, ErrUnknownPerson) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("looking for the person: %w", err)
	}
	return !p.Active(), nil
}

// saveGrant stores grant and, when it is new, the audit entry that actor made
// it, in one transaction, and reports whether it was new.
func (g *Grants) saveGrant(ctx context.Context, actor identity.Actor, grant *identity.Grant) (bool, error) {
	var created bool
	err := within(ctx, g.store, func(ctx context.Context) error {
		var saveErr error
		if created, saveErr = g.store.SaveGrant(ctx, grant); saveErr != nil {
			return fmt.Errorf("saving the grant: %w", saveErr)
		}
		if !created {
			return nil
		}
		return g.record(ctx, actor, identity.ActionGrantCreated, grant)
	})
	if err != nil {
		return false, fmt.Errorf("granting: %w", err)
	}
	return created, nil
}

// inForceOf returns the one grant of target to holder in force, or an error
// wrapping ErrNotFound when it ended meanwhile.
func (g *Grants) inForceOf(ctx context.Context, holder identity.GrantHolder, target identity.GrantTarget) (identity.Grant, error) {
	inForce, err := g.store.Grants(ctx, identity.GrantMatch{Holder: holder, Target: target}, true)
	if err != nil {
		return identity.Grant{}, fmt.Errorf("loading the grant in force: %w", err)
	}
	if len(inForce) != 1 {
		return identity.Grant{}, fmt.Errorf("%w: the grant ended meanwhile", ErrNotFound)
	}
	return inForce[0], nil
}

// checkTargets validates each of targets, drops a repeated one, and checks
// that it exists: an invalid one wraps ErrInvalidRequest, a missing one
// ErrNotFound.
func (g *Grants) checkTargets(ctx context.Context, targets []identity.GrantTarget) ([]identity.GrantTarget, error) {
	var out []identity.GrantTarget
	for _, t := range targets {
		if err := t.Validate(); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidRequest, err)
		}
		if slices.Contains(out, t) {
			continue
		}
		ok, err := g.dir.TargetExists(ctx, t)
		if err != nil {
			return nil, fmt.Errorf("looking for the %s: %w", t.Kind, err)
		}
		if !ok {
			return nil, fmt.Errorf("%w: no such %s", ErrNotFound, t.Kind)
		}
		out = append(out, t)
	}
	return out, nil
}

// checkUpdate checks what UpdateGrants is asked: the holder is valid, may hold
// grants and exists, every target to remove is valid and every target to add
// exists. It returns the targets to add without repeats.
func (g *Grants) checkUpdate(ctx context.Context, holder identity.GrantHolder, add, remove []identity.GrantTarget) ([]identity.GrantTarget, error) {
	if err := holder.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidRequest, err)
	}
	ok, err := g.holderExists(ctx, holder)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w: no such %s", ErrNotFound, holder.Kind)
	}
	for _, t := range remove {
		if validErr := t.Validate(); validErr != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidRequest, validErr)
		}
	}
	return g.checkTargets(ctx, add)
}

// storeToken stores the token spec describes, a grant of each of targets and
// the audit entry of each, in one transaction, and returns them with the
// token's secret.
func (g *Grants) storeToken(ctx context.Context, actor identity.Actor, spec *NewToken, targets []identity.GrantTarget) (identity.ScriptToken, string, []identity.Grant, error) {
	var (
		tok    identity.ScriptToken
		secret string
		grants []identity.Grant
	)
	err := within(ctx, g.store, func(ctx context.Context) error {
		var issueErr error
		if tok, secret, issueErr = IssueTokenWith(ctx, g.store, g.tokens, actor, spec.Name, spec.TTL, spec.MCPAllowed); issueErr != nil {
			return issueErr
		}
		holder := identity.GrantHolder{Kind: identity.GrantHolderScriptToken, ID: string(tok.ID)}
		for _, target := range targets {
			grant, grantErr := identity.NewGrant(holder, target, g.now().UTC().Truncate(time.Microsecond))
			if grantErr != nil {
				return fmt.Errorf("building a grant: %w", grantErr)
			}
			if _, saveErr := g.store.SaveGrant(ctx, &grant); saveErr != nil {
				return fmt.Errorf("saving the grant: %w", saveErr)
			}
			if recordErr := g.record(ctx, actor, identity.ActionGrantCreated, &grant); recordErr != nil {
				return recordErr
			}
			grants = append(grants, grant)
		}
		return nil
	})
	if err != nil {
		return identity.ScriptToken{}, "", nil, err
	}
	return tok, secret, grants, nil
}
