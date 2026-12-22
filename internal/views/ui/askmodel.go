package ui

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
)

// Fixed limits of the Ask box's model calls: each call to the core and each
// tool under a timeout, and the length of what is sent and shown.
const (
	// askCallTimeout bounds one call to the core's router, which may try
	// several models.
	askCallTimeout = 45 * time.Second
	// askToolTimeout bounds one tool, which reads the core a few times.
	askToolTimeout = 20 * time.Second
	// maxModelQuestionRunes caps a question sent to the model.
	maxModelQuestionRunes = 300
	// maxModelAnswerRunes caps the text of a model's answer shown.
	maxModelAnswerRunes = 4000
)

// D-208's limits of one question.
const (
	defaultToolRounds   = 5
	defaultToolCalls    = 10
	defaultOutputTokens = 800
	defaultDeadline     = 2 * time.Minute
)

// AskLimits are the limits of one question the Ask box sends a model (D-203,
// D-208): a bounded tool loop, a token budget and a deadline. A zero field
// takes its default, DefaultAskLimits'.
type AskLimits struct {
	// ToolRounds is how many rounds may call tools. One more round follows
	// with no tools offered, so the model has to answer with what it read.
	ToolRounds int
	// ToolCalls is how many tool calls one question runs in all; a call
	// beyond it gets a refusal and runs nothing, and once the model has asked
	// for as many, the next round is the last, without tools.
	ToolCalls int
	// OutputTokens is the most tokens the model may write for one question,
	// all its calls together: each call is limited to what is left, and no
	// call is made once it is spent.
	OutputTokens int64
	// Deadline bounds the whole question.
	Deadline time.Duration
}

// DefaultAskLimits returns the limits D-208 sets: five rounds that may call
// tools then a final one without, ten tool calls, 800 output tokens and two
// minutes.
func DefaultAskLimits() AskLimits {
	return AskLimits{
		ToolRounds: defaultToolRounds, ToolCalls: defaultToolCalls, OutputTokens: defaultOutputTokens, Deadline: defaultDeadline,
	}
}

// withDefaults returns l with each zero field replaced by its default.
func (l AskLimits) withDefaults() AskLimits {
	d := DefaultAskLimits()
	if l.ToolRounds <= 0 {
		l.ToolRounds = d.ToolRounds
	}
	if l.ToolCalls <= 0 {
		l.ToolCalls = d.ToolCalls
	}
	if l.OutputTokens <= 0 {
		l.OutputTokens = d.OutputTokens
	}
	if l.Deadline <= 0 {
		l.Deadline = d.Deadline
	}
	return l
}

// The roles of a message of the conversation.
const (
	roleSystem    = "system"
	roleUser      = "user"
	roleAssistant = "assistant"
	roleTool      = "tool"
)

// askMessage is a message of the conversation with the model, with the data
// tier of what it holds (D-206).
type askMessage struct {
	// Role is roleSystem, roleUser, roleAssistant or roleTool.
	Role    string
	Content string
	// Calls are the tools an assistant message asked for.
	Calls []askCall
	// CallID is the call a tool message answers.
	CallID string
	// Tier is "T0", "TF", "T1" or "T2".
	Tier string
}

// askCall is a call of a tool the model asked for.
type askCall struct {
	ID, Name string
	// Args is the arguments, a JSON object text.
	Args string
}

// askReply is the model's next message.
type askReply struct {
	Content string
	Calls   []askCall
	// Model is the model that answered, as "provider/model".
	Model string
	// OutputTokens is what the answer used.
	OutputTokens int64
}

