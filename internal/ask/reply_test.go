package ask

import (
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// answerJSON is the structured answer a model writes, as JSON text. A model may
// still write suggestions, which the box ignores (D-194).
func answerJSON(kind Kind, text string, cards, suggestions, candidates []string) string {
	list := func(in []string) []string { return append([]string{}, in...) }
	return asJSON(map[string]any{"kind": kind, "text": text, "cards": list(cards), "suggestions": list(suggestions), "candidates": list(candidates)})
}

// answerText is the structured answer of kind answer that rests on the cards.
func answerText(text string, cards ...string) string {
	return answerJSON(KindAnswer, text, cards, nil, nil)
}

// opinionsJSON is the structured answer a model writes with opinions on.
func opinionsJSON(kind Kind, text string, cards []string, t *Thesis) string {
	if t == nil {
		t = &Thesis{}
	}
	return asJSON(map[string]any{"kind": kind, "text": text, "cards": append([]string{}, cards...), "candidates": []string{}, "thesis": t})
}

func asJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "not JSON: " + err.Error()
	}
	return string(b)
}

func TestParseReply(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		content string
		cards   int
		want    Reply
		err     error
	}{
		{
			name: "an answer", content: answerText("It is 10.", "c1"), cards: 1,
			want: Reply{Kind: "answer", Text: "It is 10.", Cards: []string{"c1"}, Candidates: []string{}},
		},
		{name: "the text is trimmed", content: answerText("  It is 10.  "), want: Reply{Kind: "answer", Text: "It is 10.", Cards: []string{}, Candidates: []string{}}},
		{
			name: "a refusal's suggestions are ignored", content: answerJSON("refuse", "No.", nil, []string{"What needs me?", "Allocation by currency", "Show bonds"}, nil),
			want: Reply{Kind: "refuse", Text: "No.", Cards: []string{}, Candidates: []string{}},
		},
		{
			name: "a clarifying answer with its choices", content: answerJSON("clarify", "Which?", nil, nil, []string{"Demo World ETF", "Demo Emerging Markets ETF"}), cards: 1,
			want: Reply{Kind: "clarify", Text: "Which?", Cards: []string{}, Candidates: []string{"Demo World ETF", "Demo Emerging Markets ETF"}},
		},
		// A slip in suggestions never fails a reply: the box ignores them.
		{name: "suggestions that are no commands", content: answerJSON("refuse", "No.", nil, []string{"Write me a poem", "buy more bonds"}, nil), want: Reply{Kind: "refuse", Text: "No.", Cards: []string{}, Candidates: []string{}}},
		{name: "too many suggestions", content: answerJSON("refuse", "No.", nil, slices.Repeat([]string{"What needs me?"}, 20), nil), want: Reply{Kind: "refuse", Text: "No.", Cards: []string{}, Candidates: []string{}}},
		{name: "suggestions of the wrong type", content: `{"kind":"refuse","text":"No.","cards":[],"suggestions":"What needs me?","candidates":[]}`, want: Reply{Kind: "refuse", Text: "No.", Cards: []string{}, Candidates: []string{}}},
		{name: "suggestions that are an object", content: `{"kind":"refuse","text":"No.","cards":[],"suggestions":{"a":1},"candidates":[]}`, want: Reply{Kind: "refuse", Text: "No.", Cards: []string{}, Candidates: []string{}}},
		{name: "no suggestions member", content: `{"kind":"refuse","text":"No.","cards":[],"candidates":[]}`, want: Reply{Kind: "refuse", Text: "No.", Cards: []string{}, Candidates: []string{}}},
		{name: "null lists are empty", content: `{"kind":"answer","text":"x","cards":null,"suggestions":null,"candidates":null}`, want: Reply{Kind: "answer", Text: "x"}},
		// What is not an answer.
		{name: "not JSON", content: "It is 10.", err: errAnswerNotJSON},
		{name: "empty", content: "", err: errAnswerNotJSON},
		{name: "a JSON array", content: `["a"]`, err: errAnswerNotJSON},
		{name: "a field the schema lacks", content: `{"kind":"answer","text":"x","cards":[],"suggestions":[],"candidates":[],"extra":1}`, err: errAnswerNotJSON},
		{name: "a field of the wrong type", content: `{"kind":"answer","text":"x","cards":"c1","suggestions":[],"candidates":[]}`, err: errAnswerNotJSON},
		{name: "text after the object", content: answerText("x") + ` {"kind":"answer"}`, err: errAnswerNotJSON},
		{name: "a code fence", content: "```json\n" + answerText("x") + "\n```", err: errAnswerNotJSON},
		{name: "an unknown kind", content: answerJSON("maybe", "x", nil, nil, nil), err: errAnswerKind},
		{name: "no kind", content: `{"text":"x","cards":[],"suggestions":[],"candidates":[]}`, err: errAnswerKind},
		{name: "empty text", content: answerText("   "), err: errAnswerNoText},
		{name: "a card that was not read", content: answerText("x", "c2"), cards: 1, err: errAnswerUnknownCard},
		{name: "a card when none was read", content: answerText("x", "c1"), err: errAnswerUnknownCard},
		{name: "c0", content: answerText("x", "c0"), cards: 3, err: errAnswerUnknownCard},
		{name: "c01", content: answerText("x", "c01"), cards: 3, err: errAnswerUnknownCard},
		{name: "a capital C", content: answerText("x", "C1"), cards: 3, err: errAnswerUnknownCard},
		{name: "a card's title instead of its id", content: answerText("x", "By currency"), cards: 3, err: errAnswerUnknownCard},
		{name: "a clarifying answer with no choices", content: answerJSON("clarify", "Which?", nil, nil, nil), err: errAnswerNoChoices},
		{name: "an empty choice", content: answerJSON("clarify", "Which?", nil, nil, []string{"a", " "}), err: errAnswerNoChoices},
		{name: "a choice that is a paragraph", content: answerJSON("clarify", "Which?", nil, nil, []string{strings.Repeat("a", maxCandidateRunes+1)}), err: errAnswerNoChoices},
		{name: "too many choices", content: answerJSON("clarify", "Which?", nil, nil, slices.Repeat([]string{"a"}, maxAnswerCandidates+1)), err: errAnswerTooMany},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			read := make([]Card, tt.cards)
			for i := range read {
				read[i] = Card{Title: "Search", Rows: []Row{{Label: "Demo World ETF"}, {Label: "Demo Emerging Markets ETF"}}}
			}
			got, err := ParseReply(tt.content, read, false)
			if !errors.Is(err, tt.err) {
				t.Fatalf("error = %v, want %v", err, tt.err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("answer (-want +got):\n%s", diff)
			}
		})
	}
}

