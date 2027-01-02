package app_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
)

var errDown = errors.New("down")

// toldTo keeps what it is told, or fails with err.
type toldTo struct {
	events []orchestration.Event
	err    error
}

func (t *toldTo) Receive(_ context.Context, e orchestration.Event) error {
	t.events = append(t.events, e)
	return t.err
}

// someFiefs has two fiefs in every scope, each with rules approved by one approval, or fails
// with err.
type someFiefs struct{ err error }

func (f someFiefs) RuleSet(context.Context, fiefs.ID) (fiefsapp.StoredRuleSet, error) {
	return fiefsapp.StoredRuleSet{Approval: "approval-rules"}, f.err
}

func (f someFiefs) InScope(context.Context, fiefsapp.Scope) ([]fiefs.ID, error) {
	return []fiefs.ID{"fief-1", "fief-2"}, f.err
}

// TestWhatAnAgentIsToldOf checks what is made of each kind of event an agent hears of.
func TestWhatAnAgentIsToldOf(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 3, 2, 10, 0, 0, 0, time.UTC)
	told := func(fief fiefs.ID, kind orchestration.EventKind, id string) orchestration.Event {
		return orchestration.Event{Fief: fief, Kind: kind, Ref: orchestration.RefOf(id)}
	}
	of := func(e fiefsapp.Event) fiefsapp.Event {
		e.Fief, e.At = "fief-1", at
		return e
	}
	for name, tt := range map[string]struct {
		event fiefsapp.Event
		want  []orchestration.Event
	}{
		"activated, by the rules' approval": {of(fiefsapp.Event{Kind: fiefsapp.KindFiefActivate}), []orchestration.Event{told("fief-1", orchestration.EventActivated, "approval-rules")}},
		"approved again":                    {of(fiefsapp.Event{Kind: fiefsapp.KindFiefReapprove, Approval: "approval-2"}), []orchestration.Event{told("fief-1", orchestration.EventActivated, "approval-2")}},
		"suspended for a breach": {
			of(fiefsapp.Event{Kind: fiefsapp.KindFiefSuspend, Cause: string(fiefs.SuspensionDrawdownLimit)}),
			[]orchestration.Event{told("fief-1", orchestration.EventLeaseBreach, string(fiefs.SuspensionDrawdownLimit)+"@2026-03-02T10:00:00Z")},
		},
		"suspended by a kill":  {of(fiefsapp.Event{Kind: fiefsapp.KindFiefSuspend, Cause: string(fiefs.SuspensionKill)}), nil},
		"a fill":               {of(fiefsapp.Event{Kind: fiefsapp.KindFillBooked, Intent: "buy-1", Fill: "exec-1"}), []orchestration.Event{told("fief-1", orchestration.EventFill, orchestration.FillRef("buy-1", "exec-1"))}},
		"denied by a rule":     {of(fiefsapp.Event{Kind: fiefsapp.KindIntentRejected, Intent: "buy-1"}), []orchestration.Event{told("fief-1", orchestration.EventPolicyDenied, "buy-1")}},
		"the owner's answer":   {of(fiefsapp.Event{Kind: fiefsapp.KindIntentRouted, Intent: "buy-1", OwnersAnswer: true}), []orchestration.Event{told("fief-1", orchestration.EventApprovalDecided, "buy-1")}},
		"any other change":     {of(fiefsapp.Event{Kind: fiefsapp.KindIntentRouted, Intent: "buy-1"}), nil},
		"a kill, to its scope": {fiefsapp.Event{Kind: fiefsapp.KindKillStands, Kill: 3, At: at}, []orchestration.Event{told("fief-1", orchestration.EventKill, "3"), told("fief-2", orchestration.EventKill, "3")}},
	} {
		wakes := &toldTo{}
		telling := &app.Telling{Wakes: wakes, Fiefs: someFiefs{}, Log: slog.New(slog.DiscardHandler)}
		if err := telling.Enqueue(t.Context(), []fiefsapp.Event{tt.event}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if diff := cmp.Diff(tt.want, wakes.events); diff != "" {
			t.Errorf("%s (-want +got):\n%s", name, diff)
		}
	}
}

// TestWhatFailsTheChange checks that a change fails when what it tells of isn't stored, and
// not when nobody can be told of it.
func TestWhatFailsTheChange(t *testing.T) {
	t.Parallel()
	denied := fiefsapp.Event{Kind: fiefsapp.KindIntentRejected, Fief: "fief-1", Intent: "buy-1"}
	for name, tt := range map[string]struct {
		event fiefsapp.Event
		wakes error
		fiefs error
		want  error
	}{
		"stored":             {denied, nil, nil, nil},
		"not stored":         {denied, errDown, nil, errDown},
		"nobody can be told": {denied, orchestration.ErrInvalidEvent, nil, nil},
		"rules not read":     {fiefsapp.Event{Kind: fiefsapp.KindFiefActivate}, nil, errDown, errDown},
		"the scope not read": {fiefsapp.Event{Kind: fiefsapp.KindKillStands}, nil, errDown, errDown},
	} {
		telling := &app.Telling{Wakes: &toldTo{err: tt.wakes}, Fiefs: someFiefs{tt.fiefs}, Log: slog.New(slog.DiscardHandler)}
		if err := telling.Enqueue(t.Context(), []fiefsapp.Event{tt.event}); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", name, err, tt.want)
		}
	}
}
