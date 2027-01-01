//go:build demohistory

package main

import (
	"context"
	"errors"
	"fmt"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// approved asks for a change by ask and has the owner sign it.
func (y *playedYear) approved(ctx context.Context, ask func(session fiefsapp.OwnerSessionID) (fiefsapp.RequestID, error)) error {
	id, err := ask(fiefsapp.OwnerSessionID(y.owner.id))
	if err != nil {
		return err
	}
	return y.owner.approves(ctx, identity.ApprovalID(id))
}

// act does the owner's step.
func (y *playedYear) act(ctx context.Context, s *demo.HistoryStep) error {
	switch s.Act {
	case demo.ActOpen:
		return y.opens(ctx)
	case demo.ActTradeDirectly:
		return y.tradesDirectly(ctx)
	case demo.ActResolveTrade:
		return y.resolves(ctx, attentiondomain.KindDirectTrade)
	case demo.ActNarrow:
		return y.narrows(ctx, s.DrawdownLimit)
	case demo.ActReapprove:
		return y.approved(ctx, func(by fiefsapp.OwnerSessionID) (fiefsapp.RequestID, error) {
			return y.asking.AskReapproval(ctx, by, y.fief, &fiefsapp.ReapprovalTerms{DrawdownLimit: y.terms.DrawdownLimit})
		})
	case demo.ActKill:
		return y.kills(ctx)
	case demo.ActClearKill:
		return y.clearsKill(ctx)
	case demo.ActAutotrade:
		return y.approved(ctx, func(by fiefsapp.OwnerSessionID) (fiefsapp.RequestID, error) {
			return y.asking.AskModeChange(ctx, by, y.fief, fiefs.ModeAutotrade)
		})
	}
	return fmt.Errorf("%w: no act %s", demo.ErrHistory, s.Act)
}

// narrows gives the fief a drawdown limit of so many percent, which needs no approval: the owner
// does it in their session, over the settings the fief has.
func (y *playedYear) narrows(ctx context.Context, percent int64) error {
	r, err := y.store.Read(ctx, y.fief)
	if err != nil {
		return fmt.Errorf("the fief's settings: %w", err)
	}
	was := r.Fief.Settings()
	to := was
	to.DrawdownLimit = kernel.NewDecimal(percent, 0)
	if _, _, err := y.ledger.TightenSettings(ctx, y.fief, &was, &to, fiefsapp.OwnerSessionID(y.owner.id)); err != nil {
		return fmt.Errorf("changing the fief's settings: %w", err)
	}
	return nil
}

// kills stops the agent with a kill.
func (y *playedYear) kills(ctx context.Context) error {
	k, err := y.owner.kills(ctx, identity.KillScope{Kind: identity.KillAgent, ID: string(y.agentID())})
	if err != nil {
		return err
	}
	if _, err = y.gateway.Kill(ctx, k); err != nil {
		return fmt.Errorf("killing the agent: %w", err)
	}
	return nil
}

// errKills reports another number of kills than the one that the script clears.
var errKills = errors.New("not one kill stands")

// clearsKill clears the kill.
func (y *playedYear) clearsKill(ctx context.Context) error {
	kills, err := y.store.StandingKills(ctx)
	if err != nil {
		return fmt.Errorf("the kills that stand: %w", err)
	}
	if len(kills) != 1 {
		return fmt.Errorf("%w: %d do", errKills, len(kills))
	}
	return y.approved(ctx, func(by fiefsapp.OwnerSessionID) (fiefsapp.RequestID, error) {
		return y.asking.AskKillClear(ctx, by, kills[0].Scope, kills[0].ID)
	})
}

func (y *playedYear) agentID() fiefsapp.AgentID { return y.agent.install.Agent }

// opens proposes the fief on its thesis and has the owner approve it.
func (y *playedYear) opens(ctx context.Context) error {
	draft, err := demo.HistoryThesis()
	if err != nil {
		return fmt.Errorf("the draft of its thesis: %w", err)
	}
	t, err := y.theses.Save(ctx, playedOrigin, y.owner.session, &draft)
	if err != nil {
		return fmt.Errorf("saving its thesis: %w", err)
	}
	id, err := newCallID()
	if err != nil {
		return err
	}
	if err := y.fiefs.Propose(ctx, &fiefsapp.Proposal{
		ID: fiefs.ID(id), Agent: y.agentID(), Sleeve: fiefsapp.SleeveID(demo.OffensiveSleeve), Thesis: t.ID, Lease: y.terms.Lease,
		Account: demo.AgentsAccount, Session: fiefsapp.OwnerSessionID(y.owner.id),
	}); err != nil {
		return fmt.Errorf("proposing it: %w", err)
	}
	y.fief = fiefs.ID(id)
	return y.approved(ctx, func(by fiefsapp.OwnerSessionID) (fiefsapp.RequestID, error) {
		return y.asking.AskNewFief(ctx, by, y.fief, &fiefsapp.FiefTerms{
			ThesisVersion: 1, Mode: fiefs.ModeApproveEach, Gains: fiefs.GainsSweep, DrawdownLimit: y.terms.DrawdownLimit, Rules: y.terms.Rules,
		})
	})
}

// errNoClose reports an instrument without a price to trade at.
var errNoClose = errors.New("the demo has no close")

// tradesDirectly has the owner buy at the broker itself.
func (y *playedYear) tradesDirectly(ctx context.Context) error {
	d, err := demo.HistoryDirectTrade()
	if err != nil {
		return fmt.Errorf("what to trade: %w", err)
	}
	b, err := y.simulated.open(ctx)
	if err != nil {
		return err
	}
	at := y.clock.now()
	day, err := dayIn(at, y.loc)
	if err != nil {
		return err
	}
	load, _, err := y.simulated.loaded(ctx)
	if err != nil {
		return err
	}
	closes, err := demoCloses{seed: load.seed}.Closes(ctx, d.Instrument, day, day)
	if err != nil {
		return fmt.Errorf("the close to trade at: %w", err)
	}
	if len(closes) == 0 {
		return fmt.Errorf("%w on %s", errNoClose, day)
	}
	limit := closes[0].Price.Mul(kernel.NewDecimal(1, 0).Add(d.AbovePercent.Mul(kernel.NewDecimal(1, -2)))).MinorDown()
	if _, err = b.Direct(ctx, demo.AgentsAccount, d.Instrument, execution.SideBuy, d.Units, limit); err != nil {
		return fmt.Errorf("the trade: %w", err)
	}
	return nil
}

// errNoItem reports an attention item that isn't there, or isn't alone.
var errNoItem = errors.New("the Inbox doesn't have the one item the owner is to resolve")

// resolves has the owner resolve the one item of the kind that is open in the Inbox.
func (y *playedYear) resolves(ctx context.Context, kind attentiondomain.Kind) error {
	items, err := y.items.Standing(ctx, kind)
	if err != nil {
		return fmt.Errorf("reading the Inbox: %w", err)
	}
	if len(items) != 1 {
		return fmt.Errorf("%w: %d of %s", errNoItem, len(items), kind)
	}
	if _, err = y.items.Resolve(ctx, playedOrigin, y.owner.session, items[0].ID); err != nil {
		return fmt.Errorf("resolving %s: %w", kind, err)
	}
	return nil
}

// leaves ends the owner's part: they put the notice of their passkey away, and it is removed. The
// demo's past is complete with that.
func (y *playedYear) leaves(ctx context.Context) error {
	if err := y.owner.signsIn(ctx); err != nil {
		return err
	}
	if err := y.resolves(ctx, attentiondomain.KindPasskeyAdded); err != nil {
		return err
	}
	if err := y.owner.leaves(ctx, y.pool, y.changes, y.clock.now()); err != nil {
		return err
	}
	return y.audit.drain(ctx, 0)
}
