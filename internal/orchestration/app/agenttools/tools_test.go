package agenttools_test

import (
	"cmp"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/orchestration/app/agenttools"
)

var errBroken = errors.New("made-up failure")

// world is one agent's wake, fief and gateway. It counts the wakes it was asked for.
type world struct {
	refused   error
	leasedErr error
	other     bool
	asked     int
	later     time.Duration
	// written are the reviews by install, as the wakes keep them.
	written map[string]*app.WrittenReview
}

func (w *world) WriteReview(_ context.Context, id app.WakeID, install string, thesisVersion int, r *orchestration.Review) error {
	if w.written == nil {
		w.written = map[string]*app.WrittenReview{}
	}
	w.written[install] = &app.WrittenReview{Wake: id, Install: install, ThesisVersion: thesisVersion, Review: *r}
	return nil
}

func (w *world) LatestReview(_ context.Context, _ fiefs.ID, install string) (*app.WrittenReview, error) {
	return w.written[install], nil
}

func (w *world) Named(_ context.Context, agent fiefsapp.AgentID, name app.WakeName) (app.Wake, error) {
	w.asked++
	if agent != "agent-1" || name != "wake-1" {
		return app.Wake{}, app.ErrUnknownWake
	}
	return app.Wake{ID: 1, Name: name, Fief: "fief-1", Started: time.Unix(0, 0)}, nil
}

func (w *world) Call(ctx context.Context, _ app.WakeID, call func(ctx context.Context) error) error {
	if w.refused != nil {
		return w.refused
	}
	return call(ctx)
}

func (w *world) Leased(_ context.Context, _ fiefs.ID, install string) (bool, error) {
	return install == "uid-one" && !w.other, w.leasedErr
}

func (*world) Fief(context.Context, fiefs.ID) (agenttools.Fief, error) {
	return agenttools.Fief{Mode: fiefs.ModeAutotrade}, nil
}

func (*world) Thesis(context.Context, fiefs.ID) (agenttools.Thesis, error) {
	return agenttools.Thesis{Version: 3}, nil
}

func (w *world) tools() *agenttools.Tools {
	return agenttools.New(&agenttools.Deps{Wakes: w, Fiefs: w, Run: time.Minute, Now: func() time.Time { return time.Unix(0, 0).Add(w.later) }})
}

// caller is the fief's own agent.
func caller() agenttools.Caller { return agenttools.Caller{Agent: "agent-1", Install: "uid-one"} }

// TestWhoMayCall checks what a call says to a caller that isn't the fief's agent, which is the same
// for each, to one that may not call now, and while something can't be told.
func TestWhoMayCall(t *testing.T) {
	t.Parallel()
	blocked := func(b orchestration.Block) *world { return &world{refused: &app.CallRefusedError{Block: b}} }
	for name, tc := range map[string]struct {
		world  *world
		caller agenttools.Caller
		wake   string
		want   error
		reason agenttools.Reason
	}{
		"its agent":            {world: &world{}},
		"another agent":        {world: &world{}, caller: agenttools.Caller{Agent: "agent-2", Install: "uid-one"}, want: agenttools.ErrMayNot},
		"another install":      {world: &world{}, caller: agenttools.Caller{Agent: "agent-1", Install: "uid-two"}, want: agenttools.ErrMayNot},
		"no such wake":         {world: &world{}, wake: "wake-2", want: agenttools.ErrMayNot},
		"no wake named":        {world: &world{}, wake: " ", want: agenttools.ErrMayNot},
		"not its fief":         {world: &world{other: true}, want: agenttools.ErrMayNot},
		"not told whose":       {world: &world{leasedErr: errBroken}, want: errBroken},
		"lost meanwhile":       {world: blocked(orchestration.BlockAgentLost), want: agenttools.ErrMayNot},
		"no right":             {world: blocked(orchestration.BlockNotGranted), want: agenttools.ErrMayNot},
		"not known":            {world: &world{refused: app.ErrNotKnown}, want: app.ErrNotKnown},
		"its wake is over":     {world: blocked(orchestration.BlockNone), reason: agenttools.ReasonWakeOver},
		"agents off":           {world: blocked(orchestration.BlockAgentsOff), reason: agenttools.ReasonAgentsOff},
		"nothing enforces it":  {world: blocked(orchestration.BlockNoPermissions), reason: agenttools.ReasonAgentsOff},
		"killed":               {world: blocked(orchestration.BlockKill), reason: agenttools.ReasonKilled},
		"its fief isn't there": {world: blocked(orchestration.BlockFiefNotActive), reason: agenttools.ReasonFiefNotActive},
		"its fief is over":     {world: blocked(orchestration.BlockFiefOver), reason: agenttools.ReasonFiefNotActive},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if tc.caller == (agenttools.Caller{}) {
				tc.caller = caller()
			}
			f, err := tc.world.tools().Fief(t.Context(), tc.caller, cmp.Or(tc.wake, "wake-1"))
			var reason agenttools.Reason
			if refused, ok := errors.AsType[*agenttools.NotNowError](err); ok {
				reason, tc.want = refused.Reason, err
			}
			if !errors.Is(err, tc.want) || reason != tc.reason || (err == nil) != (f.Mode != "") || (err != nil) != (tc.want != nil) {
				t.Errorf("the call: %+v, %v (%q), want %v (%q)", f, err, reason, tc.want, tc.reason)
			}
		})
	}
}

