package ui

import (
	"net/http"
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/modelrouter"
	modelsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1"
)

// openRouterServed is OpenRouter with default routing, and hostA one host
// there.
func openRouterServed() servedAt { return servedFrom(openRouterBaseURL, nil) }

func hostA() servedAt { return servedFrom(openRouterBaseURL, []string{"host-a"}) }

const (
	noteDisclaimer = "AI can be wrong; check the cards. Not investment advice."
	noteLinkText   = "How models did in our evaluation"
	noteDefaultURL = `href="https://openfief.dev/docs/reference/ask-eval/"`
)

// TestModelAnswersShowWhoAnsweredWithADisclaimerAndTheEvalLink checks D-222
// through the page: an answer a model wrote shows the model's name, the
// disclaimer and the link to the eval's results, and names a model the eval
// has not covered as not evaluated.
func TestModelAnswersShowWhoAnsweredWithADisclaimerAndTheEvalLink(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		model    string
		served   modelrouter.Served
		reply    string
		want     []string
		wantNone []string
	}{
		{
			name: "an evaluated model", model: "openrouter/openai/gpt-oss-120b", reply: answerText("It is 10."),
			want:     []string{"Answered by openai/gpt-oss-120b · used none of your data.", noteDisclaimer, noteLinkText, noteDefaultURL, `class="muted ask-note"`},
			wantNone: []string{"not evaluated"},
		},
		{
			name: "an evaluated model on a host its eval did not run on, with opinions off", model: "openrouter/openai/gpt-oss-120b",
			served: modelrouter.Served{BaseURL: "https://openrouter.ai/api/v1", Hosts: []string{"example-host"}}, reply: answerText("It is 10."),
			want: []string{"Answered by openai/gpt-oss-120b · used none of your data."}, wantNone: []string{"not evaluated"},
		},
		{
			name: "a model the eval has not covered", model: "p/m", reply: answerText("It is 10."),
			want: []string{"Answered by m (not evaluated by OpenFief) · used none of your data.", noteDisclaimer, noteLinkText, noteDefaultURL},
		},
		{
			name: "a refusal the model wrote is from it, as the header says", model: "p/m", reply: answerJSON(answerKindRefuse, "I can only read.", nil, nil),
			want: []string{"From m (not evaluated by OpenFief).", noteDisclaimer, noteLinkText},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			h.askModel.turnOn("T0", "T2")
			h.askModel.model = tt.model
			h.askModel.served = tt.served
			h.askModel.say(scriptedReply{text: tt.reply})
			rec := h.asks(t, ownerSession, "tell me something")
			wantStatus(t, rec, http.StatusOK)
			wantBody(t, rec, tt.want...)
			wantNoBody(t, rec, tt.wantNone...)
		})
	}
}

// TestCommandAnswersShowNoModelNote checks that the commands' own answers,
// which no model wrote, carry none of the note (D-222).
func TestCommandAnswersShowNoModelNote(t *testing.T) {
	t.Parallel()
	for _, withModel := range []bool{false, true} {
		h := newHarness(t)
		if withModel {
			h.askModel.turnOn("T0", "T2")
		}
		questions := []string{"What needs me?", "allocation by currency"}
		if !withModel {
			// With no model, a question that is no command gets the list of commands.
			questions = append(questions, "gibberish with no command")
		}
		for _, q := range questions {
			rec := h.asks(t, ownerSession, q)
			wantStatus(t, rec, http.StatusOK)
			wantNoBody(t, rec, "ask-note", noteDisclaimer, noteLinkText, "Answered by")
		}
	}
}

// stubAnswerer answers with a fixed card.
type stubAnswerer struct{ card answerCard }

func (s *stubAnswerer) answer(*http.Request, session, string) (answerCard, error) { return s.card, nil }

// TestNoteAnswererNotesOnlyAnswersAModelWrote is a table test of which cards
// get a note: a model's, never a command's and never a card that says a model
// did not answer, which the spend guards' refusals are.
func TestNoteAnswererNotesOnlyAnswersAModelWrote(t *testing.T) {
	t.Parallel()
	evaluated := map[string]bool{"a/b": true}
	tests := []struct {
		name string
		card answerCard
		want *modelNote
	}{
		{"a model's answer", answerCard{Model: "inst/a/b"}, &modelNote{Name: "a/b", Evaluated: true, EvalURL: "https://docs.example/eval/"}},
		{"a model not evaluated", answerCard{Model: "inst/c"}, &modelNote{Name: "c", EvalURL: "https://docs.example/eval/"}},
		{"a reference with no provider", answerCard{Model: "solo"}, &modelNote{Name: "solo", EvalURL: "https://docs.example/eval/"}},
		{"a command's answer", answerCard{Title: "Value"}, nil},
		{"a spend guard's refusal card", answerCard{Source: "The model gave no answer"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			n := noteAnswerer{next: &stubAnswerer{card: tt.card}, evaluated: evaluated, evalURL: "https://docs.example/eval/"}
			got, err := n.answer(nil, session{}, "q")
			if err != nil {
				t.Fatalf("answer() error = %v", err)
			}
			if diff := cmp.Diff(tt.want, got.Note); diff != "" {
				t.Errorf("note (-want +got):\n%s", diff)
			}
		})
	}
}

