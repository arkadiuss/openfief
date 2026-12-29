package app

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/arkadiuss/openfief/internal/ask"
	"github.com/arkadiuss/openfief/internal/modelrouter"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
)

// conversation is one question's conversation with the model: its messages,
// each with the data tier of where it came from, the cards its tool calls
// produced and those withheld.
type conversation struct {
	a   *Asker
	q   *Question
	who answer.Caller
	// tools are the tools the model was told: a market tool is among them only
	// where it can be asked and the route may receive its data (offer).
	tools []answer.Tool
	// opinions is whether the model may give opinions and suggest a thesis in
	// this question (D-225), decided once when it starts.
	opinions ask.Opinions
	msgs     []modelrouter.Message
	// calls are the tool calls the model asked for so far, and tokens the
	// output tokens it has used.
	calls    []Call
	tokens   int64
	read     []ask.Card
	withheld []ask.Withheld
	rounds   int
	// cut is whether the model's last reply stopped at the token limit.
	cut bool
	// rejected says why each reply that was not an answer was turned down, in
	// order, in fixed words and never the reply's.
	rejected []error
}

// loop asks the model for its next message, runs the tools it asks for and
// adds their results, until it answers or a limit ends the question.
func (c *conversation) loop(ctx context.Context) (ask.Answer, error) {
	for round := 1; round <= c.a.limits.ToolRounds+1; round++ {
		final := c.lastRound(round)
		if c.spent() {
			return ask.Answer{Outcome: ask.OutcomeOutOfTokens}, nil
		}
		reply, err := c.generate(ctx, final)
		if err != nil {
			return ask.Answer{}, err
		}
		if len(reply.ToolCalls) == 0 {
			return c.finish(ctx, &reply, final)
		}
		c.msgs = append(c.msgs, modelrouter.Message{Role: modelrouter.MessageAssistant, Content: reply.Content, ToolCalls: reply.ToolCalls, DataTier: c.ownTier()})
		for i := range reply.ToolCalls {
			if err := c.callTool(ctx, &reply.ToolCalls[i]); err != nil {
				return ask.Answer{}, err
			}
		}
	}
	return ask.Answer{Outcome: ask.OutcomeUnfinished}, nil
}

// lastRound reports whether round is the question's last, which offers no
// tools and asks for the structured answer: past the rounds that may call
// tools, or once the model has asked for as many tool calls as a question runs
// (D-208).
func (c *conversation) lastRound(round int) bool {
	return round > c.a.limits.ToolRounds || len(c.calls) >= c.a.limits.ToolCalls
}

// spent reports whether the question has used its output tokens (D-208).
func (c *conversation) spent() bool { return c.tokens >= c.a.limits.OutputTokens }

// tiers returns the data tiers the conversation holds: those of its messages,
// and with opinions on the T1 of the thesis the model may write, which the
// route was checked for (D-229). The question's own T0 is always among them.
func (c *conversation) tiers(more ...modelrouter.DataTier) (modelrouter.DataTierSet, error) {
	tags := more
	if c.opinions == ask.OpinionsOn {
		tags = append(tags, modelrouter.DataTierT1)
	}
	for i := range c.msgs {
		tags = append(tags, c.msgs[i].DataTier)
	}
	set, err := modelrouter.NewDataTierSet(tags)
	if err != nil {
		return nil, fmt.Errorf("the conversation's data tiers: %w", err)
	}
	return set, nil
}

// ownTier is the tier of a message the model wrote, which may hold anything the
// conversation does: the most sensitive of its tiers. That is the question's T0,
// the first of modelrouter.DataTiers.
func (c *conversation) ownTier() modelrouter.DataTier {
	for _, t := range modelrouter.DataTiers() {
		if slices.ContainsFunc(c.msgs, func(m modelrouter.Message) bool { return m.DataTier == t }) {
			return t
		}
	}
	return modelrouter.DataTierT0
}

// generate asks the router for the next message, with no more output tokens
// than the question has left, and counts the call and its tokens. A final
// message offers no tools and is asked as the structured answer: a model whose
// entry has no structured output is asked for a JSON object instead, which
// ask.ParseReply checks.
func (c *conversation) generate(ctx context.Context, final bool) (modelrouter.Result, error) {
	ctx, cancel := context.WithTimeout(ctx, c.a.limits.CallTimeout)
	defer cancel()
	c.rounds++
	req := &modelrouter.Request{Messages: slices.Clone(c.msgs), MaxOutputTokens: c.a.limits.OutputTokens - c.tokens}
	if final {
		req.ResponseSchemaJSON, req.JSONModeFallback = ask.Schema(c.opinions == ask.OpinionsOn), true
	} else {
		req.Tools = toolsOf(c.tools)
	}
	tiers, err := c.tiers()
	if err != nil {
		return modelrouter.Result{}, err
	}
	reply, err := c.a.router.Generate(ctx, c.q.Origin, c.q.SessionToken, tiers, req)
	if err != nil {
		return modelrouter.Result{}, fmt.Errorf("asking the model: %w", sessionError(err))
	}
	c.tokens += max(reply.Usage.OutputTokens, 0)
	c.cut = reply.Finish == modelrouter.FinishLength
	return reply, nil
}

