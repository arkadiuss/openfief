package main

import (
	"errors"
	"flag"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/ask"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/modelrouter"
	modelsapp "github.com/arkadiuss/openfief/internal/modelrouter/app"
	modelspg "github.com/arkadiuss/openfief/internal/modelrouter/postgres"
	"github.com/arkadiuss/openfief/internal/views/browserproxy"
)

// errGuards reports a guard setting the core can't use.
var errGuards = errors.New("invalid model guard setting")

// guardConfig is D-208's guards on the model router, set by flags. Each is off
// in its zero value, which is what an installation that sets none gets, except a
// viewer's question limits, which default to 10 an hour and 30 a day, and the
// limits of one question, which are D-208's: the demo sets the others
// (deploy/demo/model).
type guardConfig struct {
	// DailyBudgetUSD is the most the day's model calls may cost, in US dollars,
	// as decimal text; empty or zero is no budget.
	DailyBudgetUSD string
	// QuestionsPerHour and QuestionsPerDay limit the Ask box's questions to a
	// model per session and per address; zero is no limit.
	QuestionsPerHour int
	QuestionsPerDay  int
	// ViewerQuestionsPerHour and ViewerQuestionsPerDay limit the questions of a
	// viewer's session on top of those, which apply to everyone; they default to
	// modelrouter.DefaultViewerLimits, so the owner's questions are limited only
	// when the flags above say so and a viewer's always are. Zero is no limit.
	ViewerQuestionsPerHour int
	ViewerQuestionsPerDay  int
	// Question are the limits of one question to a model: rounds that may call
	// tools, tool calls, output tokens and time.
	Question ask.Limits
	// AskCalls is how many calls of the Ask box's role may be in flight at once
	// in this process, and QueueWait how long a call past it waits for a free
	// one before it is refused as busy.
	AskCalls  int
	QueueWait time.Duration
	// ClientIPHeader and TrustedProxies say whose header the front door believes
	// for the browser's address; AllowTurnstile widens the content security
	// policy of the pages it proxies to Cloudflare Turnstile's script and frame.
	ClientIPHeader string
	TrustedProxies string
	AllowTurnstile bool
}

// guardFlags defines serve's guard flags on fs, into g.
func guardFlags(fs *flag.FlagSet, g *guardConfig) {
	fs.StringVar(&g.DailyBudgetUSD, "model-daily-budget-usd", "",
		"the most the day's model calls may cost, in US dollars, counted from the model entries' prices (D-208); empty is no budget. The day is --time-zone's")
	fs.IntVar(&g.QuestionsPerHour, "ask-questions-per-hour", 0, "the most questions to a model one Ask box session, and one address, may ask in a rolling hour (D-208); 0 is no limit")
	fs.IntVar(&g.QuestionsPerDay, "ask-questions-per-day", 0, "the most questions to a model one Ask box session, and one address, may ask in a rolling day (D-208); 0 is no limit")
	viewer := modelrouter.DefaultViewerLimits()
	fs.IntVar(&g.ViewerQuestionsPerHour, "ask-viewer-questions-per-hour", viewer.PerHour,
		"the most questions to a model one viewer's Ask box session, and one address, may ask in a rolling hour, besides --ask-questions-per-hour, which counts for everyone; the owner's sessions have only that one; 0 is no limit")
	fs.IntVar(&g.ViewerQuestionsPerDay, "ask-viewer-questions-per-day", viewer.PerDay,
		"the most questions to a model one viewer's Ask box session, and one address, may ask in a rolling day, besides --ask-questions-per-day; 0 is no limit")
	question := ask.DefaultLimits()
	fs.IntVar(&g.Question.ToolRounds, "ask-tool-rounds", question.ToolRounds,
		"the most rounds of one Ask box question that may call tools, before one last round without (D-208), from 1 to 10")
	fs.IntVar(&g.Question.ToolCalls, "ask-tool-calls", question.ToolCalls, "the most tool calls one Ask box question runs in all (D-208), from 1 to 50")
	fs.Int64Var(&g.Question.OutputTokens, "ask-output-tokens", question.OutputTokens,
		"the most output tokens the model may write for one Ask box question, all its calls and its thinking together (D-208), from 1 to 16000")
	fs.DurationVar(&g.Question.Deadline, "ask-deadline", question.Deadline, "the longest one Ask box question may take (D-208), from 10s to 5m")
	fs.DurationVar(&g.Question.CallTimeout, "ask-call-timeout", question.CallTimeout,
		"the longest one call to the model may take within an Ask box question, from 10s to 5m; raise it for a model that is loaded on first use, with the provider's own timeout")
	fs.IntVar(&g.AskCalls, "ask-concurrent-calls", 0, "the most calls of the Ask box's role in flight at once in this process (D-208); 0 is no limit")
	fs.DurationVar(&g.QueueWait, "ask-queue-wait", modelsapp.DefaultQueueWait, "how long an Ask box call waits for a free one of --ask-concurrent-calls before it is refused as busy")
	fs.StringVar(&g.ClientIPHeader, "client-ip-header", "",
		"the header of the reverse proxy in front of the core that holds the browser's address, X-Forwarded-For or one with a single address such as CF-Connecting-IP; believed only from --trusted-proxies")
	fs.StringVar(&g.TrustedProxies, "trusted-proxies", "", "the addresses and networks, CIDR, comma separated, of the proxies whose --client-ip-header is believed, such as the Ingress controller's pods")
	fs.BoolVar(&g.AllowTurnstile, "allow-turnstile", false,
		"allow Cloudflare Turnstile's script and frame, and nothing else from outside, in the pages of view plugins (the demo's Ask box widget, D-208)")
}