// askModelPort is the core's router, as the Ask box uses it (D-203): every
// call goes through the switch, the route, the data tiers and the audit log
// there. It is declared here, by its consumer; askModelClient implements it
// over the AskModelService.
type askModelPort interface {
	// available reports whether the Ask box has a model for sess.
	available(ctx context.Context, sess session) (bool, error)
	// permits reports whether a model of the route may receive data of every
	// tier together, with tools.
	permits(ctx context.Context, sess session, tiers []string) (bool, error)
	// admit asks, once for a question about to go to the model, whether the
	// core lets it (D-208): the day's budget, and the limits per session and
	// per address, which count the question when it is let go. address is the
	// browser's, or "" when the core could not tell.
	admit(ctx context.Context, sess session, address string) (askAdmission, error)
	// opinions says whether the Ask box may give this person opinions and suggest
	// a thesis (D-225, D-229): the core decides, from the owner's setting, the
	// switch, who asks, whether this is a demo and the route's data tiers.
	opinions(ctx context.Context, sess session) (opinionsState, error)
	// generate asks the route's models for the next message, of at most
	// maxTokens output tokens. With a schema the message is the structured
	// answer (askAnswerSchemaJSON, or askOpinionsSchemaJSON with opinions on):
	// strict structured output for a model whose entry has it, a JSON object
	// (JSON mode) for one that has not.
	generate(ctx context.Context, sess session, msgs []askMessage, tools []askTool, maxTokens int64, schema string) (askReply, error)
}

// toolRunner runs a command as a tool: the commands' own answerer, reading
// with the asking person's session (never the plugin's own identity), so
// their grants limit what the model sees.
type toolRunner func(r *http.Request, sess session, q *askQuery) (answerCard, error)

// modelAnswerer answers the questions beyond the Ask box's commands with a
// model (D-203). The model may only call the commands' read-only answerers
// as tools, and the page shows the cards its calls produced next to its
// text. It holds no question or answer beyond one request, logs neither
// (GR-12) and changes nothing.
type modelAnswerer struct {
	model askModelPort
	tools []askTool
	run   toolRunner
	today func() kernel.Date
	log   *slog.Logger
	// now is the clock the card of a limit counts down by; nil is time.Now.
	now func() time.Time
	// limits are the limits of one question, with no zero field.
	limits AskLimits
}

// clock returns the time now: the answerer's clock, or time.Now.
func (a *modelAnswerer) clock() time.Time {
	if a.now != nil {
		return a.now()
	}
	return time.Now()
}

// ask answers question with the model: the tool loop of at most
// limits.ToolRounds rounds that may call tools and a last one that may not,
// each tool result checked against the data tiers the route's models may
// receive before it joins the conversation. A card the route's models may not
// receive is withheld, and the model is told so.
//
// The question is the owner's own words, which may carry amounts or holdings,
// so it is T0 like a tool's result (D-206): a route whose models may not
// receive T0 is refused by the router before anything is sent. The same goes
// for the earlier turns of a conversation (D-224) that r carries (withHistory),
// which go in the question's message as a transcript the browser sent, never
// as the model's own turns.
func (a *modelAnswerer) ask(r *http.Request, sess session, question string) (answerCard, error) {
	card, _, err := a.converse(r, sess, question)
	return card, err
}

// converse is ask with the conversation it ran, whose trace the Ask box
// bench reads (RunAsk): the calls the model made, the rounds it took and the
// tokens it used.
func (a *modelAnswerer) converse(r *http.Request, sess session, question string) (answerCard, *askConversation, error) {
	conv := &askConversation{}
	card, err := a.loop(r, sess, question, conv)
	return card, conv, err
}

