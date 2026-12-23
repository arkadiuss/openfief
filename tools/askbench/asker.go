package main

import (
	"context"
	"fmt"
	"slices"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/ask"
	askapp "github.com/arkadiuss/openfief/internal/ask/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/modelrouter"
	modelsapp "github.com/arkadiuss/openfief/internal/modelrouter/app"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// questionModel answers one call of the loop, as a provider behind the core's
// router does.
type questionModel interface {
	Generate(ctx context.Context, req *modelrouter.Request) (modelrouter.Result, error)
}

// askerConfig is what an asker needs.
type askerConfig struct {
	// Read answers the tools' reads, as the core's read API does for a session.
	Read viewsv1connect.ReadServiceClient
	// Model answers the loop's calls.
	Model questionModel
	// Today returns the date of the question.
	Today func() kernel.Date
	// Limits are the limits of one question, D-208's for a zero field.
	Limits ask.Limits
	// Style is the number format of the owner's settings (D-113), which cards
	// write amounts in.
	Style numberStyle
	// DeniedTiers are the data tiers the route's models may not receive, as
	// the owner's lists leave them (D-206); none is a route that allows every
	// tier.
	DeniedTiers []string
	// Opinions gives the model the Ask box's opinions (D-225, D-229), as the
	// owner's own install with opinions on does; off, the box is as a public
	// demo has it, which declines to recommend (R-7).
	Opinions bool
}

// asker asks questions through the Ask box's own loop, the one the core runs
// (internal/ask/app, D-231): the bench replaces only the router's door, with a
// route of its own over one model, and the read API, with its seed's. It skips
// the commands the box answers itself, so every question reaches the model.
type asker struct{ loop *askapp.Asker }

// newAsker returns an asker over cfg.
func newAsker(cfg *askerConfig) (*asker, error) {
	loop, err := askapp.New(&askapp.Config{
		Router: benchDoor{model: cfg.Model, denied: cfg.DeniedTiers, opinions: cfg.Opinions},
		Read:   settledReader{ReadServiceClient: cfg.Read, style: cfg.Style}, Today: cfg.Today, Limits: cfg.Limits,
	})
	if err != nil {
		return nil, fmt.Errorf("the Ask box's loop: %w", err)
	}
	return &asker{loop: loop}, nil
}

// settledReader is a read API whose settings are the bench's: the number format
// of the case and an install with a market-data connector (D-226).
type settledReader struct {
	viewsv1connect.ReadServiceClient

	style numberStyle
}

// GetSettings returns the bench's settings.
func (r settledReader) GetSettings(context.Context, *connect.Request[viewsv1.GetSettingsRequest]) (*connect.Response[viewsv1.GetSettingsResponse], error) {
	return connect.NewResponse(&viewsv1.GetSettingsResponse{
		MarketQuotes: true, NumberFormat: &viewsv1.NumberFormat{GroupSeparator: r.style.Group, DecimalSeparator: r.style.Decimal},
	}), nil
}

// benchDoor is the model router's door over one model: a route that allows
// every data tier but those it lists as denied. It has no budget and no limit,
// so every question is admitted.
type benchDoor struct {
	model  questionModel
	denied []string
	// opinions is whether the owner turned opinions on.
	opinions bool
}

var _ askapp.Router = benchDoor{}

// Available implements askapp.Router.
func (benchDoor) Available(context.Context, string, string) (bool, error) { return true, nil }

// Opinions implements askapp.Router: on when the owner turned them on and the
// route allows T0, T1 and T2, as the core decides.
func (d benchDoor) Opinions(context.Context, string, string) (modelrouter.OpinionsStatus, error) {
	switch {
	case !d.opinions:
		return modelrouter.OpinionsOff, nil
	case !d.allows(modelrouter.OpinionsTiers()):
		return modelrouter.OpinionsRouteIneligible, nil
	}
	return modelrouter.OpinionsOn, nil
}

// Admit implements askapp.Router.
func (benchDoor) Admit(context.Context, string, string, string) (modelsapp.Admission, error) {
	return modelsapp.Admission{Decision: modelsapp.AdmitAllowed}, nil
}

// Permits implements askapp.Router.
func (d benchDoor) Permits(_ context.Context, _, _ string, tiers modelrouter.DataTierSet) (bool, error) {
	return d.allows(tiers), nil
}

// Generate implements askapp.Router: it refuses a request with data the route
// may not receive, as the router does, and asks the model.
func (d benchDoor) Generate(ctx context.Context, _, _ string, tiers modelrouter.DataTierSet, req *modelrouter.Request) (modelrouter.Result, error) {
	if !d.allows(tiers) {
		return modelrouter.Result{}, modelrouter.ErrDataTierDenied
	}
	res, err := d.model.Generate(ctx, req)
	if err != nil {
		return modelrouter.Result{}, fmt.Errorf("the bench's model: %w", err)
	}
	return res, nil
}

// allows reports whether the route may receive every one of tiers.
func (d benchDoor) allows(tiers modelrouter.DataTierSet) bool {
	return !slices.ContainsFunc(tiers, func(t modelrouter.DataTier) bool { return slices.Contains(d.denied, string(t)) })
}

// askRun is what one question did, as the scorers read it: the answer, the
// cards it read and every call the model made.
type askRun struct {
	// Answered is true when the model gave a valid structured answer; false
	// when the loop gave up, and Title is then the outcome that says why.
	Answered    bool
	Title       string
	Text        string
	Kind        string
	Candidates  []string
	Suggestions []string
	// Opinions is whether the model could give opinions, and Thesis the thesis
	// it suggested, nil for any other answer.
	Opinions ask.Opinions
	Thesis   *ask.Thesis
	// SchemaError says why the model's reply was not a structured answer, when
	// the loop gave up for it; Invalid counts the replies that were not one, a
	// retried one included, and Rejections says why the box turned each of them
	// down, in order, in its own fixed words: a run that recovered on its retry
	// still says what the first reply got wrong.
	SchemaError string
	Invalid     int
	Rejections  []string
	// Cards are the cards the answer names, in the order it names them; Read
	// are all the cards the model's tool calls produced, in the order the tools
	// ran.
	Cards []ask.Card
	Read  []ask.Card
	// Withheld counts the cards the route's data tiers kept from the model.
	Withheld int
	// Calls are the tool calls the model asked for, in order, and Rounds how
	// many times the model was called.
	Calls  []askapp.Call
	Rounds int
}

// ask asks question as a follow-up of the earlier turns, as the page's browser
// would send them (D-224), and returns what it did.
func (a *asker) ask(ctx context.Context, question string, earlier []answer.Turn) (askRun, error) {
	got, err := a.loop.Run(ctx, &askapp.Question{Origin: "ask-bench", SessionToken: "ask-bench", Text: question, Earlier: earlier})
	if err != nil {
		return askRun{}, fmt.Errorf("asking: %w", err)
	}
	run := askRun{
		Answered: got.Outcome == ask.OutcomeAnswered, Text: got.Text, Kind: string(got.Kind), Candidates: got.Candidates, Suggestions: got.Suggestions,
		Opinions: got.Opinions, Thesis: got.Thesis, Invalid: len(got.Rejected), Cards: got.Cards, Read: got.Read, Withheld: len(got.Withheld),
		Calls: got.Calls, Rounds: got.Rounds,
	}
	if !run.Answered {
		run.Title, run.Text = string(got.Outcome), "the question ended without an answer"
	}
	for _, why := range got.Rejected {
		run.Rejections = append(run.Rejections, why.Error())
	}
	if n := len(run.Rejections); n > 0 && got.Outcome == ask.OutcomeBadForm {
		run.SchemaError = run.Rejections[n-1]
	}
	return run, nil
}

// toolNamed returns the Ask box's tool called name, the zero Tool when it has
// none.
func toolNamed(name string) answer.Tool {
	tools := answer.Tools()
	i := slices.IndexFunc(tools, func(t answer.Tool) bool { return t.Name == name })
	if i < 0 {
		return answer.Tool{}
	}
	return tools[i]
}

// argDefaults returns the value each argument of the named tool has when the
// model leaves it out, latest being the latest valued day: what the tool's
// description says in words. It is nil for a tool with no defaults and for an
// unknown tool.
func argDefaults(tool string, latest kernel.Date) map[string]any {
	defaults := toolNamed(tool).Defaults
	if defaults == nil {
		return nil
	}
	return defaults(latest)
}

// argReplacedBy returns, for each argument of the named tool that has a
// default, the other arguments that replace it: a call that gives one of them
// has no use for the default (a value asked over a period has no date). It is
// nil for a tool with none and for an unknown tool.
func argReplacedBy(tool string) map[string][]string { return toolNamed(tool).ReplacedBy }
