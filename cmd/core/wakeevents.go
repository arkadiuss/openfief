package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
)

// eventTaker takes in what agents are told of: *orchestrationapp.Wakes.
type eventTaker interface {
	Receive(ctx context.Context, e orchestration.Event) error
}

// toldFiefs is what the fiefs' store says of a change: *fiefspg.Store.
type toldFiefs interface {
	RuleSet(ctx context.Context, fief fiefs.ID) (fiefsapp.StoredRuleSet, error)
	InScope(ctx context.Context, scope fiefsapp.Scope) ([]fiefs.ID, error)
}

// toldIntents reads an intent: *executionpg.Store.
type toldIntents interface {
	Intent(ctx context.Context, id execution.IntentID) (executionapp.Placed, error)
}

// wakeEvents tells the agents' wakes of what the fiefs and the order gateway publish, each in
// the transaction that publishes it (D-260). It is what tradingAudit hands the events on to.
// A kill's is published once the kill stands, in a transaction after the one that recorded it.
type wakeEvents struct {
	wakes   eventTaker
	fiefs   toldFiefs
	intents toldIntents
	log     *slog.Logger
}

var _ fiefsapp.Outbox = (*wakeEvents)(nil)

// Enqueue tells of the events an agent is told of. One that can't be told is logged, since the
// change matters more. Any other failure means that it isn't stored, and the change fails.
func (w *wakeEvents) Enqueue(ctx context.Context, events []fiefsapp.Event) error {
	for i := range events {
		told, err := w.of(ctx, &events[i])
		if err != nil {
			return fmt.Errorf("what the agent is told of %s: %w", events[i].Kind, err)
		}
		for _, e := range told {
			if err := w.wakes.Receive(ctx, e); errors.Is(err, orchestration.ErrInvalidEvent) {
				w.log.LogAttrs(ctx, slog.LevelError, "an agent can't be told of an event", slog.String("event", events[i].Kind), slog.String("fief", string(e.Fief)))
			} else if err != nil {
				return fmt.Errorf("telling the agent of %s: %w", events[i].Kind, err)
			}
		}
	}
	return nil
}

// of returns what agents are told of e, none for most events.
func (w *wakeEvents) of(ctx context.Context, e *fiefsapp.Event) ([]orchestration.Event, error) {
	switch e.Kind {
	case "fief." + string(fiefs.EventActivate):
		// The approval that activates is the one the rules were approved with.
		rules, err := w.fiefs.RuleSet(ctx, e.Fief)
		if err != nil {
			return nil, fmt.Errorf("reading the approval: %w", err)
		}
		return tell(e.Fief, orchestration.EventActivated, string(rules.Approval)), nil
	case "fief." + string(fiefs.EventReapprove):
		return tell(e.Fief, orchestration.EventActivated, string(e.Approval)), nil
	case "fief." + string(fiefs.EventSuspend):
		if e.Cause == string(fiefs.SuspensionKill) {
			return nil, nil // the kill has an event of its own
		}
		return tell(e.Fief, orchestration.EventLeaseBreach, e.Cause+"@"+e.At.UTC().Format(time.RFC3339Nano)), nil
	case "fill.booked":
		return tell(e.Fief, orchestration.EventFill, orchestration.FillRef(e.Intent, string(e.Fill))), nil
	case "intent." + string(execution.StateRejected):
		return tell(e.Fief, orchestration.EventPolicyDenied, e.Intent), nil
	case "kill.stands":
		return w.killed(ctx, e)
	}
	return w.decided(ctx, e)
}

// tell returns the one event of the fief.
func tell(fief fiefs.ID, kind orchestration.EventKind, id string) []orchestration.Event {
	return []orchestration.Event{{Fief: fief, Kind: kind, Ref: orchestration.RefOf(id)}}
}

// killed tells every fief the kill reaches, in the order of their IDs, as the gateway holds them.
func (w *wakeEvents) killed(ctx context.Context, e *fiefsapp.Event) ([]orchestration.Event, error) {
	ids, err := w.fiefs.InScope(ctx, e.Scope)
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs it reaches: %w", err)
	}
	out := make([]orchestration.Event, 0, len(ids))
	for _, id := range ids {
		out = append(out, tell(id, orchestration.EventKill, strconv.FormatInt(int64(e.Kill), 10))...)
	}
	return out, nil
}

// decided tells of the owner's answer to an intent of the agent's (answered).
func (w *wakeEvents) decided(ctx context.Context, e *fiefsapp.Event) ([]orchestration.Event, error) {
	ofIt := strings.HasPrefix(e.Kind, "intent.") || strings.HasPrefix(e.Kind, "order.")
	if !ofIt || e.Intent == "" || (e.Approval == "" && e.Session == "") {
		return nil, nil
	}
	p, err := w.intents.Intent(ctx, execution.IntentID(e.Intent))
	if err != nil {
		return nil, fmt.Errorf("reading the intent: %w", err)
	}
	if !answered(&p, e) {
		return nil, nil
	}
	return tell(e.Fief, orchestration.EventApprovalDecided, e.Intent), nil
}

// answered says whether e is the owner's answer to the agent's intent p: an approval, whatever
// the rules then made of it, or a denial. An intent that another decision of the owner's ended,
// such as a lower mode, or that is the owner's own sale, is no answer to the agent.
func answered(p *executionapp.Placed, e *fiefsapp.Event) bool {
	if p.Intent.Origin != execution.OriginAgent {
		return false
	}
	return (e.Approval != "" && p.Approval == e.Approval) || (e.Session != "" && p.Order == nil)
}