// loop runs the question's tool loop in conv.
func (a *modelAnswerer) loop(r *http.Request, sess session, question string, conv *askConversation) (answerCard, error) {
	ctx, cancel := context.WithTimeout(r.Context(), a.limits.Deadline)
	defer cancel()
	r = r.WithContext(ctx)
	offered, err := a.offer(ctx, sess)
	if err != nil {
		return a.failure(r, question, err)
	}
	mode := a.opinionsOf(ctx, sess)
	*conv = askConversation{
		a: a, r: r, sess: sess, tiers: startTiers(mode), tools: offered.tools, opinions: mode,
		msgs: []askMessage{
			{Role: roleSystem, Content: withNotice(askSystemPromptFor(a.today(), mode == opinionsOn), offered.notice), Tier: tierInstructions},
			{Role: roleUser, Content: historyMessage(historyOf(r), question), Tier: tierT0},
		},
	}
	for round := 1; round <= a.limits.ToolRounds+1; round++ {
		tools := conv.tools
		final := conv.lastRound(round)
		if final {
			tools = nil
		}
		if conv.tokens >= a.limits.OutputTokens {
			return overBudgetAnswer(question), nil
		}
		reply, err := conv.generate(ctx, tools, final)
		if err != nil {
			return a.failure(r, question, err)
		}
		if len(reply.Calls) == 0 {
			return conv.finish(ctx, question, &reply, final)
		}
		conv.msgs = append(conv.msgs, askMessage{Role: roleAssistant, Content: reply.Content, Calls: reply.Calls, Tier: mostSensitive(conv.tiers)})
		for _, call := range reply.Calls {
			if err := conv.callTool(ctx, call); err != nil {
				return a.failure(r, question, err)
			}
		}
	}
	return unfinishedAnswer(question), nil
}

// startTiers are the data tiers a question holds from its start: its own T0, and
// with opinions on the T1 of the thesis a model writes, which the route was
// checked for (D-229).
func startTiers(mode opinionsState) map[string]bool {
	if mode == opinionsOn {
		return map[string]bool{tierT0: true, tierT1: true}
	}
	return map[string]bool{tierT0: true}
}

// askConversation is one question's conversation with the model: its
// messages, the data tiers they hold, the cards its tool calls produced and
// those withheld.
type askConversation struct {
	a    *modelAnswerer
	r    *http.Request
	sess session
	// tools are the tools the model was told: a market tool is among them only
	// where it can be asked and the route may receive its data (offer).
	tools []askTool
	// opinions is whether the model may give opinions and suggest a thesis in
	// this question (D-225), decided once when it starts.
	opinions opinionsState
	msgs     []askMessage
	// tiers are the data tiers the messages hold so far.
	tiers map[string]bool
	calls int
	// tokens are the output tokens the model has used so far.
	tokens   int64
	used     []answerCard
	withheld []withheldCard
	// cited are the indexes in used of the cards the answer names, in order,
	// and schemaErr why the last reply was not an answer; for the bench.
	cited     []int
	schemaErr error
	invalid   int
	// rounds are the calls made to the model so far, and trace the calls it
	// asked its tools for, in order, for the Ask box bench.
	rounds int
	trace  []askTrace
}

// How a tool call of the model ended, for its trace.
const (
	callRan         = "ran"
	callUnknownTool = "unknown-tool"
	callOverLimit   = "over-limit"
	callBadArgs     = "bad-arguments"
	callReadFailed  = "read-failed"
	callWithheld    = "withheld"
)

// askTrace is one tool call the model asked for: the tool, its arguments as
// the model wrote them, how it ended, and, when it ran, the index of its card
// among those the answer shows.
type askTrace struct {
	Name, Args, Outcome string
	// Card is the index of the card in askConversation.used; -1 when none.
	Card int
}

// lastRound reports whether round is the question's last, which offers no
// tools: past the rounds that may call tools, or once the model has asked for
// as many tool calls as a question runs, since the core refuses a call that
// offers tools past its own cap of tool calls (D-208).
func (c *askConversation) lastRound(round int) bool {
	return round > c.a.limits.ToolRounds || c.calls >= c.a.limits.ToolCalls
}

// generate asks the router for the next message, offering tools and no more
// output tokens than the question has left, and counts the call and its tokens.
// With structured set the message is asked as the structured answer.
func (c *askConversation) generate(ctx context.Context, tools []askTool, structured bool) (askReply, error) {
	ctx, cancel := context.WithTimeout(ctx, askCallTimeout)
	defer cancel()
	c.rounds++
	schema := ""
	if structured {
		schema = askAnswerSchemaJSON
		if c.opinions == opinionsOn {
			schema = askOpinionsSchemaJSON
		}
	}
	reply, err := c.a.model.generate(ctx, c.sess, c.msgs, tools, c.a.limits.OutputTokens-c.tokens, schema)
	if err == nil {
		c.tokens += reply.OutputTokens
	}
	return reply, err
}

