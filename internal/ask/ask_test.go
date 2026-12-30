package ask

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

// TestLimitsDefaultsAndOverrides checks D-208's defaults, which a zero field
// takes, and that a set limit replaces only its own field.
func TestLimitsDefaultsAndOverrides(t *testing.T) {
	t.Parallel()
	want := Limits{ToolRounds: 5, ToolCalls: 10, OutputTokens: 800, Deadline: 2 * time.Minute, CallTimeout: 45 * time.Second}
	tests := []struct {
		name string
		in   Limits
		want Limits
	}{
		{name: "defaults", in: Limits{}, want: want},
		{name: "one field", in: Limits{ToolCalls: 3}, want: Limits{ToolRounds: 5, ToolCalls: 3, OutputTokens: 800, Deadline: 2 * time.Minute, CallTimeout: 45 * time.Second}},
		{name: "negative is unset", in: Limits{ToolRounds: -1, OutputTokens: -5}, want: want},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, tt.in.WithDefaults()); diff != "" {
				t.Errorf("limits (-want +got):\n%s", diff)
			}
		})
	}
	if diff := cmp.Diff(want, DefaultLimits()); diff != "" {
		t.Errorf("DefaultLimits (-want +got):\n%s", diff)
	}
}

func TestLimitsValidate(t *testing.T) {
	t.Parallel()
	most := Limits{ToolRounds: maxToolRounds, ToolCalls: maxToolCalls, OutputTokens: maxOutputTokens, Deadline: maxDeadline, CallTimeout: maxDeadline}
	tests := []struct {
		name string
		edit func(*Limits)
		ok   bool
	}{
		{name: "the most", edit: func(*Limits) {}, ok: true},
		{name: "D-208's", edit: func(l *Limits) { *l = DefaultLimits() }, ok: true},
		{name: "the least", edit: func(l *Limits) {
			*l = Limits{ToolRounds: 1, ToolCalls: 1, OutputTokens: 1, Deadline: minDeadline, CallTimeout: minDeadline}
		}, ok: true},
		{name: "no rounds", edit: func(l *Limits) { l.ToolRounds = 0 }},
		{name: "rounds above the most", edit: func(l *Limits) { l.ToolRounds++ }},
		{name: "no calls", edit: func(l *Limits) { l.ToolCalls = 0 }},
		{name: "calls above the most", edit: func(l *Limits) { l.ToolCalls++ }},
		{name: "tokens below zero", edit: func(l *Limits) { l.OutputTokens = -5 }},
		{name: "tokens above the most", edit: func(l *Limits) { l.OutputTokens++ }},
		{name: "a deadline too short", edit: func(l *Limits) { l.Deadline = minDeadline - 1 }},
		{name: "a deadline too long", edit: func(l *Limits) { l.Deadline++ }},
		{name: "a call too short", edit: func(l *Limits) { l.CallTimeout = minDeadline - 1 }},
		{name: "a call too long", edit: func(l *Limits) { l.CallTimeout++ }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			l := most
			tt.edit(&l)
			if err := l.Validate(); (err == nil) != tt.ok || (err != nil && !errors.Is(err, ErrLimits)) {
				t.Errorf("Validate(%+v) = %v, want ok %v", l, err, tt.ok)
			}
		})
	}
}

func TestCapAnswerCutsAtTheLimit(t *testing.T) {
	t.Parallel()
	whole := strings.Repeat("é", maxAnswerRunes)
	if got := CapAnswer(whole); got != whole {
		t.Error("an answer at the limit was changed")
	}
	if got := CapAnswer(whole + "é"); got != whole+"…" {
		t.Errorf("an answer over the limit has %d characters, want the limit and an ellipsis", len([]rune(got)))
	}
}
