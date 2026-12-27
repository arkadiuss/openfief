package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
	portfoliopg "github.com/arkadiuss/openfief/internal/portfolio/postgres"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/killing"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// agentOne is the scope of the tests' kills.
func agentOne() views.KillScope { return views.KillScope{Kind: views.KillAgent, ID: "agent-1"} }

// switchOver returns the owner's kills over t, or as they are while trading is off for nil.
func (b *builtTrading) switchOver(t *testing.T, on *trading, log *slog.Logger) *killSwitch {
	t.Helper()
	k, err := newKillSwitch(b.pool, b.cfg, b.owner.auth, b.changes, b.access, on, time.Now, log)
	noErr(t, "the owner's kills", err)
	return k
}

// owns is the tests' owner as the callers of a kill.
func (o *signingOwner) owns() killing.Caller {
	return killing.Caller{Origin: localUI, SessionToken: o.session}
}

// signsKill has the owner sign a kill of the scope with their passkey, and returns the ceremony's ID
// and the signature.
func (o *signingOwner) signsKill(t *testing.T, k *killSwitch, scope views.KillScope) (ceremony string, credential []byte) { //nolint:nonamedreturns // they say which is which
	t.Helper()
	c, err := k.Begin(t.Context(), o.owns(), scope)
	noErr(t, "beginning a kill", err)
	credential, err = o.dev.Get(c.Options, localUI)
	noErr(t, "signing", err)
	return c.ID, credential
}

// ordered loads the demo, activates fief-1 and has its agent's order open at the broker.
func (b *builtTrading) ordered(t *testing.T) {
	t.Helper()
	ctx, in := t.Context(), demoBank(t)
	b.loads(t)
	b.opens(t, in)
	noErr(t, "comparing the account", b.gateway.Run(ctx))
	taken, err := b.intents.Submit(ctx, b.asks(t, "fief-1", "buy", in))
	noErr(t, "an intent", err)
	if taken.State != execution.StateRouted {
		t.Fatalf("the intent is %s by %v, want routed", taken.State, taken.Decision.Rules)
	}
	noErr(t, "placing the order", b.gateway.Run(ctx))
	b.wantOpenOrders(t, 1)
}

// wantState checks the state of fief-1.
func (b *builtTrading) wantState(t *testing.T, want fiefs.State) {
	t.Helper()
	l, err := fiefspg.New(joined(b.pool)).Listed(t.Context(), "fief-1")
	noErr(t, "reading the fief", err)
	if l.State != want {
		t.Errorf("the fief is %s, want %s", l.State, want)
	}
}

// wantKills checks the kills that stand, as the scope and whether each is finished.
func wantKills(t *testing.T, k *killSwitch, want ...string) []views.StandingKill {
	t.Helper()
	kills, err := k.Standing(t.Context())
	noErr(t, "listing the kills", err)
	got := make([]string, 0, len(kills))
	for i := range kills {
		got = append(got, fmt.Sprintf("%s %s %t", kills[i].Scope.Kind, kills[i].Scope.ID, kills[i].Finished))
	}
	if strings.Join(got, "; ") != strings.Join(want, "; ") {
		t.Fatalf("the kills are %q, want %q", got, want)
	}
	return kills
}

