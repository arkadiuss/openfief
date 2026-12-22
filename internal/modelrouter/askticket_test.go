package modelrouter_test

import (
	"errors"
	"maps"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/modelrouter"
)

// ticketAt is a ticket of the session "s" issued at issued under D-208's caps.
func ticketAt(issued time.Time) modelrouter.AskTicket {
	return modelrouter.NewAskTicket("s", false, issued, modelrouter.DefaultAskCaps())
}

func TestDefaultAskCapsAreD208s(t *testing.T) {
	t.Parallel()
	want := modelrouter.AskCaps{ModelCalls: 7, ToolRounds: 5, ToolCalls: 10, OutputTokens: 800, Lifetime: 150 * time.Second}
	if diff := cmp.Diff(want, modelrouter.DefaultAskCaps()); diff != "" {
		t.Errorf("DefaultAskCaps (-want +got):\n%s", diff)
	}
}

func TestAskTicketTakeRefusesAnotherSessionOrAnExpiredTicket(t *testing.T) {
	t.Parallel()
	issued := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		session string
		at      time.Time
		wantErr error
	}{
		{name: "the session it was issued to", session: "s", at: issued.Add(time.Minute)},
		{name: "another session", session: "other", at: issued, wantErr: modelrouter.ErrNoAskTicket},
		{name: "no session", session: "", at: issued, wantErr: modelrouter.ErrNoAskTicket},
		{name: "the moment it expires", session: "s", at: issued.Add(150 * time.Second), wantErr: modelrouter.ErrNoAskTicket},
		{name: "after it expired", session: "s", at: issued.Add(time.Hour), wantErr: modelrouter.ErrNoAskTicket},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tk := ticketAt(issued)
			_, err := tk.Take(tt.at, tt.session, true, 800)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Take = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestAskTicketOutputLimitIsNeverUnbounded(t *testing.T) {
	t.Parallel()
	issued := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		used      int64
		requested int64
		want      int64
	}{
		{name: "zero asks for none, so the question's cap", requested: 0, want: 800},
		{name: "a negative limit is none", requested: -1, want: 800},
		{name: "more than the cap", requested: 100000, want: 800},
		{name: "less than the cap", requested: 300, want: 300},
		{name: "zero after some were used: what is left", used: 650, requested: 0, want: 150},
		{name: "more than is left", used: 650, requested: 800, want: 150},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tk := ticketAt(issued)
			tk.OutputTokens = tt.used
			call, err := tk.Take(issued, "s", false, tt.requested)
			if err != nil {
				t.Fatalf("Take: %v", err)
			}
			if call.MaxOutputTokens != tt.want {
				t.Errorf("limit = %d, want %d", call.MaxOutputTokens, tt.want)
			}
			if tk.OutputTokens != tt.used+tt.want {
				t.Errorf("reserved = %d, want %d", tk.OutputTokens, tt.used+tt.want)
			}
		})
	}
}