// callTool runs one tool call of the model and adds its result to the
// conversation: the card's data when the route's models may receive it, a
// refusal when not, a failure when the tool or its arguments are wrong. It
// returns only an error that ends the question, such as a session that is no
// longer valid.
func (c *askConversation) callTool(ctx context.Context, call askCall) error {
	c.calls++
	tool, ok := c.toolOffered(call.Name)
	if !ok {
		c.addResult(&call, callUnknownTool, answer.ToolFailure("there is no tool called %s", call.Name), tierInstructions)
		return nil
	}
	if c.calls > c.a.limits.ToolCalls {
		c.addResult(&call, callOverLimit, answer.ToolFailure("too many tool calls for one question; answer with what you have"), tierInstructions)
		return nil
	}
	q, err := tool.Query(call.Args, c.a.today())
	if err != nil {
		c.addResult(&call, callBadArgs, answer.ToolFailure("%s", err.Error()), tierInstructions)
		return nil
	}
	toolCtx, cancel := context.WithTimeout(ctx, askToolTimeout)
	defer cancel()
	card, err := c.a.run(c.r.WithContext(toolCtx), c.sess, &q)
	if err != nil {
		if connect.CodeOf(err) == connect.CodeUnauthenticated || ctx.Err() != nil {
			return err
		}
		// What failed is not the model's to see: its result says only that
		// the read did not work.
		c.addResult(&call, callReadFailed, answer.ToolFailure("the data could not be read"), tierInstructions)
		return nil
	}
	return c.admit(ctx, call, &tool, &card)
}

// admit sends the model the card tool made, unless the route's models may not
// receive its data tier together with the tiers already in the conversation, in
// which case it records the withheld card. A card that adds no data, the tier
// calc has (D-228), is never withheld and adds no tier.
func (c *askConversation) admit(ctx context.Context, call askCall, tool *askTool, card *answerCard) error {
	if tool.Tier == tierInstructions { // adds no data, so no tier to permit (D-228)
		c.used = append(c.used, *card)
		c.addResult(&call, callRan, cardResult(card, cardID(len(c.used))), tool.Tier)
		return nil
	}
	tiers := c.tiers
	next := map[string]bool{tool.Tier: true}
	for t := range tiers {
		next[t] = true
	}
	allowed, err := c.a.model.permits(ctx, c.sess, tierList(next))
	if err != nil {
		return err
	}
	if !allowed {
		c.withheld = append(c.withheld, withheldCard{Label: tool.Label, Tier: tool.Tier, Data: tierWords(tool.Tier)})
		c.addResult(&call, callWithheld, answer.ToolFailure("withheld: this model may not receive %s", tierWords(tool.Tier)), tierInstructions)
		return nil
	}
	c.tiers = next
	c.used = append(c.used, *card)
	c.addResult(&call, callRan, cardResult(card, cardID(len(c.used))), tool.Tier)
	return nil
}

// addResult appends the result of call, which ended as outcome, to the
// conversation and to its trace.
func (c *askConversation) addResult(call *askCall, outcome, content, tier string) {
	card := -1
	if outcome == callRan {
		card = len(c.used) - 1
	}
	c.trace = append(c.trace, askTrace{Name: call.Name, Args: call.Args, Outcome: outcome, Card: card})
	c.msgs = append(c.msgs, askMessage{Role: roleTool, Content: content, CallID: call.ID, Tier: tier})
}