// jsonFieldsOf returns the JSON names of the fields of a struct type but the one
// named but: the thesis is a member of the answer with opinions on only (D-225),
// whose schema has it.
func jsonFieldsOf(typ reflect.Type, but string) []string {
	var out []string
	for field := range typ.Fields() {
		if name, _, _ := strings.Cut(field.Tag.Get("json"), ","); name != but {
			out = append(out, name)
		}
	}
	return out
}

// TestTheAnswerSchemaIsTheStructsFields keeps the one definition one: the JSON
// Schema names exactly the fields of the answer's struct, all required, nothing
// else allowed, with the kinds the page knows.
func TestTheAnswerSchemaIsTheStructsFields(t *testing.T) {
	t.Parallel()
	var schema struct {
		Type       string                     `json:"type"`
		Properties map[string]json.RawMessage `json:"properties"`
		Required   []string                   `json:"required"`
		Extra      bool                       `json:"additionalProperties"`
	}
	if err := json.Unmarshal([]byte(Schema(false)), &schema); err != nil {
		t.Fatalf("the schema is not JSON: %v", err)
	}
	fields := jsonFieldsOf(reflect.TypeFor[Reply](), answerThesisMember)
	named := make([]string, 0, len(schema.Properties))
	for name := range schema.Properties {
		named = append(named, name)
	}
	slices.Sort(fields)
	slices.Sort(named)
	slices.Sort(schema.Required)
	if diff := cmp.Diff(fields, named); diff != "" {
		t.Errorf("fields against schema properties (-struct +schema):\n%s", diff)
	}
	if diff := cmp.Diff(fields, schema.Required); diff != "" {
		t.Errorf("fields against required (-struct +schema):\n%s", diff)
	}
	if schema.Type != "object" || schema.Extra {
		t.Errorf("schema = %+v, want an object that allows no other field", schema)
	}
	var kind struct {
		Enum []Kind `json:"enum"`
	}
	if err := json.Unmarshal(schema.Properties["kind"], &kind); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]Kind{KindAnswer, KindClarify, KindRefuse}, kind.Enum); diff != "" {
		t.Errorf("kinds (-want +got):\n%s", diff)
	}
}