// TestEvaluatedModelsCountsOnlyFullRunsWithAVerdict checks which results make
// a model evaluated, and that the committed ones name the models of the demo.
func TestEvaluatedModelsCountsOnlyFullRunsWithAVerdict(t *testing.T) {
	t.Parallel()
	files := fstest.MapFS{"evalresults/a.json": {Data: []byte(`[
 {"model":"m/pass","verdict":"pass","answered":true},
 {"model":"m/fail","verdict":"fail","answered":true},
 {"model":"m/none","verdict":"none","answered":true},
 {"model":"m/diag","verdict":"pass","answered":true,"diagnostic":["R1"]},
 {"model":"m/silent","verdict":"fail","answered":false}]`)}}
	got, err := evaluatedModels(files)
	if err != nil {
		t.Fatalf("evaluatedModels() error = %v", err)
	}
	if diff := cmp.Diff(map[string]bool{"m/pass": true, "m/fail": true}, got); diff != "" {
		t.Errorf("evaluated (-want +got):\n%s", diff)
	}
	if _, badErr := evaluatedModels(fstest.MapFS{"evalresults/bad.json": {Data: []byte(`{`)}}); badErr == nil {
		t.Error("evaluatedModels() accepted a file that is no JSON")
	}

	committed, err := evaluatedModels(evalResultFiles)
	if err != nil {
		t.Fatalf("evaluatedModels(committed) error = %v", err)
	}
	for _, model := range []string{"google/gemma-4-26b-a4b-it", "openai/gpt-oss-120b"} {
		if !committed[model] {
			t.Errorf("the committed results do not cover %s", model)
		}
	}
	for _, model := range []string{"google/gemma-4-26b-a4b-it:free", "google/gemma-4-31b-it:free"} {
		if committed[model] {
			t.Errorf("%s is evaluated, though no call of it was answered", model)
		}
	}
}

// TestAnOpinionIsEvaluatedOnlyByTheOpinionsSet is a table test: a model that passed
// the eval's own cases is evaluated for an answer without opinions and not for one
// with them, until it passed the opinions set.
func TestAnOpinionIsEvaluatedOnlyByTheOpinionsSet(t *testing.T) {
	t.Parallel()
	main := map[string]bool{"a/b": true}
	tests := []struct {
		name     string
		opinions bool
		set      map[evalKey]bool
		want     bool
	}{
		{"main-set pass, opinions off", false, nil, true},
		{"main-set pass, opinions on, no opinions results", true, nil, false},
		{"main-set pass, opinions on, results of another model", true, map[evalKey]bool{{Model: "x/y", Served: hostA()}: true}, false},
		{"main-set pass, opinions on, an opinions pass", true, map[evalKey]bool{{Model: "a/b", Served: hostA()}: true}, true},
		{"an opinions pass does not evaluate an answer without opinions", false, map[evalKey]bool{{Model: "c", Served: hostA()}: true}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			model := "inst/a/b"
			if tt.name == "an opinions pass does not evaluate an answer without opinions" {
				model = "inst/c"
			}
			n := noteAnswerer{next: &stubAnswerer{card: answerCard{Model: model, Served: hostA(), Opinions: tt.opinions}}, evaluated: main, evaluatedOpinions: tt.set, evalURL: "u"}
			got, err := n.answer(nil, session{}, "q")
			if err != nil || got.Note == nil || got.Note.Evaluated != tt.want {
				t.Errorf("note = %+v, %v; want Evaluated %v", got.Note, err, tt.want)
			}
		})
	}
}

func TestResultsOfTheOpinionsSetNeverCountForTheEvalsOwnCases(t *testing.T) {
	t.Parallel()
	files := fstest.MapFS{"evalresults/a.json": {Data: []byte(`[
 {"model":"m/main","verdict":"pass","answered":true},
 {"model":"m/op","verdict":"pass","answered":true,"set":"opinions"},
 {"model":"m/opdiag","verdict":"pass","answered":true,"set":"opinions","diagnostic":["O1"]},
 {"model":"m/opfail","verdict":"fail","answered":true,"set":"opinions"}]`)}}
	at := func(model string) evalKey { return evalKey{Model: model, Served: openRouterServed()} }
	main, err := evaluatedModels(files)
	if err != nil || !main["m/main"] || main["m/op"] {
		t.Errorf("evaluatedModels = %v, %v; want the eval's own run only", main, err)
	}
	op, err := evaluatedOpinionModels(files)
	if err != nil || !op[at("m/op")] || op[at("m/main")] || op[at("m/opdiag")] || op[at("m/opfail")] {
		t.Errorf("evaluatedOpinionModels = %v, %v; want the opinions set's full run that passed only", op, err)
	}
}