// TestTheOwnersSignatureKills has the owner sign a kill of an agent whose order is open: nothing is
// stopped before, all of it after, the evidence kept with the kill verifies again, and it kills once
// (D-275). No line logged has any part of it.
func TestTheOwnersSignatureKills(t *testing.T) {
	t.Parallel()
	var log bytes.Buffer
	b, ctx := buildTradingOn(t), t.Context()
	k := b.switchOver(t, b.trading, slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug})))
	b.ordered(t)
	b.proposes(t, "fief-2")
	wantPreview(t, k)
	id, cred := b.owner.signsKill(t, k, agentOne())
	b.wantOpenOrders(t, 1)
	b.wantState(t, fiefs.StateActive)
	wantKills(t, k)

	got, err := k.Kill(ctx, b.owner.owns(), id, cred)
	noErr(t, "the kill", err)
	want := views.KillResult{
		Outcome: views.KillDone, Scope: agentOne(), ID: got.ID, Trading: true,
		Fiefs: []views.KilledFief{{ID: "fief-1", State: "suspended", Orders: views.KillOrders{Open: 1}}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("the kill did (-want +got):\n%s", diff)
	}
	b.wantOpenOrders(t, 0)
	b.wantState(t, fiefs.StateSuspended)
	if kills := wantKills(t, k, "agent agent-1 true"); kills[0].ID != got.ID {
		t.Errorf("the kill that stands is %d, the answer named %d", kills[0].ID, got.ID)
	}
	kept := wantEvidence(t, k.fiefs, fiefsapp.KillID(got.ID))
	if _, err := k.Kill(ctx, b.owner.owns(), id, cred); !errors.Is(err, killing.ErrCeremonyOver) {
		t.Errorf("the same signature again: %v, want %v", err, killing.ErrCeremonyOver)
	}
	wantKills(t, k, "agent agent-1 true")
	wantNoneOf(t, log.String(), &kept.Signature)
}

// wantPreview checks what a kill of the agent would find: its active fief with an order open, and one
// that is only proposed.
func wantPreview(t *testing.T, k *killSwitch) {
	t.Helper()
	seen, err := k.Preview(t.Context(), agentOne())
	noErr(t, "the preview", err)
	fief := views.KillFief{ID: "fief-1", Agent: "agent-1", Sleeve: agentSleeve, SleeveName: "Agents", State: "active", Orders: views.KillOrders{Open: 1}, Connected: true}
	proposed := fief
	proposed.ID, proposed.State, proposed.Orders = "fief-2", "proposed", views.KillOrders{}
	if diff := cmp.Diff(views.KillPreview{Fiefs: []views.KillFief{fief, proposed}, Trading: true}, seen); diff != "" {
		t.Errorf("the preview (-want +got):\n%s", diff)
	}
}

// wantEvidence verifies the signature kept with the kill, and returns it.
func wantEvidence(t *testing.T, store *fiefspg.Store, id fiefsapp.KillID) fiefsapp.SignedKill {
	t.Helper()
	kept, err := store.SignedKill(t.Context(), id)
	noErr(t, "reading the signature", err)
	origin, err := identity.ParseOrigin(kept.Signature.Origin)
	noErr(t, "its origin", err)
	s, scope := &kept.Signature, viewsScope(kept.Scope)
	order := identity.KillOrder{
		Session: identity.SessionID(s.Session), Origin: origin, ExpiresAt: s.ExpiresAt,
		Scope: identity.KillScope{Kind: identity.KillScopeKind(scope.Kind), ID: scope.ID},
	}
	evidence := identity.ApprovalSignature{
		Origin: origin, Nonce: s.Nonce, CredentialID: s.CredentialID, PublicKey: s.PublicKey,
		AuthenticatorData: s.AuthenticatorData, ClientDataJSON: s.ClientDataJSON, Signature: s.Assertion,
	}
	noErr(t, "verifying the kept signature", webauthn.VerifyKill(&order, &evidence))
	return kept
}

// wantNoneOf fails if the log has a part of the signature, however it is written.
func wantNoneOf(t *testing.T, log string, s *fiefsapp.OwnerSignature) {
	t.Helper()
	for name, part := range map[string]fiefsapp.Unlogged{
		"nonce": s.Nonce, "credential ID": s.CredentialID, "public key": s.PublicKey, "authenticator data": s.AuthenticatorData,
		"client data": s.ClientDataJSON, "signature": s.Assertion,
	} {
		for _, text := range []string{
			string(part), hex.EncodeToString(part), base64.StdEncoding.EncodeToString(part), base64.RawURLEncoding.EncodeToString(part),
			strings.Trim(fmt.Sprintf("%d", part), "[]"),
		} {
			if strings.Contains(log, text) {
				t.Errorf("the log has the %s", name)
			}
		}
	}
}

