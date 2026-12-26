package main

import (
	"context"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// killer is what kills a scope for the owner: a budget ledger or the gateway over one,
// each with its own answer.
type killer[T any] interface {
	Kill(ctx context.Context, scope fiefsapp.Scope, by fiefsapp.OwnerSessionID) (T, error)
}

// ownerKills has the owner kill the scope with what.
func ownerKills[T any](ctx context.Context, what killer[T], scope fiefsapp.Scope) (T, error) { //nolint:ireturn // T is what the ledger or the gateway answers, a struct
	return what.Kill(ctx, scope, ownerSessionID) //nolint:wrapcheck // the test reads the kill's own error
}

// ownerKillsEach is ownerKills, telling each fief as it is stopped.
func ownerKillsEach(ctx context.Context, ledger *executionapp.BudgetLedger, scope fiefsapp.Scope, tell executionapp.Told) error {
	return ledger.KillEach(ctx, scope, ownerSessionID, tell) //nolint:wrapcheck // as above
}

// killRecorder is a store of the kills.
type killRecorder interface {
	RecordKill(ctx context.Context, scope fiefsapp.Scope) (fiefsapp.KillID, error)
}

// ownerRecords stores a kill of the scope by the owner that has stopped nothing yet.
func ownerRecords(ctx context.Context, store killRecorder, scope fiefsapp.Scope) (fiefsapp.KillID, error) {
	return store.RecordKill(ctx, scope) //nolint:wrapcheck // as above
}
