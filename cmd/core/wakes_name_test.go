package main

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
)

// TestAnAgentKnowsItsWakeByAName checks that each wake has a name of its own, by which only its
// own fief finds it: the name of another fief's wake, a made-up one and text that is none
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
	if w, err := f.wakes.Named(t.Context(), "fief-1", own); err != nil || w.ID != history[0].ID {
		t.Errorf("the fief's own wake: %+v, %v", w, err)
	}
	for _, asked := range []struct {
		fief fiefs.ID
		name orchestrationapp.WakeName
	}{
		{"fief-2", own}, {"fief-1", "00000000-0000-0000-0000-000000000000"}, {"fief-1", ""}, {"fief-1", "1"}, {"fief-1", "a\x00b"}, {"fief-1", "\xff"},
	} {
		if _, err := f.wakes.Named(t.Context(), asked.fief, asked.name); !errors.Is(err, orchestrationapp.ErrUnknownWake) {
			t.Errorf("%q asked by %s: %v, want ErrUnknownWake", asked.name, asked.fief, err)
		}
	}
}
