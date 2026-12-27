package main

import (
	"context"
	"crypto/rand"
	"time"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// killer is what kills a scope for the owner: a budget ledger or the gateway over one,
// each with its own answer.
type killer[T any] interface {
	Kill(ctx context.Context, k *fiefsapp.SignedKill) (T, error)
}

// ownerSigned returns a kill of the scope as the owner signed it, each time with another
// signature. What the signature says is made up: the ledger and the gateway don't verify it.
func ownerSigned(scope fiefsapp.Scope) *fiefsapp.SignedKill {
	return &fiefsapp.SignedKill{Scope: scope, Signature: madeUpSignature()}
}

// revoking returns the revoking of the fief as the owner signed it, made up like ownerSigned's.
func revoking(fief fiefs.ID) *fiefsapp.SignedRevocation {
	return &fiefsapp.SignedRevocation{Fief: fief, Signature: madeUpSignature()}
}

// madeUpSignature returns a whole signature of the owner's that verifies as nothing, another each time.
func madeUpSignature() fiefsapp.OwnerSignature {
	nonce := make([]byte, 32)
	_, _ = rand.Read(nonce) // it never fails
	return fiefsapp.OwnerSignature{
		Session: ownerSessionID, Origin: "https://openfief.test", ExpiresAt: time.Date(2026, 3, 2, 10, 5, 0, 0, time.UTC),
		Nonce: nonce, CredentialID: []byte("credential"), PublicKey: []byte("key"),
		AuthenticatorData: []byte("authenticator"), ClientDataJSON: []byte("client"), Assertion: []byte("signature"),
	}
}

// ownerKills has the owner kill the scope with what.
func ownerKills[T any](ctx context.Context, what killer[T], scope fiefsapp.Scope) (T, error) { //nolint:ireturn // T is what the ledger or the gateway answers, a struct
	return what.Kill(ctx, ownerSigned(scope)) //nolint:wrapcheck // the test reads the kill's own error
}

// ownerKillsEach is ownerKills, telling each fief as it is stopped.
func ownerKillsEach(ctx context.Context, ledger *executionapp.BudgetLedger, scope fiefsapp.Scope, tell executionapp.Told) error {
	return ledger.KillEach(ctx, ownerSigned(scope), tell) //nolint:wrapcheck // as above
}

// killRecorder is a store of the kills.
type killRecorder interface {
	RecordKill(ctx context.Context, k *fiefsapp.SignedKill) (fiefsapp.KillID, bool, error)
}

// ownerRecords stores a kill of the scope by the owner that has stopped nothing yet.
func ownerRecords(ctx context.Context, store killRecorder, scope fiefsapp.Scope) (fiefsapp.KillID, error) {
	id, _, err := store.RecordKill(ctx, ownerSigned(scope))
	return id, err //nolint:wrapcheck // as above
}
