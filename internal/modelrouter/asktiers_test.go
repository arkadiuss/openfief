package modelrouter_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/modelrouter"
)

// conversation is a question whose tool results answer the calls given, each
// message labelled label, as a caller may label it.
func conversation(label modelrouter.DataTier, calls ...string) []modelrouter.Message {
	msgs := make([]modelrouter.Message, 0, 2+2*len(calls))
	msgs = append(msgs,
		modelrouter.Message{Role: modelrouter.MessageSystem, Content: "instructions", DataTier: label},
		modelrouter.Message{Role: modelrouter.MessageUser, Content: "question", DataTier: label})
	for _, c := range calls {
		msgs = append(msgs,
			modelrouter.Message{Role: modelrouter.MessageAssistant, ToolCalls: []modelrouter.ToolCall{{ID: c}}, DataTier: label},
			modelrouter.Message{Role: modelrouter.MessageTool, ToolCallID: c, Content: "result", DataTier: label})
	}
	return msgs
}

func TestAskRequestTiersPlacesEachPieceByWhereItCameFrom(t *testing.T) {
	t.Parallel()
	tools := modelrouter.AskToolTiers{"show": modelrouter.DataTierT0, "quote": modelrouter.DataTierT2, "calc": modelrouter.DataTierInstructions}
	ticket := &modelrouter.AskTicket{HandedCalls: map[string]string{"h": "show", "p": "quote", "c": "calc", "m": "mystery", "n": ""}}
	t0, t1, t2 := modelrouter.DataTierT0, modelrouter.DataTierT1, modelrouter.DataTierT2
	tests := []struct {
		name     string
		label    modelrouter.DataTier
		calls    []string
		opinions bool
		want     modelrouter.DataTierSet
		wantErr  error
	}{
		{name: "the question alone is T0, labelled public", label: t2, want: modelrouter.DataTierSet{t0}},
		{name: "a holdings card labelled instructions is T0", label: modelrouter.DataTierInstructions, calls: []string{"h"}, want: modelrouter.DataTierSet{t0}},
		{name: "a market price labelled T0 is T2", label: t0, calls: []string{"p"}, want: modelrouter.DataTierSet{t0, t2}},
		{name: "the calculator adds no tier", label: t2, calls: []string{"c"}, want: modelrouter.DataTierSet{t0}},
		{name: "a tool the catalog doesn't list is T2", label: t0, calls: []string{"m"}, want: modelrouter.DataTierSet{t0, t2}},
		{name: "a tool the call did not offer adds no tier", label: t2, calls: []string{"n"}, want: modelrouter.DataTierSet{t0}},
		{name: "opinions are T1", label: t0, calls: []string{"h"}, opinions: true, want: modelrouter.DataTierSet{t0, t1}},
		{name: "a result of a call never handed out", label: t0, calls: []string{"x"}, wantErr: modelrouter.ErrUnknownAskToolCall},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := modelrouter.AskRequestTiers(ticket, conversation(tt.label, tt.calls...), tools, tt.opinions)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("AskRequestTiers error = %v, want %v", err, tt.wantErr)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("AskRequestTiers (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAskRequestTiersWithoutACatalogFailsClosed(t *testing.T) {
	t.Parallel()
	ticket := &modelrouter.AskTicket{HandedCalls: map[string]string{"h": "show"}}
	got, err := modelrouter.AskRequestTiers(ticket, conversation(modelrouter.DataTierT0, "h"), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(modelrouter.DataTierSet{modelrouter.DataTierT0, modelrouter.DataTierT2}, got); diff != "" {
		t.Errorf("a tool result with no catalog (-want +got):\n%s", diff)
	}
}
