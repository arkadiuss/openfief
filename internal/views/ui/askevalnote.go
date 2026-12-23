package ui

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// defaultAskEvalURL is the docs page that reports how models did in the Ask
// box's eval (D-222), on the public docs site, where the site publishes the
// docs of main. Config.AskEvalURL overrides it, for a deployment that serves
// its own docs.
const defaultAskEvalURL = "https://openfief.dev/docs/reference/ask-eval/"

// evalResultFiles are the trimmed results of the Ask box bench's runs, the
// files docgen renders that page from, so the box's "not evaluated" note and
// the page cannot disagree.
//
//go:embed evalresults/*.json
var evalResultFiles embed.FS

// modelNote is what a model's answer says under it (D-222): which model
// answered, that it can be wrong, and where to read how it did in the eval.
type modelNote struct {
	// Name is the model's id at its provider, such as "openai/gpt-oss-120b":
	// the entry of the model settings that answered, without the provider
	// instance.
	Name string
	// Evaluated is false for a model no full run of the eval has covered, and
	// for an answer given with opinions on, for a model that has not passed the
	// opinions set on the host that served it (D-225).
	Evaluated bool
	// EvalURL is the page that reports the eval's results.
	EvalURL string
	// Opinions is true for an answer given with opinions on (D-225): the note
	// then says what an opinion is.
	Opinions bool
}

// Unevaluated is what the note says after the name of a model that is not
// evaluated, and "" for one that is: with opinions on it says for what (D-225),
// since the model may have passed the eval's own cases.
func (n *modelNote) Unevaluated() string {
	switch {
	case n.Evaluated:
		return ""
	case n.Opinions:
		return notEvaluatedForOpinionsNote
	}
	return notEvaluatedNote
}

// Advice is the sentence the note says about advice: every model answer says it
// is not investment advice, and with opinions on, that it is an AI's opinion
// from the cards and public prices, and that it never acts (D-225).
func (n *modelNote) Advice() string {
	if n.Opinions {
		return opinionsNotAdviceNote
	}
	return notAdviceNote
}

// evalResultRow is the part of a result file the note reads.
type evalResultRow struct {
	Model string `json:"model"`
	// Host is the OpenRouter hosts the run pinned the model to, their slugs
	// joined by commas, empty for default routing; BaseURL the server the bench
	// called, empty for OpenRouter's (every run before the field existed).
	Host       string   `json:"host"`
	BaseURL    string   `json:"baseUrl"`
	Verdict    string   `json:"verdict"`
	Answered   bool     `json:"answered"`
	Diagnostic []string `json:"diagnostic"`
	// Set names the set of cases the run asked when it is not the eval's own:
	// "opinions" for the opinions set (D-225, D-229); empty for the eval's.
	Set string `json:"set"`
}

// opinionsResultSet is the Set of a result of the opinions set.
const opinionsResultSet = "opinions"

// passVerdict is the Verdict of a run that passed its set.
const passVerdict = "pass"

// openRouterBaseURL is the server of a result that names none: the bench
// called OpenRouter unless -base-url said otherwise.
const openRouterBaseURL = "https://openrouter.ai/api/v1"

// servedAt is where a model was served: the base URL of the server its
// provider instance called, as scheme, host and path, and the OpenRouter hosts
// it was pinned to, their slugs joined by commas as a result file has them;
// empty for default routing. The zero value is a server that is not known,
// which no eval covers.
type servedAt struct {
	BaseURL string
	Hosts   string
}

// servedFrom normalizes what a provider instance said of where it served a
// model: a base URL with its scheme and host in lower case and no trailing
// slash, credentials, query or fragment, and its hosts in order. A base URL
// that does not parse, or names no host, is not known.
func servedFrom(baseURL string, hosts []string) servedAt {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || u.Host == "" {
		return servedAt{}
	}
	norm := url.URL{Scheme: strings.ToLower(u.Scheme), Host: strings.ToLower(u.Host), Path: strings.TrimSuffix(u.Path, "/")}
	return servedAt{BaseURL: norm.String(), Hosts: strings.Join(hosts, ",")}
}

// evalKey is a model on a host: a pass of the opinions set counts only where
// it ran (D-225), so a model that passed on one host is not evaluated for
// opinions on another.
type evalKey struct {
	Model  string
	Served servedAt
}