// TestASignatureOfAnotherKillStopsNothing hands in one of another scope, and one from another
// session of the owner's.
func TestASignatureOfAnotherKillStopsNothing(t *testing.T) {
	t.Parallel()
	b, ctx := buildTradingOn(t), t.Context()
	k := b.switchOver(t, b.trading, quiet())
	b.ordered(t)
	everything, _ := b.owner.signsKill(t, k, views.KillScope{Kind: views.KillGlobal})
	id, cred := b.owner.signsKill(t, k, views.KillScope{Kind: views.KillAgent, ID: "agent-2"})
	if _, err := k.Kill(ctx, b.owner.owns(), everything, cred); !errors.Is(err, killing.ErrNotSigned) {
		t.Errorf("another scope's signature: %v, want %v", err, killing.ErrNotSigned)
	}
	other := b.owner.owns()
	other.SessionToken = "ofsess_" + strings.Repeat("0", 60)
	if _, err := k.Kill(ctx, other, id, cred); !errors.Is(err, killing.ErrNoSession) {
		t.Errorf("no session of the owner's: %v, want %v", err, killing.ErrNoSession)
	}
	if _, err := k.Begin(ctx, killing.Caller{Origin: "https://evil.example.org", SessionToken: b.owner.session}, agentOne()); !errors.Is(err, killing.ErrNotOwner) {
		t.Errorf("another origin: %v, want %v", err, killing.ErrNotOwner)
	}
	b.wantOpenOrders(t, 1)
	b.wantState(t, fiefs.StateActive)
	wantKills(t, k)
}

// TestAKillThatCantBeRecordedStillCancels signs a kill whose row the database refuses: the orders are
// cancelled at the broker, the answer says that it doesn't stand, and the next one needs a signature
// of its own (D-275).
func TestAKillThatCantBeRecordedStillCancels(t *testing.T) {
	t.Parallel()
	b, ctx := buildTradingOn(t), t.Context()
	k := b.switchOver(t, b.trading, quiet())
	b.ordered(t)
	_, err := b.pool.Exec(ctx, "ALTER TABLE fiefs.kill_signature ADD CONSTRAINT refused CHECK (false) NOT VALID")
	noErr(t, "refusing the rows", err)
	id, cred := b.owner.signsKill(t, k, agentOne())
	got, err := k.Kill(ctx, b.owner.owns(), id, cred)
	noErr(t, "the kill", err)
	if got.Outcome != views.KillNotRecorded || got.ID != 0 {
		t.Errorf("the kill did %+v, want not recorded", got)
	}
	b.wantOpenOrders(t, 0)
	wantKills(t, k)
	_, err = b.pool.Exec(ctx, "ALTER TABLE fiefs.kill_signature DROP CONSTRAINT refused")
	noErr(t, "taking the rows again", err)
	if _, err = k.Kill(ctx, b.owner.owns(), id, cred); !errors.Is(err, killing.ErrCeremonyOver) {
		t.Errorf("the same signature again: %v, want %v", err, killing.ErrCeremonyOver)
	}
	id, cred = b.owner.signsKill(t, k, agentOne())
	got, err = k.Kill(ctx, b.owner.owns(), id, cred)
	noErr(t, "the kill again", err)
	if got.Outcome != views.KillDone {
		t.Errorf("the kill again did %+v, want done", got)
	}
	wantKills(t, k, "agent agent-1 true")
}

// verified signs what it was given, as identity does once it has verified a signature.
type verified struct {
	*identityapp.Auth

	kill identityapp.SignedKill
}

func (v *verified) FinishKill(context.Context, string, string, string, []byte) (identityapp.SignedKill, error) {
	return v.kill, nil
}

// errNotStored is why the use of a passkey isn't stored.
var errNotStored = errors.New("the database is gone")

// verifiedKill returns a kill of everything as identity verified it, each part of its signature being part.
func (f *gatewayFixture) verifiedKill(t *testing.T, part []byte) *verified {
	t.Helper()
	origin, err := identity.ParseOrigin(localUI)
	noErr(t, "the origin", err)
	return &verified{kill: identityapp.SignedKill{
		Order: identity.KillOrder{Session: identity.SessionID(ownerSessionID), Origin: origin, ExpiresAt: f.at.Add(time.Minute), Scope: identity.KillScope{Kind: identity.KillGlobal}},
		Signature: identity.ApprovalSignature{
			Origin: origin, Nonce: part, CredentialID: part, PublicKey: part, AuthenticatorData: part, ClientDataJSON: part, Signature: part,
		},
	}}
}

