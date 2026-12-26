package main

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// movingCluster is a cluster whose agents may be switched off and installed again at any moment.
type movingCluster struct{ off, replaced atomic.Bool }

func (c *movingCluster) MayActivate(context.Context) error {
	if c.off.Load() {
		return errAgentsToggleOff
	}
	return nil
}

func (c *movingCluster) AgentInstall(ctx context.Context, agent fiefsapp.AgentID) (fiefsapp.AgentInstall, error) {
	of, err := everyAgent{}.AgentInstall(ctx, agent)
	if c.replaced.Load() {
		of.UID += "-again"
	}
	return of, err
}

// crossing is what may happen while two cores make an approved fief active: do does it, and the
// fief is active after it, or as before says.
type crossing struct {
	do     func(t *testing.T, w *fiefApprovalWorld, c *movingCluster) func() error
	before fiefs.State
	// over is the state of a fief that was active first.
	over fiefs.State
}

func crossings() map[string]crossing {
	return map[string]crossing{
		// Two cores alone always make it active.
		"nothing": {over: fiefs.StateActive, do: func(*testing.T, *fiefApprovalWorld, *movingCluster) func() error {
			return func() error { return nil }
		}},
		"a kill": {before: fiefs.StateProposed, over: fiefs.StateSuspended, do: func(t *testing.T, w *fiefApprovalWorld, _ *movingCluster) func() error {
			t.Helper()
			return func() error {
				_, err := w.ledger.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"}, ownerSessionID)
				return err //nolint:wrapcheck // the test reads the ledger's own error
			}
		}},
		"the passkey's removal": {before: fiefs.StateProposed, over: fiefs.StateActive, do: func(t *testing.T, w *fiefApprovalWorld, _ *movingCluster) func() error {
			t.Helper()
			return w.changesPasskey(t)
		}},
		"the approvals taken back": {before: fiefs.StateProposed, over: fiefs.StateActive, do: func(t *testing.T, w *fiefApprovalWorld, _ *movingCluster) func() error {
			t.Helper()
			return func() error { return w.takesBack(t) }
		}},
		"the switch": {before: fiefs.StateApproved, over: fiefs.StateActive, do: func(_ *testing.T, _ *fiefApprovalWorld, c *movingCluster) func() error {
			return func() error { c.off.Store(true); return nil }
		}},
		"another install": {before: fiefs.StateApproved, over: fiefs.StateActive, do: func(_ *testing.T, _ *fiefApprovalWorld, c *movingCluster) func() error {
			return func() error { c.replaced.Store(true); return nil }
		}},
	}
}

// TestActivationMeetsWhatForbidsIt has two cores make an approved fief active while something
// comes that forbids it, first a little before them and then later each time. The fief is made active once at most, never
// after that something is done, and no core reports a failure it can't name.
func TestActivationMeetsWhatForbidsIt(t *testing.T) {
	t.Parallel()
	for name, tt := range crossings() {
		for late := range 5 {
			t.Run(fmt.Sprintf("%s/%d", name, late), func(t *testing.T) {
				t.Parallel()
				tt.meets(t, time.Duration(late-2)*4*time.Millisecond)
			})
		}
	}
}

// meets has the crossing come late after two cores begin their rounds, or before when late is
// negative.
func (x *crossing) meets(t *testing.T, late time.Duration) {
	t.Helper()
	w, c := newFiefApprovalWorld(t), &movingCluster{}
	w.proposeFor(t)
	w.approvesNew(t)
	do := x.do(t, w, c)
	var (
		lines [2]bytes.Buffer
		cores [2]*fiefActivation
		all   sync.WaitGroup
		did   error
	)
	for i := range cores {
		cores[i] = &fiefActivation{
			fiefs: w.fiefs.WithAgentSwitch(c).WithAgentInstalls(c), leased: w.store, mayRun: c.MayActivate,
			log: newQuietFailures(slog.New(slog.NewTextHandler(&lines[i], nil)), time.Now),
		}
		all.Go(func() {
			<-time.After(-late)
			for range 3 {
				cores[i].round(t.Context())
			}
		})
	}
	all.Go(func() {
		<-time.After(late)
		did = do()
	})
	all.Wait()
	noErr(t, "what comes between", did)
	x.wantOver(t, w)
	was := w.get(t, "fief-1").Fief.State
	for _, a := range cores {
		a.round(t.Context())
	}
	if now := w.get(t, "fief-1").Fief.State; now != was {
		t.Errorf("a later round made the fief %s, which was %s", now, was)
	}
	if said := lines[0].String() + lines[1].String(); strings.Contains(said, "unclassified") {
		t.Errorf("the cores report a failure without its name:\n%s", said)
	}
}

// wantOver checks the fief once the crossing is done and the cores made their rounds.
func (x *crossing) wantOver(t *testing.T, w *fiefApprovalWorld) {
	t.Helper()
	times := 0
	for _, kind := range w.events(t, "fief-1") {
		if kind == "fief."+string(fiefs.EventActivate) {
			times++
		}
	}
	want := x.before
	if times > 0 {
		want = x.over
	}
	if got := w.get(t, "fief-1").Fief.State; got != want || times > 1 {
		t.Errorf("the fief was made active %d times and is %s, want it %s", times, got, want)
	}
}