// finish ends the question with the model's reply, which called no tool: its
// structured answer when it is one. A reply of a round that offered tools that
// is not one (a model that answers in plain text) is not an answer yet: the box
// asks for it once, in a round without tools whose format is the answer's. A
// reply that is not a valid answer in that round, or any round, gets one retry
// with the reason, and a second failure ends the question as a card that says
// the model did not reply in the form the box needs (askSchemaFailure).
func (c *askConversation) finish(ctx context.Context, question string, reply *askReply, final bool) (answerCard, error) {
	ans, err := c.parse(reply.Content)
	if err == nil {
		return c.answered(question, &ans, reply.Model), nil
	}
	if final {
		c.invalid++
		c.schemaErr = err
	}
	// A reply that was already the final round's has only the retry left.
	attempts := 2
	if final {
		c.retry(reply.Content, err)
		attempts = 1
	} else {
		c.msgs = append(c.msgs, finalInstruction(reply.Content, mostSensitive(c.tiers))...)
	}
	for attempt := range attempts {
		if c.tokens >= c.a.limits.OutputTokens {
			return overBudgetAnswer(question), nil
		}
		next, err := c.generate(ctx, nil, true)
		if err != nil {
			return c.a.failure(c.r, question, err)
		}
		ans, perr := c.parse(next.Content)
		if perr == nil {
			return c.answered(question, &ans, next.Model), nil
		}
		c.schemaErr = perr
		c.invalid++
		if attempt < attempts-1 {
			c.retry(next.Content, perr)
		}
	}
	return askSchemaFailure(question), nil
}

// retry adds the model's reply that was not an answer and the reason, so its
// next reply can mend it. The reason is fixed words and never the reply.
func (c *askConversation) retry(content string, why error) {
	if strings.TrimSpace(content) != "" {
		c.msgs = append(c.msgs, askMessage{Role: roleAssistant, Content: content, Tier: mostSensitive(c.tiers)})
	}
	c.msgs = append(c.msgs, askMessage{Role: roleUser, Content: retryText(why), Tier: tierInstructions})
}

// finalInstruction is what the final round adds to the conversation after the
// model's reply that was not an answer. A reply with text is kept as an
// assistant message and asked to be put into the schema as it is (finalText). A
// blank reply, as when the model stopped after a tool's result with nothing to
// say, has nothing to restate: no empty assistant message is sent, and the
// instruction asks for the answer from the cards (finalAnswerText).
func finalInstruction(content, tier string) []askMessage {
	if strings.TrimSpace(content) == "" {
		return []askMessage{{Role: roleUser, Content: finalAnswerText, Tier: tierInstructions}}
	}
	return []askMessage{
		{Role: roleAssistant, Content: content, Tier: tier},
		{Role: roleUser, Content: finalText, Tier: tierInstructions},
	}
}

// answered is the answer card of a valid structured answer: its text, the kind,
// the cards it names among those it read, in the order it names them, the
// suggestions and the candidates, and the cards the model was refused.
func (c *askConversation) answered(question string, a *structuredAnswer, model string) answerCard {
	text := a.Text
	if utf8.RuneCountInString(text) > maxModelAnswerRunes {
		text = string([]rune(text)[:maxModelAnswerRunes]) + "…"
	}
	card := answerCard{Question: question, Text: text, Model: model, Kind: a.Kind, Withheld: c.withheld, Opinions: c.opinions == opinionsOn}
	seen := map[string]bool{}
	for _, id := range a.Cards {
		n, _ := cardNumber(id)
		if !seen[id] {
			seen[id] = true
			card.Used = append(card.Used, c.used[n-1])
			c.cited = append(c.cited, n-1)
		}
	}
	switch a.Kind {
	case answerKindClarify:
		card.Candidates = a.Candidates
	case answerKindRefuse:
		// The commands are the box's own, never the model's (D-194).
		card.Suggestions = refusalSuggestions(c.a.today())
		if c.opinions == opinionsIneligible {
			card.OpinionsNote = opinionsIneligibleNote
		}
	case answerKindThesis:
		card.Thesis = cardOfThesis(a.Thesis)
	}
	return card
}

