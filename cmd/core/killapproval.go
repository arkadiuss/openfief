package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// errOtherScope reports a scope of a kill that there isn't.
var errOtherScope = errors.New("no such scope of a kill")

// RequestKillClear puts the clearing of a kill before the owner.
func (f *fiefApprovals) RequestKillClear(ctx context.Context, owner fiefsapp.OwnerSessionID, c *fiefsapp.ClearedKill) (fiefsapp.RequestID, error) {
	return requestFief(ctx, f.approvals, owner, killClearFormat(), c)
}

func killClearFormat() fiefFormat[fiefsapp.ClearedKill, approvals.KillClear] {
	return fiefFormat[fiefsapp.ClearedKill, approvals.KillClear]{
		kind: approvals.KindKillClear, format: approvals.FormatKillClear,
		// The kill's number, since the ID of what it reaches may be none that a request can name.
		subject: func(c *fiefsapp.ClearedKill) string { return "kill-" + strconv.FormatInt(int64(c.Kill), 10) },
		to:      signedKillClear, from: killClearOf,
	}
}

// signedKillClear returns c in the format the owner signs.
func signedKillClear(c *fiefsapp.ClearedKill) approvals.KillClear {
	return approvals.KillClear{
		Scope: string(c.Scope.Kind()), ID: approvals.Quote(c.Scope.ID()), Kill: int64(c.Kill), Since: approvals.WriteMoment(c.Since),
	}
}

// killClearOf returns the clearing of a kill that c says.
func killClearOf(c *approvals.KillClear) (*fiefsapp.ClearedKill, error) {
	id, err := approvals.Unquote(c.ID)
	if err != nil {
		return nil, fmt.Errorf("what the kill reaches: %w", err)
	}
	out := &fiefsapp.ClearedKill{Kill: fiefsapp.KillID(c.Kill)}
	switch c.Scope {
	case approvals.KillOfEverything:
	case approvals.KillOfSleeve:
		out.Scope.Sleeve = fiefsapp.SleeveID(id)
	case approvals.KillOfAgent:
		out.Scope.Agent = fiefsapp.AgentID(id)
	default:
		return nil, errOtherScope
	}
	if out.Since, err = approvals.ReadMoment(c.Since); err != nil {
		return nil, fmt.Errorf("since when the kill stands: %w", err)
	}
	return out, nil
}

// ClearKill ends the kill that the owner saw, with the earlier ones of its scope.
func (l fiefLedger) ClearKill(ctx context.Context, scope fiefsapp.Scope, seen fiefsapp.KillID, by fiefs.Approval) error {
	return l.ledger.ClearKill(ctx, scope, seen, by) //nolint:wrapcheck // the budget ledger says what failed
}
