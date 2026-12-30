package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identityconnect "github.com/arkadiuss/openfief/internal/identity/connectapi"
	"github.com/arkadiuss/openfief/internal/kernel"
	portfoliopg "github.com/arkadiuss/openfief/internal/portfolio/postgres"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/killing"
	"github.com/arkadiuss/openfief/internal/views/connectapi"
)

// resumeEvery is how often a core whose trading is off goes on with the kills that aren't
// finished.
const resumeEvery = 5 * time.Second

// verifyWithin is how long verifying the owner's signature of a kill may take.
const verifyWithin = 10 * time.Second

// readWithin is how long reading may take for a page of the kills, or for the answer to one. Changes that
// wait may hold every connection of the core's pool, and the owner has to get to the kill, and to its
// answer, all the same.
const readWithin = 3 * time.Second

// killSwitch is what the owner kills through (D-245, D-275): identity verifies the signature,
// and the order gateway, or the ledger alone while trading is off, does the kill at once.
type killSwitch struct {
	signer interface {
		BeginKill(ctx context.Context, origin, token string, scope identity.KillScope) (identityapp.Started, error)
		FinishKill(ctx context.Context, origin, token, ceremonyID string, credential []byte) (identityapp.SignedKill, error)
	}
	killer interface {
		Kill(ctx context.Context, k *fiefsapp.SignedKill) (executionapp.Killed, error)
	}
	// off goes on with the kills while trading is off, nil while the gateway does.
	off    *executionapp.KillsOnly
	owners *ownerSessions
	// asking puts clearing a kill before the owner, nil while the core serves no approval of it.
	asking interface {
		AskKillClear(ctx context.Context, owner fiefsapp.OwnerSessionID, scope fiefsapp.Scope, seen fiefsapp.KillID) (fiefsapp.RequestID, error)
	}
	fiefs   *fiefspg.Store
	orders  *executionpg.Store
	sleeves *portfoliopg.Store
	// connections are the trading connections there are, none while trading is off.
	connections tradingConnections
	log         *slog.Logger
}

var _ killing.Core = (*killSwitch)(nil)

// newKillSwitch returns what the owner kills through, over t's gateway, or without one while trading is off
// and t is nil: that is what stops the fiefs then, and nothing is cancelled at a broker.
func newKillSwitch(pool *pgxpool.Pool, cfg *serveConfig, auth *identityapp.Auth, changes *outbox, acc *access, t *trading, now func() time.Time, log *slog.Logger) (*killSwitch, error) {
	db := joined(pool)
	out := &killSwitch{
		signer: auth, owners: &ownerSessions{auth: auth, origins: cfg.Auth.Origins, noSession: killing.ErrNoSession, notOwner: killing.ErrNotOwner},
		fiefs: fiefspg.New(db), orders: executionpg.New(db), sleeves: portfoliopg.New(db), log: log,
	}
	if t != nil {
		out.killer, out.connections = t.gateway, t.connections
		if t.asking != nil {
			out.asking = t.asking
		}
		return out, nil
	}
	asked, err := newApprovals(pool, nil, nil, now)
	if err != nil {
		return nil, fmt.Errorf("the owner's kills: %w", err)
	}
	store := out.fiefs
	if p := cfg.Trading.Pools; p != nil {
		store = fiefspg.New(db, fiefspg.WithKillPools(joined(p.kills.recording), joined(p.kills.stopping)))
	}
	told := acc.telling(&tradingAudit{queue: changes, fiefs: store, theses: thesispg.New(db)}, changes.insert)
	out.off = executionapp.NewKillsOnly(store, out.orders, &fiefApprovals{approvals: asked}, told)
	out.killer = out.off
	return out, nil
}

// withKills gives c the owner's kills, and mounts the KillService on its plugin port next to the
// others, as withFiefService does the FiefService: for the owner's session alone, and nothing stores
// its responses.
func withKills(c *core, pool *pgxpool.Pool, cfg *serveConfig, auth *identityapp.Auth, browser identityconnect.Callers, now func() time.Time, log *slog.Logger) (*core, error) {
	kills, err := newKillSwitch(pool, cfg, auth, c.deps.outbox, &c.access, c.trading, now, log)
	if err != nil {
		return nil, err
	}
	c.kills = kills
	path, handler := connectapi.NewKills(killing.New(kills.owners, kills), identityconnect.NewCallerInterceptor(browser, log), log)
	mux := http.NewServeMux()
	mux.Handle(path, noStore(handler))
	mux.Handle("/", c.pluginPort)
	c.pluginPort = mux
	return c, nil
}