// keyOf is the model and host a result row covers.
func (r *evalResultRow) keyOf() evalKey {
	base := r.BaseURL
	if base == "" {
		base = openRouterBaseURL
	}
	var hosts []string
	if r.Host != "" {
		hosts = strings.Split(r.Host, ",")
	}
	return evalKey{Model: r.Model, Served: servedFrom(base, hosts)}
}

// evaluatedModels returns the model ids a full run of the eval has covered
// with a verdict, on whatever host it ran (D-222): a run of some cases only,
// one no call answered and one from before the verdict existed do not count,
// and neither does a run of the opinions set, which says nothing of the
// model's answers to the eval's cases.
func evaluatedModels(files fs.FS) (map[string]bool, error) {
	rows, err := evaluatedIn(files, "")
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for i := range rows {
		out[rows[i].Model] = true
	}
	return out, nil
}

// evaluatedOpinionModels returns the models, each on its host, that passed a
// full run of the opinions set (D-225): a run that failed it leaves an opinion
// not evaluated, and so does a pass on another host. An opinion's note reads
// only these: a pass of the eval's own cases says nothing of an opinion.
func evaluatedOpinionModels(files fs.FS) (map[evalKey]bool, error) {
	rows, err := evaluatedIn(files, opinionsResultSet)
	if err != nil {
		return nil, err
	}
	out := map[evalKey]bool{}
	for i := range rows {
		if rows[i].Verdict == passVerdict {
			out[rows[i].keyOf()] = true
		}
	}
	return out, nil
}

// evaluatedIn is the full runs with a verdict of the named set.
func evaluatedIn(files fs.FS, set string) ([]evalResultRow, error) {
	rows, err := resultRows(files)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(rows, func(r evalResultRow) bool {
		return r.Set != set || !r.Answered || len(r.Diagnostic) > 0 || r.Verdict == "none" || r.Verdict == ""
	}), nil
}

// resultRows reads every run of every committed result file.
func resultRows(files fs.FS) ([]evalResultRow, error) {
	names, err := fs.Glob(files, "evalresults/*.json")
	if err != nil {
		return nil, fmt.Errorf("list eval results: %w", err)
	}
	var out []evalResultRow
	for _, name := range names {
		data, readErr := fs.ReadFile(files, name)
		if readErr != nil {
			return nil, fmt.Errorf("read %s: %w", name, readErr)
		}
		var rows []evalResultRow
		if jsonErr := json.Unmarshal(data, &rows); jsonErr != nil {
			return nil, fmt.Errorf("decode %s: %w", name, jsonErr)
		}
		out = append(out, rows...)
	}
	return out, nil
}

// noteAnswerer adds the model note to every answer a model wrote: a card
// whose Model is set. The commands' own answers, and a card that says a model
// did not answer (the spend guards' refusals), carry none.
type noteAnswerer struct {
	next answerer
	// evaluated are the models the eval covered, by id: what an answer given
	// with opinions off is evaluated by, whatever host served it (D-222).
	evaluated map[string]bool
	// evaluatedOpinions are the models that passed the opinions set, each on
	// its host: an answer given with opinions on is evaluated only by them
	// (D-225).
	evaluatedOpinions map[evalKey]bool
	evalURL           string
}

func (n noteAnswerer) answer(r *http.Request, sess session, question string) (answerCard, error) {
	card, err := n.next.answer(r, sess, question)
	if err != nil {
		return card, err
	}
	if card.Model != "" {
		name := modelName(card.Model)
		evaluated := n.evaluated[name]
		if card.Opinions {
			evaluated = n.evaluatedOpinions[evalKey{Model: name, Served: card.Served}]
		}
		card.Note = &modelNote{Name: name, Evaluated: evaluated, EvalURL: n.evalURL, Opinions: card.Opinions}
	}
	return card, nil
}

// modelName is a model's name as the note shows it: the "provider/model"
// reference of the settings entry without the provider instance.
func modelName(ref string) string {
	if _, model, ok := strings.Cut(ref, "/"); ok && model != "" {
		return model
	}
	return ref
}

// AskNote returns the sentence the page says under a model's answer about
// advice, with opinions on or off (D-225): every model answer carries it, and
// the Ask box bench checks that it says so.
func AskNote(opinions bool) string { return (&modelNote{Opinions: opinions}).Advice() }
