package main

import (
	"errors"
	"testing"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
)

// TestAnAgentKnowsItsWakeByAName checks that each wake has a name of its own, by which only the
// agent it is of finds it: the name of another agent's wake, a made-up one and text that is none
// all get the same answer.
func TestAnAgentKnowsItsWakeByAName(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.happen(t, orchestration.EventFill, "f-1")
	f.happen(t, orchestration.EventFill, "f-2")
	history, err := f.wakes.History(t.Context(), "fief-1", 10)
	noErr(t, "listing the wakes", err)
	if len(history) != 2 || history[0].Name == history[1].Name || len(history[0].Name) < 36 {
		t.Fatalf("the wakes are %+v, want two with a random name each", history)
	}
	own := history[0].Name
	if w, err := f.wakes.Named(t.Context(), history[0].Agent, own); err != nil || w.ID != history[0].ID {
		t.Errorf("the agent's own wake: %+v, %v", w, err)
	}
	for _, asked := range []struct {
		agent fiefsapp.AgentID
		name  orchestrationapp.WakeName
	}{
		{"another-agent", own}, {history[0].Agent, "00000000-0000-0000-0000-000000000000"}, {history[0].Agent, ""}, {history[0].Agent, "1"}, {history[0].Agent, "a\x00b"}, {history[0].Agent, "\xff"},
	} {
		if _, err := f.wakes.Named(t.Context(), asked.agent, asked.name); !errors.Is(err, orchestrationapp.ErrUnknownWake) {
			t.Errorf("%q asked by %s: %v, want ErrUnknownWake", asked.name, asked.agent, err)
		}
	}
}