// Standing returns the kills the owner hasn't cleared.
func (k *killSwitch) Standing(ctx context.Context) ([]views.StandingKill, error) {
	ctx, cancel := context.WithTimeout(ctx, readWithin)
	defer cancel()
	kills, err := k.fiefs.StandingKills(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the store says what it did
	}
	names, err := k.sleeveNames(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]views.StandingKill, 0, len(kills))
	for i := range kills {
		s := kills[i].Scope
		out = append(out, views.StandingKill{
			ID: int64(kills[i].ID), Scope: viewsScope(s), SleeveName: names[string(s.Sleeve)], At: kills[i].At, Finished: kills[i].Finished,
		})
	}
	return out, nil
}

// ClearingServed says whether the owner can ask to clear a kill.
func (k *killSwitch) ClearingServed() bool { return k.asking != nil }

// Preview reads what a kill of the scope would find.
func (k *killSwitch) Preview(ctx context.Context, scope views.KillScope) (views.KillPreview, error) {
	ctx, cancel := context.WithTimeout(ctx, readWithin)
	defer cancel()
	of, err := fiefsScope(scope)
	if err != nil {
		return views.KillPreview{}, err
	}
	names, err := k.sleeveNames(ctx)
	if err != nil {
		return views.KillPreview{}, err
	}
	out := views.KillPreview{SleeveName: names[string(of.Sleeve)], Trading: k.off == nil}
	proposed, err := k.fiefs.Proposed(ctx, of)
	if err != nil {
		return views.KillPreview{}, err //nolint:wrapcheck // the store says what it did
	}
	stops, err := k.fiefs.InScope(ctx, of)
	if err != nil {
		return views.KillPreview{}, err //nolint:wrapcheck // the store says what it did
	}
	for _, id := range slices.Sorted(slices.Values(slices.Concat(stops, proposed))) {
		f, reached, err := k.reached(ctx, id)
		if err != nil {
			return views.KillPreview{}, err
		}
		if reached {
			f.SleeveName = names[f.Sleeve]
			out.Fiefs = append(out.Fiefs, f)
		}
	}
	return out, nil
}

// Begin asks for the owner's signature.
func (k *killSwitch) Begin(ctx context.Context, by killing.Caller, scope views.KillScope) (killing.Ceremony, error) {
	got, err := k.signer.BeginKill(ctx, by.Origin, by.SessionToken, identity.KillScope{Kind: identity.KillScopeKind(scope.Kind), ID: scope.ID})
	if err != nil {
		return killing.Ceremony{}, killRefused(err)
	}
	return killing.Ceremony{ID: got.CeremonyID, Options: got.Options, ExpiresAt: got.ExpiresAt}, nil
}

// Kill verifies the owner's signature and kills what it is of, all in one call. Once it is
// verified, nothing but the kill itself decides what comes of it.
func (k *killSwitch) Kill(ctx context.Context, by killing.Caller, ceremony string, credential []byte) (views.KillResult, error) {
	vctx, cancel := context.WithTimeout(ctx, verifyWithin)
	signed, err := k.signer.FinishKill(vctx, by.Origin, by.SessionToken, ceremony, credential)
	cancel()
	if err != nil {
		return views.KillResult{}, killRefused(err)
	}
	if signed.Unstored != nil {
		k.failed(ctx, "the use of the passkey that signed a kill couldn't be stored; the kill goes on", signed.Unstored)
	}
	order, err := signedKillOf(&signed)
	if err != nil {
		return views.KillResult{}, err
	}
	killed, err := k.killer.Kill(ctx, order)
	if errors.Is(err, fiefsapp.ErrKillUnsigned) || errors.Is(err, fiefsapp.ErrInvalidScope) {
		return views.KillResult{}, fmt.Errorf("%w: %w", killing.ErrNotSigned, err)
	}
	if err != nil {
		k.failed(ctx, "a kill isn't done", err)
	}
	if killed.Unbooked != nil {
		k.failed(ctx, "what the broker reported during a kill isn't booked yet; the gateway goes on with it", killed.Unbooked)
	}
	return k.result(ctx, order.Scope, &killed, err), nil
}

