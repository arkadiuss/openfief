package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/ask"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/modelrouter"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
)

// noMarketRouteNotice is the sentence the system prompt gains when the market
// price tool is left out of a route none of whose models the owner cleared for
// public data, T2 (D-206, D-226), so that a question for a price gets the true
// reason and no price from memory. It is public text. An install with no
// market-data connector, a demo included, adds nothing: the tool is not there,
// and the prompt's rule that every figure comes from a tool already keeps the
// model from quoting a price it was not given.
const noMarketRouteNotice = "Market prices are not available to you on this route: prices need a model cleared for market data, and the owner has " +
	"not cleared this one. If you are asked for the price of an instrument, say exactly that prices need a model cleared for market data " +
	"and that the owner can allow it in Settings, and never quote a price from memory."

// withNotice returns the system prompt with notice after it, when there is one.
func withNotice(prompt, notice string) string {
	if notice == "" {
		return prompt
	}
	return prompt + " " + notice
}

// offer sets the tools the model of the question is told, and returns the
// sentence the system prompt gains when one is left out for the route (D-226).
// A market tool is offered only when the install has a market-data connector it
// can ask, which quotes says (a demo has none, whatever is installed), and the
// router allows a model of the route to receive its data together with the
// question's: the question is T0 and the tool's card T2 (D-206), so the route
// needs a model allowed for both. A tool left out is not a refusal the model can
// meet: it is not in the list and is no tool of the conversation.
func (c *conversation) offer(ctx context.Context, quotes bool) (string, error) {
	isMarket := func(t answer.Tool) bool { return t.Market }
	c.tools = c.a.tools
	if !slices.ContainsFunc(c.tools, isMarket) {
		return "", nil
	}
	without := slices.DeleteFunc(slices.Clone(c.a.tools), isMarket)
	if !quotes {
		c.tools = without
		return "", nil
	}
	ok, err := c.a.router.Permits(ctx, c.q.Origin, c.q.SessionToken, modelrouter.DataTierSet{modelrouter.DataTierT0, modelrouter.DataTierT2})
	if err != nil {
		return "", fmt.Errorf("asking whether the route may receive market data: %w", sessionError(err))
	}
	if !ok {
		c.tools = without
		return noMarketRouteNotice, nil
	}
	return "", nil
}

// callTool runs one tool call of the model and adds its result to the
// conversation: the card's data when the route's models may receive it, a
// refusal when not, a failure when the tool or its arguments are wrong. It
// returns only an error that ends the question, such as a session that is no
// longer valid.
func (c *conversation) callTool(ctx context.Context, call *modelrouter.ToolCall) error {
	over := len(c.calls) >= c.a.limits.ToolCalls
	i := slices.IndexFunc(c.tools, func(t answer.Tool) bool { return t.Name == call.Name })
	if i < 0 {
		c.refuse(call, CallUnknownTool, answer.ToolFailure("there is no tool called %s", call.Name))
		return nil
	}
	if over {
		c.refuse(call, CallOverLimit, answer.ToolFailure("too many tool calls for one question; answer with what you have"))
		return nil
	}
	tool := &c.tools[i]
	query, err := tool.Query(call.ArgumentsJSON, c.a.commands.Today())
	if err != nil {
		c.refuse(call, CallBadArgs, answer.ToolFailure("%s", err.Error()))
		return nil
	}
	toolCtx, cancel := context.WithTimeout(ctx, answer.ToolTimeout)
	defer cancel()
	card, err := c.a.run(toolCtx, c.who, &query)
	if err != nil {
		if err = sessionError(err); errors.Is(err, ErrNoSession) || ctx.Err() != nil {
			return fmt.Errorf("running a tool: %w", err)
		}
		// What failed is not the model's to see: its result says only that
		// the read did not work.
		c.refuse(call, CallReadFailed, answer.ToolFailure("the data could not be read"))
		return nil
	}
	return c.show(ctx, call, tool, &card)
}

