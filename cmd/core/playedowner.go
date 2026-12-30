//go:build demohistory

package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
	"github.com/arkadiuss/openfief/internal/modelrouter"
	modelsapp "github.com/arkadiuss/openfief/internal/modelrouter/app"
	modelspg "github.com/arkadiuss/openfief/internal/modelrouter/postgres"
	"github.com/arkadiuss/openfief/internal/views"
)

// playedOrigin is where the history's owner acts: nobody else ever signs in there.
const playedOrigin = "http://localhost:8080"

// playedClock is the time of the past that is played. Each look at it is a millisecond later than
// the one before, so that what follows is later than what it follows.
type playedClock struct {
	mu sync.Mutex
	at time.Time
}

func (c *playedClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = c.at.Add(time.Millisecond)
	return c.at
}

// goOn moves the clock on to at, never back.
func (c *playedClock) goOn(at time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if at.After(c.at) {
		c.at = at
	}
}

// playedAgents answers for SpiceDB while the history is played: the one agent there is has the
// rights that the core gives it from the fiefs' own records once it serves.
type playedAgents struct{ identityapp.Policy }

func (playedAgents) AgentsEnforced(context.Context) error { return nil }

func (playedAgents) AgentMayAct(context.Context, identity.AgentID, identity.FiefRecord) (bool, error) {
	return true, nil
}

func (playedAgents) MayOnFief(ctx context.Context, c identity.Caller, _ identity.FiefAction, _ identity.FiefRecord) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, fmt.Errorf("asking for the owner's rights: %w", err)
	}
	return c.Holder == identity.HolderOwner, nil
}

// playedPlugins are the installed plugins as the history has them: the agent's alone.
type playedPlugins []views.PluginRecord

func (p playedPlugins) InstalledPlugins(context.Context) ([]views.PluginRecord, error) { return p, nil }

// playedOwner is the owner of the history, with a passkey of the run.
type playedOwner struct {
	auth *identityapp.Auth
	dev  *virtual.Authenticator
	// session is the token of the session they are in, and id its ID.
	session string
	id      identity.SessionID
	origins identity.Origins
	passkey identity.Passkey
}

// enrolls creates the owner's passkey through a link, as the owner of an install does.
func enrolls(ctx context.Context, pool *pgxpool.Pool, auth *identityapp.Auth, origins identity.Origins, now time.Time) (*playedOwner, error) {
	at, err := identity.ParseOrigin(playedOrigin)
	if err != nil {
		return nil, fmt.Errorf("the owner's origin: %w", err)
	}
	link, err := identityapp.IssueEnrollmentLink(ctx, identitypg.New(pool), nil, now, origins, at, 0, identity.Actor{Kind: identity.ActorSystem, ID: identity.SystemActorID})
	if err != nil {
		return nil, fmt.Errorf("the link for the owner's passkey: %w", err)
	}
	dev, err := virtual.New(nil)
	if err != nil {
		return nil, fmt.Errorf("the owner's passkey: %w", err)
	}
	code := strings.TrimPrefix(link.URL, playedOrigin+identity.EnrollPath+"#code=")
	st, err := auth.BeginRegistration(ctx, playedOrigin, identityapp.RegistrationGrant{EnrollmentCode: code})
	if err != nil {
		return nil, fmt.Errorf("beginning to enroll: %w", err)
	}
	cred, err := dev.Create(st.Options, playedOrigin)
	if err != nil {
		return nil, fmt.Errorf("the owner's passkey: %w", err)
	}
	r, err := auth.FinishRegistration(ctx, playedOrigin, st.CeremonyID, cred, "demo history")
	if err != nil {
		return nil, fmt.Errorf("enrolling: %w", err)
	}
	return &playedOwner{auth: auth, dev: dev, session: r.Session.Token, id: r.Session.Session.ID, origins: origins, passkey: r.Passkey}, nil
}

// signsIn opens a session, as each day the owner acts on.
func (o *playedOwner) signsIn(ctx context.Context) error {
	st, err := o.auth.BeginLogin(ctx, playedOrigin)
	if err != nil {
		return fmt.Errorf("beginning to sign in: %w", err)
	}
	cred, err := o.dev.Get(st.Options, playedOrigin)
	if err != nil {
		return fmt.Errorf("signing in: %w", err)
	}
	s, err := o.auth.Login(ctx, o.auth.Passkey(), playedOrigin, identityapp.Proof{CeremonyID: st.CeremonyID, Credential: cred})
	if err != nil {
		return fmt.Errorf("signing in: %w", err)
	}
	o.session, o.id = s.Token, s.Session.ID
	return nil
}

// errNotApproved reports an approval the core didn't take, though the owner signed it.
var errNotApproved = errors.New("the core didn't take what the owner signed")