// switchOver returns the owner's kills over killer, whose signature was verified as signed.
func (f *gatewayFixture) switchOver(signed *verified, killer ownersKiller, log *slog.Logger) *killSwitch {
	db := joined(f.pool)
	return &killSwitch{signer: signed, killer: killer, fiefs: fiefspg.New(db), orders: executionpg.New(db), sleeves: portfoliopg.New(db), log: log}
}

// ownersKiller is what a killSwitch kills through.
type ownersKiller = killer[executionapp.Killed]

// TestAKillIsAnsweredWithThePoolFull signs a kill and then has something hold every connection of the
// core's pool: with trading on and off the kill is recorded, stops the fiefs, cancels what is open at the
// broker, and is answered soon, as one that stands under a number nobody could read. The page before it
// is told soon too that it can't be read.
func TestAKillIsAnsweredWithThePoolFull(t *testing.T) {
	t.Parallel()
	for _, trading := range []bool{true, false} {
		t.Run(fmt.Sprintf("trading %t", trading), func(t *testing.T) {
			t.Parallel()
			killWithEveryConnectionHeld(t, trading)
		})
	}
}

// killWithEveryConnectionHeld does so with trading on or off.
func killWithEveryConnectionHeld(t *testing.T, trading bool) {
	t.Helper()
	f := newGatewayFixtureOn(t, newLedgerFixtureOf(t, func(cfg *pgxpool.Config) { cfg.MaxConns = fewConns }))
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 10)
	f.routed(t, "fief-1", "buy-2", execution.SideBuy, 5)
	var kills ownersKiller = f.gateway
	if !trading {
		kills = executionapp.NewKillsOnly(f.fiefStore, f.gatewayStore, f.sources, f.outbox)
	}
	k := f.switchOver(f.verifiedKill(t, bytes.Repeat([]byte("n"), 32)), kills, quiet())
	free := f.holdEveryConnection(t)
	defer free()
	k.wantAnswersInTime(t)
	if !f.within(t, time.Second, "SELECT EXISTS (SELECT FROM fiefs.kill)") {
		t.Error("the kill isn't recorded")
	}
	if trading {
		f.wantBroker(t, 1, 0)
	}
	free()
	f.run(t)
	f.wantBroker(t, 1, 0)
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionKill)
	wantKills(t, k, "global  true")
}

// wantAnswersInTime kills everything while nothing of the core's pool answers.
func (k *killSwitch) wantAnswersInTime(t *testing.T) {
	t.Helper()
	answersWithin(t, "the preview", 2*readWithin, func() {
		if _, err := k.Preview(t.Context(), views.KillScope{Kind: views.KillGlobal}); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("the preview: %v, want %v", err, context.DeadlineExceeded)
		}
	})
	answersWithin(t, "the kill", 20*time.Second, func() {
		got, err := k.Kill(context.WithoutCancel(t.Context()), killing.Caller{}, "", nil)
		noErr(t, "the kill", err)
		if got.ID != 0 || got.Outcome == views.KillNotRecorded || len(got.Fiefs) != 1 || got.Fiefs[0].State != "suspended" {
			t.Errorf("the kill did %+v, want fief-1 suspended by one that stands under no known number", got)
		}
	})
}

// holdEveryConnection takes every connection of the core's pool that is left, and returns what gives them back.
func (f *gatewayFixture) holdEveryConnection(t *testing.T) func() {
	t.Helper()
	held := make([]*pgxpool.Conn, f.pool.Config().MaxConns-f.pool.Stat().AcquiredConns())
	for i := range held {
		c, err := f.pool.Acquire(t.Context())
		noErr(t, "taking a connection", err)
		held[i] = c
	}
	return sync.OnceFunc(func() {
		for _, c := range held {
			c.Release()
		}
	})
}