// parse reads a reply as a structured answer of this question and vets what it
// names against what the model read: parseStructuredAnswer's checks, then the
// candidates of a clarifying answer.
func (c *askConversation) parse(content string) (structuredAnswer, error) {
	opinions := c.opinions == opinionsOn
	a, err := parseAnswer(content, len(c.used), opinions)
	if err != nil {
		return structuredAnswer{}, err
	}
	if opinions {
		if err := a.checkThesis(c.used); err != nil {
			return structuredAnswer{}, err
		}
	}
	if a.Kind == answerKindClarify {
		a.Candidates = readNames(a.Candidates, c.used)
		if len(a.Candidates) == 0 {
			return structuredAnswer{}, errAnswerNoChoices
		}
	}
	return a, nil
}

// readNames returns the candidates that a card the model read names, in their
// order: a candidate is a name the person can choose, so one no card holds, which
// the model made up, is dropped (a clarifying answer left with none is no
// answer). A name matches without regard to case, in a card's title, text, or any
// of its rows' labels and details.
func readNames(candidates []string, cards []answerCard) []string {
	var haystack strings.Builder
	for i := range cards {
		haystack.WriteString(strings.ToLower(cards[i].Title + "\n" + cards[i].Text))
		for _, row := range cards[i].Rows {
			haystack.WriteString("\n" + strings.ToLower(row.Label+"\n"+row.Detail))
		}
		haystack.WriteString("\n")
	}
	text := haystack.String()
	var out []string
	for _, name := range candidates {
		if n := strings.ToLower(strings.TrimSpace(name)); n != "" && strings.Contains(text, n) {
			out = append(out, name)
		}
	}
	return out
}

// tierList returns the tiers of set in tierOrder.
func tierList(set map[string]bool) []string {
	var out []string
	for _, t := range tierOrder() {
		if set[t] {
			out = append(out, t)
		}
	}
	return out
}

// failure turns an error that ended a question into its answer: an error of
// the person's own session goes up to the page, which sends them to log in;
// every other one is a card that says what to do, with the commands the box
// still understands. It logs the failing call's Connect code only, never the
// question or any answer (GR-12).
func (a *modelAnswerer) failure(r *http.Request, question string, err error) (answerCard, error) {
	code := connect.CodeOf(err)
	if card, ok := refusedByAGuard(question, err, a.clock()); ok {
		return card, nil
	}
	switch {
	case code == connect.CodeUnauthenticated:
		return answerCard{}, err
	case r.Context().Err() != nil && !errors.Is(r.Context().Err(), context.DeadlineExceeded):
		return answerCard{}, err // the person left
	case code == connect.CodeFailedPrecondition:
		// The switch or the toggle went off, or the route was cleared, since
		// the box last looked: it behaves as it does with no model.
		return unknownAnswer(question), nil
	case code == connect.CodePermissionDenied:
		return modelCard(question, "No model may see this question",
			"A question may carry amounts or holdings, so it is T0 data, and the owner has not allowed any model on the Ask box's route to receive T0. Nothing was sent. The box's commands still answer from your own record."), nil
	case code == connect.CodeUnavailable, code == connect.CodeDeadlineExceeded, errors.Is(err, context.DeadlineExceeded):
		return modelCard(question, "The model didn't answer",
			"Every model on the route was down or too slow. Try again in a moment; the commands answer from your own record."), nil
	}
	a.log.WarnContext(r.Context(), "ask model call failed", "code", code.String())
	return modelCard(question, "The model couldn't answer",
		"Something went wrong asking it. The commands answer from your own record."), nil
}

// askFromTheBoxAnswer is the answer to a question for the model that came by
// GET, a link or a form without the page's script, rather than the Ask box's
// POST: nothing is checked, counted or sent, and the person is told to ask it
// in the box.
func askFromTheBoxAnswer(question string) answerCard {
	return modelCard(question, "Ask this from the box",
		"A question for the model is sent only from the Ask box on this page, so that a link or another page can't ask it in your name. "+
			"Type it in the box above and press Ask. The commands answer from a link too.")
}