// toolsOf returns tools as the model is told them.
func toolsOf(tools []answer.Tool) []modelrouter.Tool {
	out := make([]modelrouter.Tool, len(tools))
	for i := range tools {
		out[i] = modelrouter.Tool{Name: tools[i].Name, Description: tools[i].Description, ParametersSchemaJSON: tools[i].Schema}
	}
	return out
}

// finish ends the question with the model's reply, which called no tool: its
// structured answer when it is one. A reply of a round that offered tools that
// is not one (a model that answers in plain text) is not an answer yet: the box
// asks for it once, in a round without tools whose format is the answer's. A
// reply that is not a valid answer in that round, or any round, gets one retry
// with the reason, and a second failure ends the question as OutcomeBadForm, or as
// OutcomeOutOfTokens when the reply that failed spent the question's last tokens.
func (c *conversation) finish(ctx context.Context, reply *modelrouter.Result, final bool) (ask.Answer, error) {
	opinions := c.opinions == ask.OpinionsOn
	got, err := ask.ParseReply(reply.Content, c.read, opinions)
	if err == nil {
		return c.answered(&got, reply), nil
	}
	// A reply that was already the final round's has only the retry left.
	attempts := 2
	if final {
		c.rejected = append(c.rejected, err)
		c.say(reply.Content, ask.RetryText(err))
		attempts = 1
	} else {
		c.say(reply.Content, ask.FinalInstruction(reply.Content))
	}
	for attempt := range attempts {
		if c.spent() {
			return ask.Answer{Outcome: ask.OutcomeOutOfTokens}, nil
		}
		next, err := c.generate(ctx, true)
		if err != nil {
			return ask.Answer{}, err
		}
		got, formErr := ask.ParseReply(next.Content, c.read, opinions)
		if formErr == nil {
			return c.answered(&got, &next), nil
		}
		c.rejected = append(c.rejected, formErr)
		if attempt < attempts-1 {
			c.say(next.Content, ask.RetryText(formErr))
		}
	}
	if c.spent() {
		return ask.Answer{Outcome: ask.OutcomeOutOfTokens}, nil
	}
	return ask.Answer{Outcome: ask.OutcomeBadForm}, nil
}

// logUnanswered logs a question the model was asked and didn't answer: how it
// ended and what it used, never a word of it (GR-12). Each of its calls may have
// succeeded, so without this line nothing says that the question failed.
func (c *conversation) logUnanswered(ctx context.Context, o ask.Outcome) {
	if o == ask.OutcomeAnswered || c.rounds == 0 {
		return
	}
	c.a.log.InfoContext(ctx, "the model gave no answer to an Ask box question", "outcome", string(o), "calls", c.rounds,
		"output_tokens", c.tokens, "output_token_limit", c.a.limits.OutputTokens, "last_reply_cut_off", c.cut)
}

// say adds the model's own reply to the conversation, unless it is blank, and
// then a fixed instruction of the box's.
func (c *conversation) say(reply, instruction string) {
	if strings.TrimSpace(reply) != "" {
		c.msgs = append(c.msgs, modelrouter.Message{Role: modelrouter.MessageAssistant, Content: reply, DataTier: c.ownTier()})
	}
	c.msgs = append(c.msgs, modelrouter.Message{Role: modelrouter.MessageUser, Content: instruction, DataTier: modelrouter.DataTierInstructions})
}

// answered is the answer of a valid structured reply, which the router's result
// from holds: which model wrote it and where it was served, its text, the kind, the
// cards it names among those it read, in the order it names them, the
// suggestions and the candidates, and the cards the model was refused.
func (c *conversation) answered(r *ask.Reply, from *modelrouter.Result) ask.Answer {
	out := ask.Answer{
		Outcome: ask.OutcomeAnswered, Model: from.Model.String(), Served: from.Served, Kind: r.Kind, Text: ask.CapAnswer(r.Text),
		Opinions: c.opinions, Withheld: c.withheld,
	}
	seen := map[int]bool{}
	for _, id := range r.Cards {
		if n, ok := ask.CardNumber(id); ok && !seen[n] {
			seen[n] = true
			out.Cards = append(out.Cards, c.read[n-1])
		}
	}
	switch r.Kind {
	case ask.KindClarify:
		out.Candidates = r.Candidates
	case ask.KindRefuse:
		// The commands are the box's own, never the model's (D-194).
		out.Suggestions = RefusalSuggestions(c.a.commands.Today())
	case ask.KindThesis:
		out.Thesis = r.Thesis
	case ask.KindAnswer:
	}
	return out
}

// traced returns the question's run with out as its answer.
func (c *conversation) traced(out *ask.Answer) Run {
	return Run{Answer: *out, Read: c.read, Calls: c.calls, Rounds: c.rounds, Rejected: c.rejected}
}