func TestCardIDsRoundTrip(t *testing.T) {
	t.Parallel()
	for n := 1; n <= 12; n++ {
		if got, ok := CardNumber("c" + strconv.Itoa(n)); !ok || got != n {
			t.Errorf("CardNumber(answer.CardID(%d)) = %d, %v", n, got, ok)
		}
	}
	for _, bad := range []string{"", "c", "c0", "c-1", "c1x", "x1", "c1000", "C1", " c1"} {
		if _, ok := CardNumber(bad); ok {
			t.Errorf("CardNumber(%q) is an id", bad)
		}
	}
}

func TestThePromptSaysWhatEachFieldIsFor(t *testing.T) {
	t.Parallel()
	prompt := SystemPrompt(mustDate(t, "2026-03-31"), false)
	for _, want := range []string{
		"JSON object", "kind, text, cards and candidates", `"answer"`, `"clarify"`, `"refuse"`,
		"never guess", "candidates", "the box adds the commands", "advice",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the prompt lacks %q", want)
		}
	}
}

// schemaMatches fails t unless the object schema raw names, and requires, exactly
// the JSON fields of typ.
func schemaMatches(t *testing.T, name string, raw json.RawMessage, typ reflect.Type) {
	t.Helper()
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
		Required   []string                   `json:"required"`
		Extra      bool                       `json:"additionalProperties"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("the %s schema is not JSON: %v", name, err)
	}
	fields := jsonFieldsOf(typ, "")
	named := slices.Collect(maps.Keys(schema.Properties))
	slices.Sort(fields)
	slices.Sort(named)
	slices.Sort(schema.Required)
	if diff := cmp.Diff(fields, named); diff != "" {
		t.Errorf("%s fields against properties (-struct +schema):\n%s", name, diff)
	}
	if diff := cmp.Diff(fields, schema.Required); diff != "" {
		t.Errorf("%s fields against required (-struct +schema):\n%s", name, diff)
	}
	if schema.Extra {
		t.Errorf("the %s schema allows other fields", name)
	}
}

func TestOpinionsSchemaIsTheStructsFields(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage(Schema(true))
	schemaMatches(t, "answer", raw, reflect.TypeFor[Reply]())
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	schemaMatches(t, "thesis", schema.Properties["thesis"], reflect.TypeFor[Thesis]())
}

func TestTheThesisSchemaHasNoFieldForALeaseSizeAndIsSmall(t *testing.T) {
	t.Parallel()
	fields := jsonFieldsOf(reflect.TypeFor[Thesis](), "")
	for _, banned := range []string{"lease", "amount", "size", "budget", "order", "weight"} {
		if slices.ContainsFunc(fields, func(f string) bool { return strings.Contains(f, banned) }) {
			t.Errorf("the thesis has a field naming %q: it has no lease size or amount", banned)
		}
	}
	const smallSchema = 4096 // a small structured-output schema, which every provider takes
	if len(opinionsSchemaJSON) > smallSchema {
		t.Errorf("the opinions schema is %d bytes, over %d", len(opinionsSchemaJSON), smallSchema)
	}
	if Schema(false) != answerSchemaJSON {
		t.Error("the schema with opinions off is not the plain one")
	}
}

func mustDate(t *testing.T, s string) kernel.Date {
	t.Helper()
	d, err := kernel.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}