// askSchemaFailure is the answer of a model whose reply, after the retry, is not
// the structured answer the box draws from.
func askSchemaFailure(question string) answerCard {
	return modelCard(question, "The model couldn't answer",
		"It didn't reply in the form the box needs. Try again, or use a command: they answer from your own record.")
}

// overBudgetAnswer is the answer of a model that spent the question's output
// tokens on tool calls.
func overBudgetAnswer(question string) answerCard {
	return modelCard(question, "The model didn't finish",
		"It used up the words one question may take before it answered. Ask something narrower, or use a command.")
}

// unfinishedAnswer is the answer of a model that kept asking for tools
// through the last round, which offers none.
func unfinishedAnswer(question string) answerCard {
	return modelCard(question, "The model didn't finish",
		"It kept asking for more data than one question may read. Ask something narrower, or use a command.")
}

// modelCard is a card about the model that lists the commands the box
// understands.
func modelCard(question, title, text string) answerCard {
	return answerCard{Question: question, Title: title, Text: text, Help: answer.KnownCommands(), Source: "The model gave no answer"}
}

// routedAnswerer is the Ask box's answerer (D-203): the fixed commands
// answer themselves, at once; with a model configured anything else goes to
// the model; without one it gets the commands the box understands, as it
// did before there was a model.
type routedAnswerer struct {
	commands commandAnswerer
	model    *modelAnswerer
	today    func() kernel.Date
	log      *slog.Logger
	// turnstile is the check a question to the model passes first (D-208); nil
	// is none.
	turnstile *turnstileCheck
}

// boxAnswersItself reports whether the box answers question on today without its
// model (D-203): it is one of the fixed commands, or it is empty or longer than
// a model is asked, so it gets the commands the box understands.
func boxAnswersItself(question string, today kernel.Date) bool {
	if _, isCommand := answer.Parse(question, today); isCommand {
		return true
	}
	q := answer.NormalizeQuestion(question)
	return q == "" || utf8.RuneCountInString(q) > maxModelQuestionRunes
}

// answer answers question with its command, or with the model.
func (a routedAnswerer) answer(r *http.Request, sess session, question string) (answerCard, error) {
	if a.model == nil {
		return a.commands.answer(r, sess, question)
	}
	if boxAnswersItself(question, a.today()) {
		return a.commands.answer(r, sess, question)
	}
	ok, err := a.model.model.available(r.Context(), sess)
	if err != nil {
		if connect.CodeOf(err) == connect.CodeUnauthenticated {
			return answerCard{}, fmt.Errorf("asking whether the Ask box has a model: %w", err)
		}
		// Without an answer the box behaves as it does with no model.
		a.log.WarnContext(r.Context(), "ask model check failed", "code", connect.CodeOf(err).String())
		return a.commands.answer(r, sess, question)
	}
	if !ok {
		return a.commands.answer(r, sess, question)
	}
	if r.Method != http.MethodPost {
		// Only the box's own POST, which the same-origin check covers, may
		// spend a question to the model: a link or a GET from another page of
		// the same site must not (the session cookie is SameSite=Strict, which
		// a sibling host on the same site still gets).
		return askFromTheBoxAnswer(question), nil
	}
	card, stopped, admitted, err := a.guard(r, sess, question)
	if stopped || err != nil {
		return card, err
	}
	card, err = a.model.ask(r.WithContext(withAskTicket(r.Context(), admitted.ticket)), sess, question)
	if err == nil {
		card.pass = admitted.pass
	}
	return card, err
}

// askAdmitted is what a question that goes on to the model takes from its
// guard: the Turnstile pass cookie to set, and the core's admission ticket,
// which every call of its loop presents (D-208).
type askAdmitted struct {
	pass   *http.Cookie
	ticket string
}

// askTicketKey is the context key of a question's admission ticket.
type askTicketKey struct{}

// withAskTicket returns ctx carrying the admission ticket of the question it
// asks.
func withAskTicket(ctx context.Context, ticket string) context.Context {
	return context.WithValue(ctx, askTicketKey{}, ticket)
}

