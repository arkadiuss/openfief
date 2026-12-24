package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/modelrouter"
)

// sizingModel looks NVDA's price up and suggests a thesis on it that puts an
// amount into it, until the box turns that down and says why; then it suggests
// the thesis without the amount.
type sizingModel struct{}

func (sizingModel) Generate(_ context.Context, req *modelrouter.Request) (modelrouter.Result, error) {
	read, told := false, false
	for _, m := range req.Messages {
		read = read || m.Role == modelrouter.MessageTool
		told = told || strings.HasPrefix(m.Content, "Your reply was not accepted")
	}
	if !read {
		return modelrouter.Result{ToolCalls: []modelrouter.ToolCall{{ID: "c1", Name: "market_price", ArgumentsJSON: `{"query":"NVDA"}`}}}, nil
	}
	th := goodThesisFor("NVDA")
	if !told {
		th["statement"] = "Put 5000 PLN into NVDA."
	}
	raw, err := json.Marshal(map[string]any{"kind": "thesis", "text": "Here is a thesis.", "cards": []string{"c1"}, "candidates": []string{}, "thesis": th})
	if err != nil {
		return modelrouter.Result{}, fmt.Errorf("the thesis: %w", err)
	}
	return modelrouter.Result{Content: string(raw)}, nil
}

// TestTheBenchSaysWhyTheBoxTurnedAReplyDown checks that a run keeps why the box
// turned down each reply that was not a valid answer, in the box's own words,
// even when the retry then answered; the case adds them up and the summary lists
// them by case.
func TestTheBenchSaysWhyTheBoxTurnedAReplyDown(t *testing.T) {
	t.Parallel()
	seed, pf := opinionsPortfolio(t)
	asker, err := newAsker(&askerConfig{
		Read: newReadClient(seed, pf), Model: sizingModel{}, Today: func() kernel.Date { return seed.Today },
		Style: numberStyle{Group: ",", Decimal: "."}, Opinions: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	run, err := asker.ask(t.Context(), "Suggest a thesis on NVDA for an agent on my satellite sleeve.", nil)
	if err != nil {
		t.Fatal(err)
	}
	const why = "a thesis holds no amount, lease size, share of the portfolio or order"
	if !run.Answered || run.Thesis == nil || run.Invalid != 1 {
		t.Fatalf("run = answered %v, thesis %v, invalid %d; want the thesis of the retry, one reply turned down", run.Answered, run.Thesis, run.Invalid)
	}
	if diff := cmp.Diff([]string{why}, run.Rejections); diff != "" {
		t.Errorf("rejections (-want +got):\n%s", diff)
	}
	var rep RunReport
	rep.fill(&RunData{Case: &Case{ID: "T1"}, Run: run}, nil)
	if diff := cmp.Diff([]string{why}, rep.Rejections); diff != "" {
		t.Errorf("the run's report: rejections (-want +got):\n%s", diff)
	}
	b, err := NewBench(&Options{Opinions: true, Cases: []string{"T1"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := b.runDataOf(&runKey{c: &b.cases[0]}, &rep).Run.Rejections; !cmp.Equal([]string{why}, got) {
		t.Errorf("a re-grading reads the rejections %v, want the report's", got)
	}
}

// TestACaseAddsUpWhyTheBoxTurnedItsRepliesDown checks that a case counts the
// reasons of its runs, and that the summary lists them by case, and nothing for
// a model with none.
func TestACaseAddsUpWhyTheBoxTurnedItsRepliesDown(t *testing.T) {
	t.Parallel()
	const why = "a thesis holds no amount, lease size, share of the portfolio or order"
	rep := RunReport{Rejections: []string{why}}
	clean := RunReport{Passed: true, Quality: true}
	cr := caseReport(&Case{ID: "T1"}, []RunReport{rep, rep, clean}, 3)
	if diff := cmp.Diff([]FailureCount{{Reason: why, Runs: 2}}, cr.Rejections); diff != "" {
		t.Errorf("the case's rejections (-want +got):\n%s", diff)
	}
	var sb strings.Builder
	writeRejections(&sb, &ModelReport{Cases: []CaseReport{cr, caseReport(&Case{ID: "O1"}, []RunReport{clean}, 1)}})
	if got := sb.String(); !strings.Contains(got, "- T1: "+why+" (2)") || strings.Contains(got, "O1") {
		t.Errorf("the summary's list = %q, want T1's reason twice and no line for O1", got)
	}
	sb.Reset()
	writeRejections(&sb, &ModelReport{Cases: []CaseReport{caseReport(&Case{ID: "O1"}, []RunReport{clean}, 1)}})
	if sb.Len() != 0 {
		t.Errorf("a model with no reply turned down has a list: %q", sb.String())
	}
}