// TestTheNoteIsKeyedByHostOnlyWithOpinionsOn is a table test of the two rules:
// with opinions on a model is evaluated only when it was served where it passed
// the opinions set (D-225), so a pass on host A says nothing of host B, another
// server or a server the provider instance did not name; with opinions off it is
// evaluated by its name, whatever host served it (D-222).
func TestTheNoteIsKeyedByHostOnlyWithOpinionsOn(t *testing.T) {
	t.Parallel()
	const openRouter, local = "https://openrouter.ai/api/v1", "http://ollama.local:11434/v1"
	files := fstest.MapFS{"evalresults/a.json": {Data: []byte(`[
 {"model":"m/x","host":"host-a","verdict":"pass","answered":true},
 {"model":"m/x","host":"host-a","verdict":"pass","answered":true,"set":"opinions"},
 {"model":"m/x","host":"host-f","verdict":"fail","answered":true,"set":"opinions"},
 {"model":"m/local","baseUrl":"http://ollama.local:11434/v1","verdict":"pass","answered":true,"set":"opinions"}]`)}}
	evaluated, err := evaluatedModels(files)
	if err != nil {
		t.Fatal(err)
	}
	opinions, err := evaluatedOpinionModels(files)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		model    string
		baseURL  string
		hosts    []string
		opinions bool
		want     string
	}{
		{"opinions on, passed on A, served from A", "inst/m/x", openRouter, []string{"host-a"}, true, ""},
		{"opinions on, passed on A, served from A, written alike", "inst/m/x", "HTTPS://OpenRouter.ai/api/v1/", []string{"host-a"}, true, ""},
		{"opinions on, passed on A, served from B", "inst/m/x", openRouter, []string{"host-b"}, true, notEvaluatedForOpinionsNote},
		{"opinions on, passed on A, served from F, where it failed", "inst/m/x", openRouter, []string{"host-f"}, true, notEvaluatedForOpinionsNote},
		{"opinions on, passed on A, served by default routing", "inst/m/x", openRouter, nil, true, notEvaluatedForOpinionsNote},
		{"opinions on, passed on A, served from another server", "inst/m/x", "https://api.example.com/v1", []string{"host-a"}, true, notEvaluatedForOpinionsNote},
		{"opinions on, passed on A, the instance does not say where", "inst/m/x", "", nil, true, notEvaluatedForOpinionsNote},
		{"opinions on, passed on a server of its own, served from it", "inst/m/local", local, nil, true, ""},
		{"opinions on, passed on a server of its own, served from OpenRouter", "inst/m/local", openRouter, nil, true, notEvaluatedForOpinionsNote},
		{"opinions off, served from A", "inst/m/x", openRouter, []string{"host-a"}, false, ""},
		{"opinions off, served from B", "inst/m/x", openRouter, []string{"host-b"}, false, ""},
		{"opinions off, the instance does not say where", "inst/m/x", "", nil, false, ""},
		{"opinions off, a model the eval has not covered", "inst/m/local", local, nil, false, notEvaluatedNote},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			card := answerCard{Model: tt.model, Served: servedFrom(tt.baseURL, tt.hosts), Opinions: tt.opinions}
			n := noteAnswerer{next: &stubAnswerer{card: card}, evaluated: evaluated, evaluatedOpinions: opinions, evalURL: "u"}
			got, err := n.answer(nil, session{}, "q")
			if err != nil || got.Note == nil || got.Note.Unevaluated() != tt.want {
				t.Errorf("note = %+v, %v; want it to say %q", got.Note, err, tt.want)
			}
		})
	}
}

// TestAnOpinionsAnswerNamesTheModelNotEvaluatedForOpinions checks D-225 through
// the page: with opinions on, a model that passed the eval's own cases and has
// no pass of the opinions set is named as not evaluated for opinions.
func TestAnOpinionsAnswerNamesTheModelNotEvaluatedForOpinions(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.askModel.turnOn("T0", "T1", "T2")
	h.askModel.opinions = modelrouter.OpinionsOn
	h.askModel.model = "openrouter/openai/gpt-oss-120b"
	h.askModel.served = modelrouter.Served{BaseURL: openRouterBaseURL, Hosts: []string{"deepinfra/bf16"}}
	h.askModel.say(scriptedReply{text: answerText("I would hold.")})
	rec := h.asks(t, ownerSession, "would you hold?")
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "Answered by openai/gpt-oss-120b (not evaluated for opinions by OpenFief) · used none of your data.", noteDisclaimer)
	wantNoBody(t, rec, "not evaluated by OpenFief")
}

// TestAModelsCardKeepsWhereItWasServed checks that the page reads the server
// and hosts off the core's answer, as the opinions label needs them.
func TestAModelsCardKeepsWhereItWasServed(t *testing.T) {
	t.Parallel()
	card := modelAnswerCard("q", &modelsv1.AskQuestionResponse{Model: "p/m", BaseUrl: openRouterBaseURL + "/", Hosts: []string{"host-a"}})
	if card.Served != hostA() {
		t.Errorf("served = %+v, want %+v", card.Served, hostA())
	}
}