// answersWithin fails the test when do takes longer than within.
func answersWithin(t *testing.T, what string, within time.Duration, do func()) {
	t.Helper()
	began := time.Now()
	do()
	took := time.Since(began)
	t.Logf("%s took %s", what, took.Round(time.Millisecond))
	if took > within {
		t.Errorf("%s took %s, want at most %s", what, took, within)
	}
}

// TestAKillGoesOnWithoutTheDatabase loses the database once the signature is verified.
func TestAKillGoesOnWithoutTheDatabase(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 10)
	part := []byte("part-of-a-signature")
	var log bytes.Buffer
	signed := f.verifiedKill(t, part)
	signed.kill.Unstored = errNotStored
	k := f.switchOver(signed, f.gateway, slog.New(slog.NewTextHandler(&log, nil)))
	f.closePools()
	got, err := k.Kill(t.Context(), killing.Caller{}, "", nil)
	noErr(t, "the kill", err)
	if got.Outcome != views.KillNotRecorded {
		t.Errorf("the kill did %+v, want not recorded", got)
	}
	f.wantBroker(t, 1, 0)
	if out := log.String(); strings.Contains(out, string(part)) || !strings.Contains(out, "a kill isn't done") {
		t.Errorf("the log: %s", out)
	}
}

// TestNoRoadKillsWithoutASignature asks each function that kills for one that is unsigned: none
// records or stops anything (D-275).
func TestNoRoadKillsWithoutASignature(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 10)
	unsigned := ownerSigned(fiefsapp.Scope{Agent: "agent-1"})
	unsigned.Signature.Assertion = nil
	off := executionapp.NewKillsOnly(f.fiefStore, f.gatewayStore, nil, f.outbox)
	for name, kill := range map[string]func(context.Context, *fiefsapp.SignedKill) error{
		"Gateway.Kill":      func(ctx context.Context, k *fiefsapp.SignedKill) error { return errOf(f.gateway.Kill(ctx, k)) },
		"BudgetLedger.Kill": func(ctx context.Context, k *fiefsapp.SignedKill) error { return errOf(f.replica.ledger.Kill(ctx, k)) },
		"BudgetLedger.KillEach": func(ctx context.Context, k *fiefsapp.SignedKill) error {
			return f.replica.ledger.KillEach(ctx, k, func(fiefs.ID, executionapp.Outcome) {})
		},
		"KillsOnly.Kill": func(ctx context.Context, k *fiefsapp.SignedKill) error { return errOf(off.Kill(ctx, k)) },
		"RecordKill": func(ctx context.Context, k *fiefsapp.SignedKill) error {
			_, _, err := f.fiefStore.RecordKill(ctx, k)
			return err
		},
	} {
		for what, k := range map[string]*fiefsapp.SignedKill{"none": nil, "no signature": unsigned, "only a scope": {}} {
			if err := kill(t.Context(), k); !errors.Is(err, fiefsapp.ErrKillUnsigned) {
				t.Errorf("%s with %s: %v, want %v", name, what, err, fiefsapp.ErrKillUnsigned)
			}
		}
	}
	f.wantBroker(t, 1, 1)
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	if k := f.newest(t, fiefsapp.Scope{Agent: "agent-1"}); k.ID != 0 {
		t.Errorf("kill %d stands", k.ID)
	}
}

// errOf returns the error of a call.
func errOf[T any](_ T, err error) error { return err }

// TestASignatureRecordsOneKill records it twice, as after an answer of the database that was lost,
// and changes the evidence, which the database refuses.
func TestASignatureRecordsOneKill(t *testing.T) {
	t.Parallel()
	f, ctx := newLedgerFixture(t), t.Context()
	f.byHand = true
	k := ownerSigned(fiefsapp.Scope{Sleeve: "sleeve-1"})
	first, fresh, err := f.store.RecordKill(ctx, k)
	noErr(t, "recording", err)
	again, freshAgain, err := f.store.RecordKill(ctx, k)
	noErr(t, "recording it again", err)
	if !fresh || freshAgain || first != again {
		t.Errorf("recorded as %d (first: %t) and %d (first: %t), want one", first, fresh, again, freshAgain)
	}
	other, _, err := f.store.RecordKill(ctx, ownerSigned(k.Scope))
	noErr(t, "recording another", err)
	if other == first {
		t.Error("another signature is the same kill")
	}
	for _, sql := range []string{
		"UPDATE fiefs.kill_signature SET origin = 'https://other.example.org'", "DELETE FROM fiefs.kill_signature", "TRUNCATE fiefs.kill_signature",
	} {
		if _, err := f.pool.Exec(ctx, sql); err == nil {
			t.Errorf("%s was taken", sql)
		}
	}
}

