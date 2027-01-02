package views_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/views"
)

// TestHowAWakeEndedIsNeverGuessed names an end only for the words that say it.
func TestHowAWakeEndedIsNeverGuessed(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		state, failure, block string
		want                  views.FiefWakeEnd
	}{
		{"recorded", "", "", views.FiefWakeAtWork},
		{"running", "", "", views.FiefWakeAtWork},
		{"done", "", "", views.FiefWakeEnded},
		{"timed_out", "", "", views.FiefWakeTimedOut},
		{"failed", "agent", "", views.FiefWakeAgentStopped},
		{"failed", "blocked", "kill", views.FiefWakeKilled},
		{"failed", "blocked", "suspended", views.FiefWakeNotKnown},
		{"failed", "not_started", "", views.FiefWakeNotKnown},
		{"failed", "core_lost", "", views.FiefWakeNotKnown},
		{"failed", "core_stopped", "kill", views.FiefWakeNotKnown},
		{"", "", "", views.FiefWakeNotKnown},
		{"something new", "", "", views.FiefWakeNotKnown},
	} {
		if got := views.EndOfFiefWake(c.state, c.failure, c.block); got != c.want {
			t.Errorf("%q %q %q ended %q, want %q", c.state, c.failure, c.block, got, c.want)
		}
	}
}

// TestAReaderIsGivenNoFieldOfAWakeThatIsNotNamed sets every field: without the grant only those the
// account's grant shows are left.
func TestAReaderIsGivenNoFieldOfAWakeThatIsNotNamed(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	w := views.FiefWake{
		ID: "w", Number: 1, Began: at, Cause: "event", Events: []string{"kill"}, State: "failed", Failure: "blocked", Block: "kill",
		Reviewed: true, Forgotten: true, End: views.FiefWakeKilled, Intents: views.FiefIntentCounts{Allowed: 1, Denied: 2, Unreadable: 3},
	}
	if diff := cmp.Diff(w, w.ForReader(true)); diff != "" {
		t.Errorf("with the grant (-want +got):\n%s", diff)
	}
	want := views.FiefWake{ID: "w", Number: 1, Began: at, Intents: w.Intents, Withheld: true}
	if diff := cmp.Diff(want, w.ForReader(false)); diff != "" {
		t.Errorf("without (-want +got):\n%s", diff)
	}
}

// TestASpanHoldsNoMoreThanItsLimit cuts each list and says so.
func TestASpanHoldsNoMoreThanItsLimit(t *testing.T) {
	t.Parallel()
	happened := views.FiefHappened{
		Orders: []views.FiefOrder{{ID: "a", Fills: []views.FiefFill{{ID: "x1"}}}, {ID: "b"}},
		Denied: []string{"b", "a"}, Ended: []string{"gone", "a"},
		Filled: []views.FiefFillRef{{Order: "a", Fill: "x1"}, {Order: "a", Fill: "x2"}},
	}
	history := []views.FiefHistoryEntry{{}, {}}
	// History, denied, ended and filled, and whether there was more.
	for limit, want := range map[int]string{2: "2 b a | a | x1 | false", 1: "1 b |  | x1 | true"} {
		got := views.NewFiefSpan(history, &happened, limit)
		if diff := cmp.Diff(want, spanLine(&got)); diff != "" {
			t.Errorf("at %d (-want +got):\n%s", limit, diff)
		}
	}
}

func spanLine(s *views.FiefSpan) string {
	denied := append(make([]string, 0, 1+len(s.Denied)), strconv.Itoa(len(s.History)))
	ended, filled := make([]string, 0, len(s.Ended)), make([]string, 0, len(s.Filled))
	for i := range s.Denied {
		denied = append(denied, s.Denied[i].ID)
	}
	for i := range s.Ended {
		ended = append(ended, s.Ended[i].ID)
	}
	for i := range s.Filled {
		filled = append(filled, s.Filled[i].Fill.ID)
	}
	return strings.Join(denied, " ") + " | " + strings.Join(ended, " ") + " | " + strings.Join(filled, " ") + " | " + strconv.FormatBool(s.More)
}