// validate checks the guard settings together: a budget that parses and isn't
// negative, limits that are, an hourly limit not above the daily one, and a
// client address header with the proxies it is trusted from.
func (g *guardConfig) validate() error {
	if _, err := g.budget(); err != nil {
		return err
	}
	if err := g.limits().Validate(); err != nil {
		return fmt.Errorf("%w: --ask-questions-per-hour and --ask-questions-per-day: %w", errGuards, err)
	}
	if err := g.viewerLimits().Validate(); err != nil {
		return fmt.Errorf("%w: --ask-viewer-questions-per-hour and --ask-viewer-questions-per-day: %w", errGuards, err)
	}
	if err := g.Question.Validate(); err != nil {
		return fmt.Errorf("%w: --ask-tool-rounds, --ask-tool-calls, --ask-output-tokens, --ask-deadline and --ask-call-timeout: %w", errGuards, err)
	}
	if g.AskCalls < 0 {
		return fmt.Errorf("%w: --ask-concurrent-calls is not negative", errGuards)
	}
	if g.QueueWait < 0 {
		return fmt.Errorf("%w: --ask-queue-wait is not negative", errGuards)
	}
	if _, err := browserproxy.ParseClientIPConfig(g.ClientIPHeader, g.TrustedProxies); err != nil {
		return fmt.Errorf("--client-ip-header, --trusted-proxies: %w", err)
	}
	return nil
}

// budget returns the daily budget in US dollars: none when the flag is empty.
func (g *guardConfig) budget() (modelrouter.Budget, error) {
	if g.DailyBudgetUSD == "" {
		return modelrouter.Budget{}, nil
	}
	limit, err := kernel.ParseDecimal(g.DailyBudgetUSD)
	if err != nil {
		return modelrouter.Budget{}, fmt.Errorf("%w: --model-daily-budget-usd is a decimal such as 0.50: %w", errGuards, err)
	}
	usd, err := kernel.ParseCurrency("USD")
	if err != nil {
		return modelrouter.Budget{}, fmt.Errorf("the budget's currency: %w", err)
	}
	b, err := modelrouter.NewBudget(limit, usd)
	if err != nil {
		return modelrouter.Budget{}, fmt.Errorf("%w: --model-daily-budget-usd: %w", errGuards, err)
	}
	return b, nil
}

// limits returns the limits of questions per session and per address.
func (g *guardConfig) limits() modelrouter.QuestionLimits {
	return modelrouter.QuestionLimits{PerHour: g.QuestionsPerHour, PerDay: g.QuestionsPerDay}
}

// viewerLimits returns the limits of questions a viewer's session has besides
// limits.
func (g *guardConfig) viewerLimits() modelrouter.QuestionLimits {
	return modelrouter.QuestionLimits{PerHour: g.ViewerQuestionsPerHour, PerDay: g.ViewerQuestionsPerDay}
}

// routerGuards returns the router's guards over the usage store, counting the day
// in zone, which is the core's own time zone.
func (g *guardConfig) routerGuards(usage *modelspg.Store, zone *time.Location) (modelsapp.Guards, error) {
	b, err := g.budget()
	if err != nil {
		return modelsapp.Guards{}, err
	}
	return modelsapp.Guards{Budget: b, Usage: usage, Zone: zone, AskCalls: g.AskCalls, QueueWait: g.QueueWait}, nil
}

// proxyOptions returns the front door's options: the browser's address as the
// guards read it, and the content security policy.
func (g *guardConfig) proxyOptions() ([]browserproxy.Option, error) {
	c, err := browserproxy.ParseClientIPConfig(g.ClientIPHeader, g.TrustedProxies)
	if err != nil {
		return nil, fmt.Errorf("--client-ip-header, --trusted-proxies: %w", err)
	}
	opts := []browserproxy.Option{browserproxy.WithClientIP(c)}
	if g.AllowTurnstile {
		opts = append(opts, browserproxy.WithTurnstile())
	}
	return opts, nil
}