func TestAskTicketSettleCountsWhatTheAnswerUsed(t *testing.T) {
	t.Parallel()
	issued := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	tk := ticketAt(issued)
	call, err := tk.Take(issued, "s", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err = tk.Settle(call, []modelrouter.Tool{{Name: "show"}}, []modelrouter.ToolCall{{ID: "a", Name: "show"}, {ID: "b", Name: "quote"}, {ID: "c", Name: "show"}}, 120); err != nil {
		t.Fatalf("Settle: %v", err)
	}
	if diff := cmp.Diff(map[string]string{"a": "show", "b": "", "c": "show"}, tk.HandedCalls); diff != "" {
		t.Errorf("calls handed out (-want +got), a tool the call did not offer unnamed:\n%s", diff)
	}
	if tk.ToolCalls != 3 || tk.OutputTokens != 120 || tk.ModelCalls != 1 || tk.ToolRounds != 1 {
		t.Errorf("after one answer: %+v, want 1 call, 1 tool round, 3 tool calls and 120 tokens", tk)
	}
	next, err := tk.Take(issued, "s", false, 800)
	if err != nil || next.MaxOutputTokens != 680 {
		t.Errorf("next call's limit = %d, %v; want the 680 left", next.MaxOutputTokens, err)
	}
}

// TestAskTicketSettleRefusesAToolCallIDItCantKeep checks D-231's placing of
// a tool result by its call's ID: an answer with a tool call that has no ID,
// or an ID the question already holds, from the same answer or an earlier
// one, is refused, keeps none of its tool calls, so a later call can't rename
// an earlier one's tool, and is still counted.
func TestAskTicketSettleRefusesAToolCallIDItCantKeep(t *testing.T) {
	t.Parallel()
	issued := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	offered := []modelrouter.Tool{{Name: "quote"}, {Name: "calc"}}
	tests := []struct {
		name    string
		earlier []modelrouter.ToolCall
		calls   []modelrouter.ToolCall
	}{
		{name: "an empty ID", calls: []modelrouter.ToolCall{{ID: "", Name: "quote"}}},
		{name: "an empty ID after a good one", calls: []modelrouter.ToolCall{{ID: "q", Name: "quote"}, {ID: "", Name: "calc"}}},
		{name: "a market price then the calculator under one ID in one answer", calls: []modelrouter.ToolCall{{ID: "q", Name: "quote"}, {ID: "q", Name: "calc"}}},
		{name: "a market price then a tool not offered under one ID in one answer", calls: []modelrouter.ToolCall{{ID: "q", Name: "quote"}, {ID: "q", Name: "mystery"}}},
		{name: "the calculator under the ID of an earlier answer's market price", earlier: []modelrouter.ToolCall{{ID: "q", Name: "quote"}}, calls: []modelrouter.ToolCall{{ID: "q", Name: "calc"}}},
		{name: "a tool not offered under the ID of an earlier answer's market price", earlier: []modelrouter.ToolCall{{ID: "q", Name: "quote"}}, calls: []modelrouter.ToolCall{{ID: "n", Name: "calc"}, {ID: "q", Name: "mystery"}}},
		{name: "the ID of an earlier answer's tool that was not offered", earlier: []modelrouter.ToolCall{{ID: "n", Name: "mystery"}}, calls: []modelrouter.ToolCall{{ID: "n", Name: "quote"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tk := answered(t, issued, offered, tt.earlier)
			before := tk
			before.HandedCalls = maps.Clone(tk.HandedCalls)
			call, err := tk.Take(issued, "s", true, 100)
			if err != nil {
				t.Fatal(err)
			}
			if err := tk.Settle(call, offered, tt.calls, 20); !errors.Is(err, modelrouter.ErrAskToolCallID) {
				t.Errorf("Settle = %v, want ErrAskToolCallID", err)
			}
			want := before
			want.ModelCalls, want.ToolRounds = before.ModelCalls+1, before.ToolRounds+1
			want.ToolCalls, want.OutputTokens = before.ToolCalls+len(tt.calls), before.OutputTokens+20
			if diff := cmp.Diff(want, tk, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("after a refused answer (-want +got), counted as made and keeping none of its calls:\n%s", diff)
			}
		})
	}
}

// answered is a ticket of the session "s" issued at issued whose question had
// one answer asking for calls, offering offered, or none when calls is nil.
func answered(t *testing.T, issued time.Time, offered []modelrouter.Tool, calls []modelrouter.ToolCall) modelrouter.AskTicket {
	t.Helper()
	tk := ticketAt(issued)
	if calls == nil {
		return tk
	}
	call, err := tk.Take(issued, "s", true, 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := tk.Settle(call, offered, calls, 10); err != nil {
		t.Fatalf("the earlier answer: %v", err)
	}
	return tk
}

func TestAskTicketRefusesPastEachCap(t *testing.T) {
	t.Parallel()
	issued := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name  string
		used  func(*modelrouter.AskTicket)
		tools bool
		want  modelrouter.AskCap
	}{
		{name: "seven model calls", used: func(t *modelrouter.AskTicket) { t.ModelCalls = 7 }, want: modelrouter.CapModelCalls},
		{name: "five rounds that offered tools, offering tools again", used: func(t *modelrouter.AskTicket) { t.ModelCalls, t.ToolRounds = 5, 5 }, tools: true, want: modelrouter.CapToolRounds},
		{name: "ten tool calls, offering tools again", used: func(t *modelrouter.AskTicket) { t.ModelCalls, t.ToolRounds, t.ToolCalls = 2, 2, 10 }, tools: true, want: modelrouter.CapToolCalls},
		{name: "every output token", used: func(t *modelrouter.AskTicket) { t.ModelCalls, t.OutputTokens = 1, 800 }, want: modelrouter.CapOutputTokens},
		{name: "more output tokens than the cap", used: func(t *modelrouter.AskTicket) { t.ModelCalls, t.OutputTokens = 1, 900 }, want: modelrouter.CapOutputTokens},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tk := ticketAt(issued)
			tt.used(&tk)
			before := tk
			_, err := tk.Take(issued, "s", tt.tools, 0)
			if diff := cmp.Diff(before, tk); diff != "" {
				t.Errorf("a refused call changed the ticket (-before +after):\n%s", diff)
			}
			capErr, ok := errors.AsType[*modelrouter.AskCapError](err)
			if !ok || capErr.Cap != tt.want || !errors.Is(err, modelrouter.ErrAskQuestionSpent) {
				t.Errorf("Take = %v, want the cap %s, which is ErrAskQuestionSpent", err, tt.want)
			}
		})
	}
}

func TestAskTicketLetsTheLastRoundAnswerWithoutTools(t *testing.T) {
	t.Parallel()
	issued := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	tk := ticketAt(issued)
	tk.ModelCalls, tk.ToolRounds, tk.ToolCalls = 5, 5, 12
	if _, err := tk.Take(issued, "s", false, 0); err != nil {
		t.Errorf("a call without tools after the tool rounds and tool calls were used = %v, want allowed", err)
	}
}
