package modelrouter_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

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
	tk.Settle(call, 3, 120)
	if tk.ToolCalls != 3 || tk.OutputTokens != 120 || tk.ModelCalls != 1 || tk.ToolRounds != 1 {
		t.Errorf("after one answer: %+v, want 1 call, 1 tool round, 3 tool calls and 120 tokens", tk)
	}
	next, err := tk.Take(issued, "s", false, 800)
	if err != nil || next.MaxOutputTokens != 680 {
		t.Errorf("next call's limit = %d, %v; want the 680 left", next.MaxOutputTokens, err)
	}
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
			if tk != before {
				t.Errorf("a refused call changed the ticket to %+v", tk)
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

func TestAskTiersAreTheCoresWhateverTheLabels(t *testing.T) {
	t.Parallel()
	if diff := cmp.Diff(modelrouter.DataTierSet{modelrouter.DataTierT0, modelrouter.DataTierT2}, modelrouter.AskTiers(false)); diff != "" {
		t.Errorf("AskTiers(false) (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(modelrouter.DataTierSet{modelrouter.DataTierT0, modelrouter.DataTierT1, modelrouter.DataTierT2}, modelrouter.AskTiers(true)); diff != "" {
		t.Errorf("AskTiers(true) (-want +got):\n%s", diff)
	}
}