// TestKillsWhileTradingIsOff kills with no connection to a broker: the fief is suspended and the kill
// stands, and the order stays open at the broker, as the answer says. A kill cut short is finished
// without another signature.
func TestKillsWhileTradingIsOff(t *testing.T) {
	t.Parallel()
	b, ctx := buildTradingOn(t), t.Context()
	b.ordered(t)
	k := b.switchOver(t, nil, quiet())
	seen, err := k.Preview(ctx, agentOne())
	noErr(t, "the preview", err)
	fief := views.KillFief{ID: "fief-1", Agent: "agent-1", Sleeve: agentSleeve, SleeveName: "Agents", State: "active", Orders: views.KillOrders{Open: 1}}
	if diff := cmp.Diff(views.KillPreview{Fiefs: []views.KillFief{fief}}, seen); diff != "" {
		t.Errorf("the preview (-want +got):\n%s", diff)
	}
	id, cred := b.owner.signsKill(t, k, agentOne())
	got, err := k.Kill(ctx, b.owner.owns(), id, cred)
	noErr(t, "the kill", err)
	want := views.KillResult{
		Outcome: views.KillDone, Scope: agentOne(), ID: got.ID, Fiefs: []views.KilledFief{{ID: "fief-1", State: "suspended", Orders: views.KillOrders{Open: 1}}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("the kill did (-want +got):\n%s", diff)
	}
	b.wantState(t, fiefs.StateSuspended)
	b.wantOpenOrders(t, 1)
	_, err = ownerRecords(ctx, k.fiefs, fiefsapp.Scope{Sleeve: agentSleeve})
	noErr(t, "recording a kill that is cut short", err)
	if kills := wantKills(t, k, "agent agent-1 true", "sleeve agents false"); kills[1].SleeveName != "Agents" {
		t.Errorf("the sleeve is named %q", kills[1].SleeveName)
	}
	noErr(t, "going on with it", k.off.ResumeKills(ctx))
	wantKills(t, k, "agent agent-1 true", "sleeve agents true")
}

// TestTheKillServiceIsOnThePluginPort asks a running core whose trading is off for the kills without
// a plugin's token: refused on the plugin port, and unknown to every other one.
func TestTheKillServiceIsOnThePluginPort(t *testing.T) {
	t.Parallel()
	_, ports, _ := startCorePorts(t, emptyDatabase(t), nil, func(*serveConfig) {})
	for name, srv := range map[string]*httptest.Server{"plugin": ports.plugin, "browser": ports.browser} {
		_, err := viewsv1connect.NewKillServiceClient(srv.Client(), srv.URL).ListKills(t.Context(), connect.NewRequest(&viewsv1.ListKillsRequest{}))
		if served := connect.CodeOf(err) == connect.CodePermissionDenied; served != (name == "plugin") {
			t.Errorf("the %s port: %v", name, err)
		}
	}
}

// TestAScopeOfAnUnknownKindIsNoKillOfEverything takes a kind of a later core, and an agent or a
// sleeve without its ID, to the last step before a kill.
func TestAScopeOfAnUnknownKindIsNoKillOfEverything(t *testing.T) {
	t.Parallel()
	for _, s := range []views.KillScope{{}, {Kind: "account", ID: "a"}, {Kind: views.KillAgent}, {Kind: views.KillSleeve}} {
		if got, err := fiefsScope(s); !errors.Is(err, views.ErrInvalidKillScope) {
			t.Errorf("%+v is taken for %+v (%v)", s, got, err)
		}
	}
}