// approves signs the request.
func (o *playedOwner) approves(ctx context.Context, id identity.ApprovalID) error {
	a, err := o.auth.Approval(ctx, playedOrigin, o.session, id)
	if err != nil {
		return fmt.Errorf("reading what to approve: %w", err)
	}
	shown := a.Request.ShownDigest()
	st, err := o.auth.BeginApproval(ctx, playedOrigin, o.session, id, shown[:])
	if err != nil {
		return fmt.Errorf("beginning to approve: %w", err)
	}
	cred, err := o.dev.Get(st.Options, playedOrigin)
	if err != nil {
		return fmt.Errorf("signing: %w", err)
	}
	done, err := o.auth.FinishApproval(ctx, playedOrigin, o.session, st.CeremonyID, cred)
	if err != nil {
		return fmt.Errorf("approving: %w", err)
	}
	if done.NotTaken != nil {
		return fmt.Errorf("%w: %+v", errNotApproved, *done.NotTaken)
	}
	return nil
}

// kills signs the kill of the scope.
func (o *playedOwner) kills(ctx context.Context, scope identity.KillScope) (*fiefsapp.SignedKill, error) {
	st, err := o.auth.BeginKill(ctx, playedOrigin, o.session, scope)
	if err != nil {
		return nil, fmt.Errorf("beginning to kill: %w", err)
	}
	cred, err := o.dev.Get(st.Options, playedOrigin)
	if err != nil {
		return nil, fmt.Errorf("signing: %w", err)
	}
	signed, err := o.auth.FinishKill(ctx, playedOrigin, o.session, st.CeremonyID, cred)
	if err != nil {
		return nil, fmt.Errorf("killing: %w", err)
	}
	return signedKillOf(&signed)
}

// switchesAgentsOn turns models and the agents on in Settings, each with its audit entry, as the
// fief goes on in the demo.
//
// The agents' toggle is stored without the settings' use case only while Feature.Built is false for
// agents, since that case refuses it until they are released. The change that releases them, which
// also deletes the stored toggle in a migration, has this call SetFeature instead, so that nothing
// goes past Settings.
func (o *playedOwner) switchesAgentsOn(ctx context.Context, pool *pgxpool.Pool, changes *outbox, now func() time.Time) error {
	audit := settingsAudit{out: changes}
	owners := &ownerSessions{auth: o.auth, origins: o.origins, noSession: modelsapp.ErrNoSession, notOwner: modelsapp.ErrNotOwner}
	store := modelspg.New(joined(pool))
	if err := modelsapp.NewSettings(store, owners).WithAudit(audit, now).SetEnabled(ctx, playedOrigin, o.session, true); err != nil {
		return fmt.Errorf("turning models on: %w", err)
	}
	if err := store.SaveToggle(ctx, modelrouter.FeatureAgents, true, func(ctx context.Context) error {
		return audit.RecordChange(ctx, &modelsapp.SettingChange{At: now().UTC(), Session: string(o.id), Setting: "feature:" + string(modelrouter.FeatureAgents) + ":on"})
	}); err != nil {
		return fmt.Errorf("turning agents on: %w", err)
	}
	return nil
}

// leaves removes the owner's passkey, ends every session of theirs and notes that the demo's past is
// complete, all at once: no core trades on, or shows, a demo that has a passkey of this run. The
// core never removes the last passkey of an owner; here it is one that nobody holds once the run
// ends. What it signed stays valid, as all of it was acted on.
func (o *playedOwner) leaves(ctx context.Context, pool *pgxpool.Pool, changes *outbox, at time.Time) error {
	e, err := identity.NewAuditEntry(at, identity.Actor{Kind: identity.ActorOwner, ID: string(o.id)}, identity.ActionPasskeyRemoved, identity.OutcomeOK,
		identity.Ref{Kind: identity.RefPasskey, ID: o.passkey.ID()})
	if err != nil {
		return fmt.Errorf("the audit entry: %w", err)
	}
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, sqlErr := tx.Exec(ctx, `UPDATE identity.sessions SET revoked_at = GREATEST($2, created_at) WHERE passkey_id = $1 AND revoked_at IS NULL`,
			o.passkey.CredentialID, at); sqlErr != nil {
			return fmt.Errorf("ending its sessions: %w", sqlErr)
		}
		if _, sqlErr := tx.Exec(ctx, `DELETE FROM identity.passkeys WHERE credential_id = $1`, o.passkey.CredentialID); sqlErr != nil {
			return fmt.Errorf("deleting it: %w", sqlErr)
		}
		if _, sqlErr := tx.Exec(ctx, `UPDATE demo.marker SET history_complete = true WHERE demo`); sqlErr != nil {
			return fmt.Errorf("the demo marker: %w", sqlErr)
		}
		return changes.Enqueue(joined(pool).Join(ctx, tx), &e)
	})
	if err != nil {
		return fmt.Errorf("removing the passkey of the demo's history: %w", err)
	}
	return nil
}