// TestCallsAreCapped has an agent call without end: past its limit nothing of a call is looked at,
// another agent isn't held back by it, and with time it may call again, as often as it made up for.
func TestCallsAreCapped(t *testing.T) {
	t.Parallel()
	w := &world{}
	tools := w.tools()
	answered := func() int {
		var n int
		for range 1000 {
			_, err := tools.Fief(t.Context(), caller(), "wake-1")
			if err != nil && !errors.Is(err, agenttools.ErrTooMany) {
				t.Fatal(err)
			}
			if err == nil {
				n++
			}
		}
		return n
	}
	if n := answered(); n != 300 || w.asked != n {
		t.Errorf("%d calls at once were answered and %d looked at, want 300", n, w.asked)
	}
	if _, err := tools.Fief(t.Context(), agenttools.Caller{Agent: "agent-2", Install: "uid-two"}, "wake-1"); !errors.Is(err, agenttools.ErrMayNot) {
		t.Errorf("another agent's call: %v, want ErrMayNot", err)
	}
	w.later = 2 * time.Second
	if n := answered(); n != 20 {
		t.Errorf("two seconds later %d calls were answered, want 20", n)
	}
	w.later = time.Hour
	if n := answered(); n != 300 {
		t.Errorf("an hour later %d calls were answered, want 300", n)
	}
}

// TestWriteReview has the fief's agent write a review, which is checked only once it may call, and
// read it at its next wake.
func TestWriteReview(t *testing.T) {
	t.Parallel()
	good := orchestration.Review{Holds: orchestration.ThesisHoldsUnsure, Nearest: "None."}
	w := &world{}
	tools := w.tools()
	if wake, err := tools.Wake(t.Context(), caller(), "wake-1"); err != nil || wake.LastReview != nil {
		t.Fatalf("a wake before the first review: %+v, %v", wake.LastReview, err)
	}
	refusesReviews(t, tools, &good)
	if len(w.written) != 0 {
		t.Fatalf("a refused review was written: %+v", w.written)
	}
	if err := tools.WriteReview(t.Context(), caller(), "wake-1", &good); err != nil {
		t.Fatal(err)
	}
	wake, err := tools.Wake(t.Context(), caller(), "wake-1")
	if err != nil || wake.LastReview == nil {
		t.Fatalf("the wake after a review: %+v, %v", wake.LastReview, err)
	}
	if got := wake.LastReview; got.ThesisVersion != 3 || got.Wake != 1 || !got.Review.Same(&good) {
		t.Errorf("the review: %+v", got)
	}
}

// refusesReviews has the reviews that the tools don't take: another agent's, before anything of it
// is looked at, none, and one over a limit.
func refusesReviews(t *testing.T, tools *agenttools.Tools, good *orchestration.Review) {
	t.Helper()
	other := agenttools.Caller{Agent: "agent-2", Install: "uid-two"}
	for name, tc := range map[string]struct {
		caller agenttools.Caller
		review *orchestration.Review
		want   error
	}{
		"not its agent":       {caller: other, review: good, want: agenttools.ErrMayNot},
		"not its agent, none": {caller: other, want: agenttools.ErrMayNot},
		"none":                {caller: caller(), want: agenttools.ErrMalformed},
		"over a limit":        {caller: caller(), review: &orchestration.Review{Holds: orchestration.ThesisHoldsYes}, want: orchestration.ErrInvalidReview},
	} {
		if err := tools.WriteReview(t.Context(), tc.caller, "wake-1", tc.review); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", name, err, tc.want)
		}
	}
}