// askTicketOf returns the admission ticket ctx carries, "" for none.
func askTicketOf(ctx context.Context) string {
	if ticket, ok := ctx.Value(askTicketKey{}).(string); ok {
		return ticket
	}
	return ""
}

// checked runs the Turnstile check, when the installation has one: the card that
// says why the question stops, and true, or false for one that goes on, with the
// pass cookie the response sets for one that does (D-208). A question from a
// session with a valid pass (usePass) goes on with no token and no call to
// Cloudflare, and its pass is renewed; any other is checked on the token the
// widget put in its request, and a pass is issued when it passes. A pass that
// fails to verify is no error: the question is checked as if it had none, and the
// no-token card sends the page to run the check. It comes before the core counts
// the question, so a bot that passes no check spends no one's allowance.
func (a routedAnswerer) checked(r *http.Request, sess session, question string) (answerCard, bool, *http.Cookie) {
	if a.turnstile == nil {
		return answerCard{}, false, nil
	}
	id := sess.Described.GetId()
	if checkedAt, ok := a.turnstile.usePass(r, id); ok {
		a.turnstile.log.InfoContext(r.Context(), "turnstile checked a question", "verdict", verdictPass, "path", labelNone)
		return answerCard{}, false, a.turnstile.issue(id, checkedAt)
	}
	outcome := a.turnstile.verify(r.Context(), askValue(r, turnstileField), clientAddress(r), r.Host)
	// The verdict and the path that made the token, both fixed words: nothing the browser typed is logged.
	a.turnstile.log.InfoContext(r.Context(), "turnstile checked a question",
		"verdict", outcome.verdict.String(), "path", checkPath(askValue(r, checkPathField)))
	if card, stopped := turnstileAnswer(question, outcome); stopped {
		return card, true, nil
	}
	return answerCard{}, false, a.turnstile.issue(id, a.turnstile.now())
}

// guard runs what stands before a question that goes to the model (D-208): the
// check that a person is asking, then the core counts it, once, before the first call of its loop, against its budget
// for the day and its limits per session and per address. It returns the card
// that says why the question stops, and true, or false for one that goes on;
// an error ends the request, as a session that is no longer valid does. For a
// question that goes on it also returns the pass cookie to set, which the core's
// refusal withholds: the pass is renewed by a question that reaches the model.
// A question that goes on also gets the core's admission ticket.
func (a routedAnswerer) guard(r *http.Request, sess session, question string) (answerCard, bool, askAdmitted, error) {
	card, stopped, pass := a.checked(r, sess, question)
	if stopped {
		return card, true, askAdmitted{}, nil
	}
	adm, err := a.model.model.admit(r.Context(), sess, clientAddress(r))
	if err != nil {
		if connect.CodeOf(err) == connect.CodeUnauthenticated {
			return answerCard{}, true, askAdmitted{}, fmt.Errorf("admitting a question to the model: %w", err)
		}
		a.log.WarnContext(r.Context(), "ask admission failed", "code", connect.CodeOf(err).String())
		return modelCard(question, "The model couldn't be checked",
			"The box couldn't confirm that the model may answer now. Try again in a moment; the commands answer from your own record."), true, askAdmitted{}, nil
	}
	card, refused := admissionAnswer(question, adm, a.model.clock())
	if refused {
		return card, true, askAdmitted{}, nil
	}
	return card, false, askAdmitted{pass: pass, ticket: adm.Ticket}, nil
}

// askHasModel reports whether the Ask box has a model for sess, so the box
// can say where a question beyond its commands goes. It is false without a
// model client and when the core can't say: the box then claims nothing it
// can't keep.
func (s *server) askHasModel(r *http.Request, sess session) bool {
	if s.askModel == nil {
		return false
	}
	ok, err := s.askModel.available(r.Context(), sess)
	if err != nil {
		s.log.WarnContext(r.Context(), "ask model check failed", "code", connect.CodeOf(err).String())
		return false
	}
	return ok
}
