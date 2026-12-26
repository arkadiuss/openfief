package app

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// ClearedKill is a kill as the owner is asked to clear it (D-275).
type ClearedKill struct {
	Scope Scope
	Kill  KillID
	// Since is when it was recorded.
	Since time.Time
}

// Same reports whether c and d say the same.
func (c *ClearedKill) Same(d *ClearedKill) bool {
	return c.Scope == d.Scope && c.Kill == d.Kill && c.Since.Equal(d.Since)
}

// KillClearer ends a kill (KillClear) in the transaction ctx carries, which the execution
// context does.
type KillClearer interface {
	ClearKill(ctx context.Context, scope Scope, seen KillID, by fiefs.Approval) error
}

// AskKillClear asks for the approval that clears the kill of the scope that the owner saw,
// with the earlier ones of that scope. It fails with ErrKillChanged when that isn't the
// newest one standing there, and with ErrKillUnfinished while it hasn't stopped every fief.
func (a *Asking) AskKillClear(ctx context.Context, owner OwnerSessionID, scope Scope, seen KillID) (RequestID, error) {
	out, err := ask(ctx, a, owner, a.killClear(scope, seen), a.requests.RequestKillClear)
	if err != nil {
		return "", fmt.Errorf("asking to clear a kill: %w", err)
	}
	return out, nil
}

// TakeKillClear is TakeNewFief for clearing a kill. It activates no fief: each needs its own
// reapproval.
func (a *Asking) TakeKillClear(ctx context.Context, by fiefs.Approval, signed *ClearedKill, approve func(context.Context, *ClearedKill) error) error {
	if err := take(ctx, a, by, signed, a.killClear(signed.Scope, signed.Kill), approve); err != nil {
		return fmt.Errorf("taking the approval that clears a kill: %w", err)
	}
	return nil
}

// killClear is the clearing of the kill seen of the scope.
func (a *Asking) killClear(scope Scope, seen KillID) *asked[ClearedKill] {
	return &asked[ClearedKill]{
		// It is about no fief. Clearing holds the kill's row itself, before the approval's, and
		// looks again then whether it is the newest.
		hold: func(context.Context) (Record, error) { return Record{}, scope.Check() },
		content: func(ctx context.Context, _ *Record) (*ClearedKill, error) {
			kills, err := a.fiefs.Kills(ctx)
			if err != nil {
				return nil, err
			}
			i := slices.IndexFunc(kills, func(k StandingKill) bool { return k.ID == seen && k.Scope == scope })
			if i < 0 {
				return nil, ErrKillChanged
			}
			return &ClearedKill{Scope: scope, Kill: seen, Since: kills[i].At}, nil
		},
		apply: func(ctx context.Context, c *ClearedKill, by fiefs.Approval) error {
			return a.ledger.ClearKill(ctx, c.Scope, c.Kill, by)
		},
		same: (*ClearedKill).Same,
	}
}