// AskClear puts clearing the kill seen before the owner.
func (k *killSwitch) AskClear(ctx context.Context, by killing.Caller, scope views.KillScope, seen int64) (string, error) {
	session, err := k.owners.OwnerSession(ctx, by.Origin, by.SessionToken)
	if err != nil {
		return "", err
	}
	of, err := fiefsScope(scope)
	if err != nil {
		return "", err
	}
	id, err := k.asking.AskKillClear(ctx, fiefsapp.OwnerSessionID(session), of, fiefsapp.KillID(seen))
	switch {
	case errors.Is(err, fiefsapp.ErrKillChanged):
		return "", fmt.Errorf("%w: %w", killing.ErrChanged, err)
	case errors.Is(err, fiefsapp.ErrKillUnfinished):
		return "", fmt.Errorf("%w: %w", killing.ErrUnfinished, err)
	case err != nil:
		return "", err //nolint:wrapcheck // the use case says what failed
	}
	return string(id), nil
}

// resume goes on with the kills that aren't finished until ctx ends, while trading is off.
func (k *killSwitch) resume(ctx context.Context) {
	quiet := newQuietFailures(k.log, time.Now)
	for {
		if err := k.off.ResumeKills(ctx); err != nil && ctx.Err() == nil {
			quiet.failed(ctx, "going on with a kill failed and is tried again", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(resumeEvery):
		}
	}
}

// sleeveNames returns the name of each sleeve by its ID.
func (k *killSwitch) sleeveNames(ctx context.Context) (map[string]string, error) {
	sleeves, err := k.sleeves.Sleeves(ctx)
	if err != nil {
		return nil, fmt.Errorf("naming the sleeves: %w", err)
	}
	out := make(map[string]string, len(sleeves))
	for i := range sleeves {
		out[string(sleeves[i].ID)] = sleeves[i].Name
	}
	return out, nil
}

// reached returns the fief id as a kill would find it, and whether there is anything to stop: a
// fief suspended or revoked has only its orders.
func (k *killSwitch) reached(ctx context.Context, id fiefs.ID) (views.KillFief, bool, error) {
	l, err := k.fiefs.Listed(ctx, id)
	if err != nil {
		return views.KillFief{}, false, err //nolint:wrapcheck // the store says what it did
	}
	names, err := k.fiefs.Names(ctx, id)
	if err != nil {
		return views.KillFief{}, false, err //nolint:wrapcheck // the store says what it did
	}
	out := views.KillFief{ID: string(id), Agent: string(names.Agent), State: string(l.State)}
	r, err := k.fiefs.Read(ctx, id)
	switch {
	case err == nil:
		out.Sleeve, out.Connected = string(r.Sleeve), k.connections.has(r.Fief.Account)
	case errors.Is(err, fiefsapp.ErrCorrupt):
		// Its account can't be told, and the kill asks every broker there is.
		out.Connected = len(k.connections) > 0
	default:
		return views.KillFief{}, false, err //nolint:wrapcheck // the store says what it did
	}
	open, err := k.orders.OpenOrders(ctx, id)
	if err != nil {
		return views.KillFief{}, false, err //nolint:wrapcheck // the store says what it did
	}
	out.Orders = killOrders(&open)
	idle := l.State == fiefs.StateSuspended || l.State == fiefs.StateRevoked
	return out, !idle || out.Orders != (views.KillOrders{}), nil
}

// result returns what came of the kill of the scope, which failed with err, if at all. Its number is 0
// when the kills can't be read soon: it stands all the same.
func (k *killSwitch) result(ctx context.Context, scope fiefsapp.Scope, killed *executionapp.Killed, err error) views.KillResult {
	out := views.KillResult{Outcome: views.KillDone, Scope: viewsScope(scope), Trading: k.off == nil}
	switch {
	case errors.Is(err, fiefsapp.ErrKillUnrecorded):
		out.Outcome = views.KillNotRecorded
	case err != nil:
		out.Outcome = views.KillUnfinished
	}
	for _, id := range slices.Sorted(maps.Keys(killed.Fiefs)) {
		o := killed.Fiefs[id]
		out.Fiefs = append(out.Fiefs, views.KilledFief{ID: string(id), State: string(o.Fief), Orders: killOrders(&o.OpenOrders)})
	}
	for i := range killed.Sales {
		if killed.Sales[i].Fief == "" {
			out.OtherOwnSales++
		}
	}
	if out.Outcome == views.KillNotRecorded {
		return out
	}
	rctx, cancel := context.WithTimeout(ctx, readWithin)
	defer cancel()
	kills, err := k.fiefs.StandingKills(rctx)
	if err != nil {
		k.failed(ctx, "the kill that was just recorded couldn't be read", err)
	}
	for i := range kills {
		if kills[i].Scope == scope {
			out.ID = int64(kills[i].ID)
		}
	}
	return out
}

// failed logs err by its class alone: its text may name an agent, and no part of a signature is in
// it (fiefsapp.Unlogged).
func (k *killSwitch) failed(ctx context.Context, what string, err error) {
	k.log.LogAttrs(ctx, slog.LevelError, what, slog.String("error",
		kernel.LogSafe(err, fiefsapp.ErrKillUnrecorded, executionapp.ErrUnavailable, context.Canceled, context.DeadlineExceeded)))
}

// killRefused maps an error of identity's to one of the kills'.
func killRefused(err error) error {
	for _, r := range []struct{ of, is error }{
		{identityapp.ErrInvalidSession, killing.ErrNoSession},
		{identityapp.ErrForbidden, killing.ErrNotOwner},
		{identityapp.ErrNoPasskeyHere, killing.ErrNoPasskey},
		{identityapp.ErrKillNotSigned, killing.ErrNotSigned},
		{identityapp.ErrCeremony, killing.ErrCeremonyOver},
		{identityapp.ErrInvalidRequest, views.ErrInvalidKillScope},
	} {
		if errors.Is(err, r.of) {
			return fmt.Errorf("%w: %w", r.is, err)
		}
	}
	return err
}

// signedKillOf returns the kill identity verified, for the contexts that carry it out.
func signedKillOf(s *identityapp.SignedKill) (*fiefsapp.SignedKill, error) {
	scope, err := fiefsScope(views.KillScope{Kind: views.KillScopeKind(s.Order.Scope.Kind), ID: s.Order.Scope.ID})
	if err != nil {
		return nil, err
	}
	return &fiefsapp.SignedKill{Scope: scope, Signature: ownerSignature(s.Order.Session, s.Order.ExpiresAt, &s.Signature)}, nil
}

// ownerSignature returns the evidence s of what the owner signed in the session until expires, for
// the contexts that keep it with what it did.
func ownerSignature(session identity.SessionID, expires time.Time, s *identity.ApprovalSignature) fiefsapp.OwnerSignature {
	return fiefsapp.OwnerSignature{
		Session: fiefsapp.OwnerSessionID(session), Origin: s.Origin.String(), ExpiresAt: expires,
		Nonce: s.Nonce, CredentialID: s.CredentialID, PublicKey: s.PublicKey,
		AuthenticatorData: s.AuthenticatorData, ClientDataJSON: s.ClientDataJSON, Assertion: s.Signature,
	}
}

// fiefsScope returns s as the fiefs context has it, whose empty scope is every agent. So a kind it
// doesn't know, or an agent or a sleeve without its ID, fails here, however many checks came
// before, and never becomes that one.
func fiefsScope(s views.KillScope) (fiefsapp.Scope, error) {
	if err := s.Validate(); err != nil {
		return fiefsapp.Scope{}, err //nolint:wrapcheck // it says what a scope has to be
	}
	switch s.Kind {
	case views.KillAgent:
		return fiefsapp.Scope{Agent: fiefsapp.AgentID(s.ID)}, nil
	case views.KillSleeve:
		return fiefsapp.Scope{Sleeve: fiefsapp.SleeveID(s.ID)}, nil
	case views.KillGlobal:
		return fiefsapp.Scope{}, nil
	}
	return fiefsapp.Scope{}, views.ErrInvalidKillScope
}

// viewsScope returns s as the views have it.
func viewsScope(s fiefsapp.Scope) views.KillScope {
	return views.KillScope{Kind: views.KillScopeKind(s.Kind()), ID: s.ID()}
}

// killOrders counts a fief's open orders.
func killOrders(o *executionapp.OpenOrders) views.KillOrders {
	out := views.KillOrders{Open: len(o.Cancel), OwnSales: len(o.Sales), Unknown: len(o.NotListed) > 0}
	for i := range o.NotListed {
		if o.NotListed[i].Intent != "" {
			out.Open++
		}
	}
	return out
}