// show gives the model the card tool made, tagged with the tool's own data
// tier, unless the route's models may not receive that tier together with the
// tiers already in the conversation, in which case it records the withheld
// card. A card that adds no data, the tier calc has (D-228), is never withheld
// and adds no tier.
func (c *conversation) show(ctx context.Context, call *modelrouter.ToolCall, tool *answer.Tool, card *answer.Card) error {
	tier := modelrouter.DataTier(tool.Tier)
	if tier != modelrouter.DataTierInstructions {
		tiers, err := c.tiers(tier)
		if err != nil {
			return err
		}
		allowed, err := c.a.router.Permits(ctx, c.q.Origin, c.q.SessionToken, tiers)
		if err != nil {
			return fmt.Errorf("asking whether the route may receive a card: %w", sessionError(err))
		}
		if !allowed {
			words := tierWords(tier)
			c.withheld = append(c.withheld, ask.Withheld{Label: tool.Label, Tier: string(tier), Data: words})
			c.refuse(call, CallWithheld, answer.ToolFailure("withheld: this model may not receive %s", words))
			return nil
		}
	}
	c.read = append(c.read, cardOf(tool.Name, card))
	c.addResult(call, CallRan, answer.CardResult(card, answer.CardID(len(c.read))), tier)
	return nil
}

// refuse gives the model a result that holds no data: the box's own fixed
// words for how the call ended.
func (c *conversation) refuse(call *modelrouter.ToolCall, outcome CallOutcome, content string) {
	c.addResult(call, outcome, content, modelrouter.DataTierInstructions)
}

// addResult appends the result of call, which ended as outcome, to the
// conversation and to its trace.
func (c *conversation) addResult(call *modelrouter.ToolCall, outcome CallOutcome, content string, tier modelrouter.DataTier) {
	c.calls = append(c.calls, Call{Name: call.Name, Args: call.ArgumentsJSON, Outcome: outcome})
	c.msgs = append(c.msgs, modelrouter.Message{Role: modelrouter.MessageTool, Content: content, ToolCallID: call.ID, DataTier: tier})
}

// cardOf returns the card a tool made as the page shows it, its links as the
// pages they name (answer.PageRefs).
func cardOf(tool string, card *answer.Card) ask.Card {
	out := ask.Card{Tool: tool, Title: card.Title, Text: card.Text}
	for i := range card.Rows {
		r := &card.Rows[i]
		out.Rows = append(out.Rows, ask.Row{Label: r.Label, Detail: r.Detail, Figure: r.Figure, Link: linkOf(r.Href, "")})
	}
	if card.Link != nil {
		out.Link = linkOf(card.Link.Href, card.Link.Text)
	}
	return out
}

// linkOf returns the link a reference names, nil for none.
func linkOf(ref, text string) *ask.Link {
	page, arg, ok := answer.ParsePageRef(ref)
	if !ok {
		return nil
	}
	return &ask.Link{Page: string(page), Argument: arg, Text: text}
}

// tierWords describes a data tier in words, for the notice of a card the model
// was not allowed to see.
func tierWords(tier modelrouter.DataTier) string {
	switch tier {
	case modelrouter.DataTierT0:
		return "whole-portfolio holdings, amounts, transactions or tax data"
	case modelrouter.DataTierTF:
		return "one fief's own lease, cash, positions or orders"
	case modelrouter.DataTierT1:
		return "a thesis"
	case modelrouter.DataTierT2:
		return "public data"
	case modelrouter.DataTierInstructions:
	}
	return ""
}

// RefusalSuggestions are the commands the box offers with a refusal (D-194):
// the examples of its own commands that need no name from the person's record,
// each one it understands, in the order of answer.KnownCommands. They are the
// box's, not the model's, so a refusal always has them and never a command the
// box doesn't answer. The commands are English: the matcher understands no other
// language, so a Polish chip would only be answered with the commands.
func RefusalSuggestions(today kernel.Date) []string {
	var out []string
	for _, k := range answer.KnownCommands() {
		if q, ok := answer.Parse(k.Example, today); ok && q.Command != answer.CommandShow && q.Command != answer.CommandSync {
			out = append(out, k.Example)
		}
	}
	return out
}
