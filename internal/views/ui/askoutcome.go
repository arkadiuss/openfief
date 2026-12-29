package ui

import (
	"time"

	"github.com/arkadiuss/openfief/internal/views/app/answer"
	modelsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1"
	thesisv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/thesis/v1"
)

// The kinds of a model's answer, as the page's template names them.
const (
	answerKindAnswer  = "answer"
	answerKindClarify = "clarify"
	answerKindRefuse  = "refuse"
	answerKindThesis  = "thesis"
)

// modelAnswerCard is the card of a question the model answered, as the core
// returned it.
func modelAnswerCard(question string, m *modelsv1.AskQuestionResponse) answerCard {
	card := answerCard{
		Question: question, Text: m.GetText(), Model: m.GetModel(), Served: servedFrom(m.GetBaseUrl(), m.GetHosts()), Kind: answerKind(m.GetKind()),
		Candidates: m.GetCandidates(), Suggestions: m.GetSuggestions(), Thesis: cardOfThesis(m.GetThesis()),
		Opinions: m.GetOpinions() == modelsv1.AskOpinions_ASK_OPINIONS_ON,
	}
	if card.Kind == answerKindRefuse && m.GetOpinions() == modelsv1.AskOpinions_ASK_OPINIONS_ROUTE_INELIGIBLE {
		card.OpinionsNote = opinionsIneligibleNote
	}
	for _, c := range m.GetCards() {
		card.Used = append(card.Used, usedCard(c))
	}
	for _, w := range m.GetWithheld() {
		card.Withheld = append(card.Withheld, withheldCard{Label: w.GetLabel(), Tier: w.GetTier(), Data: w.GetData()})
	}
	return card
}

// answerKind is the kind of a model's answer; one this page doesn't know is
// shown as a plain answer.
func answerKind(k modelsv1.AskAnswerKind) string {
	switch k {
	case modelsv1.AskAnswerKind_ASK_ANSWER_KIND_CLARIFY:
		return answerKindClarify
	case modelsv1.AskAnswerKind_ASK_ANSWER_KIND_REFUSE:
		return answerKindRefuse
	case modelsv1.AskAnswerKind_ASK_ANSWER_KIND_THESIS:
		return answerKindThesis
	case modelsv1.AskAnswerKind_ASK_ANSWER_KIND_ANSWER, modelsv1.AskAnswerKind_ASK_ANSWER_KIND_UNSPECIFIED:
	}
	return answerKindAnswer
}

// usedCard is a card the model's answer names, with its links as this UI's
// pages.
func usedCard(c *modelsv1.AskCard) answerCard {
	out := answerCard{Title: c.GetTitle(), Text: c.GetText()}
	if href := pageHref(c.GetLink()); href != "" {
		out.Link = &answerLink{Href: href, Text: c.GetLink().GetText()}
	}
	for _, r := range c.GetRows() {
		out.Rows = append(out.Rows, answerRow{Label: r.GetLabel(), Detail: r.GetDetail(), Figure: r.GetFigure(), Href: pageHref(r.GetLink())})
	}
	return out
}

// pageHref is the address of the page a link names, "" for no link and for a
// page this UI doesn't have.
func pageHref(l *modelsv1.AskLink) string {
	var links pageLinks
	href, ok := map[modelsv1.AskPage]func(string) string{
		modelsv1.AskPage_ASK_PAGE_INBOX:       func(string) string { return links.Inbox() },
		modelsv1.AskPage_ASK_PAGE_INBOX_ITEM:  inboxItemPath,
		modelsv1.AskPage_ASK_PAGE_PLUGINS:     func(string) string { return links.Plugins() },
		modelsv1.AskPage_ASK_PAGE_ACCOUNT:     links.Account,
		modelsv1.AskPage_ASK_PAGE_SLEEVE:      links.Sleeve,
		modelsv1.AskPage_ASK_PAGE_INSTRUMENT:  links.Instrument,
		modelsv1.AskPage_ASK_PAGE_ALLOCATION:  links.Allocation,
		modelsv1.AskPage_ASK_PAGE_OVERVIEW:    links.Overview,
		modelsv1.AskPage_ASK_PAGE_PERFORMANCE: links.PerformanceChart,
	}[l.GetPage()]
	if !ok {
		return ""
	}
	return href(l.GetArgument())
}

// horizonKey is how the form that saves a thesis spells a horizon.
func horizonKey(h thesisv1.Horizon) string {
	if h == thesisv1.Horizon_HORIZON_SHORT_TERM {
		return horizonShortTerm
	}
	return horizonLongTerm
}

// reachedTheModel reports whether a question that ended with o, and no answer,
// went as far as the model: the ones the core stopped before it did not, and
// don't renew a Turnstile pass (D-208).
func reachedTheModel(o modelsv1.AskOutcome) bool {
	switch o {
	case modelsv1.AskOutcome_ASK_OUTCOME_NO_MODEL, modelsv1.AskOutcome_ASK_OUTCOME_NOT_ADMITTED, modelsv1.AskOutcome_ASK_OUTCOME_BUDGET_SPENT,
		modelsv1.AskOutcome_ASK_OUTCOME_SESSION_LIMIT, modelsv1.AskOutcome_ASK_OUTCOME_ADDRESS_LIMIT, modelsv1.AskOutcome_ASK_OUTCOME_UNSPECIFIED:
		return false
	case modelsv1.AskOutcome_ASK_OUTCOME_ANSWERED, modelsv1.AskOutcome_ASK_OUTCOME_BUSY, modelsv1.AskOutcome_ASK_OUTCOME_MODEL_DOWN,
		modelsv1.AskOutcome_ASK_OUTCOME_TIER_DENIED, modelsv1.AskOutcome_ASK_OUTCOME_BAD_FORM, modelsv1.AskOutcome_ASK_OUTCOME_OUT_OF_TOKENS,
		modelsv1.AskOutcome_ASK_OUTCOME_UNFINISHED, modelsv1.AskOutcome_ASK_OUTCOME_FAILED:
	}
	return true
}

// outcomeCard is the card of a question that ended without an answer: what
// happened and what the person can do, in the box's own words. A question that
// found no model gets the commands the box understands, as it does without one.
func outcomeCard(question string, m *modelsv1.AskQuestionResponse, now time.Time) answerCard {
	resets := resetsPhrase(resetsAt(m), now)
	switch m.GetOutcome() {
	case modelsv1.AskOutcome_ASK_OUTCOME_NO_MODEL:
		return unknownAnswer(question)
	case modelsv1.AskOutcome_ASK_OUTCOME_BUDGET_SPENT:
		return modelCard(question, "The day's budget for the model is used up",
			"The installation sets a limit on what the model may cost in a day, and today's is spent. It starts over "+
				resets+". Until then the commands still answer from your own record.")
	case modelsv1.AskOutcome_ASK_OUTCOME_SESSION_LIMIT:
		return modelCard(question, "You've asked the model enough for now",
			"This session has used the questions it may ask the model in the hour or the day. You can ask it again "+
				resets+". The commands still answer from your own record.")
	case modelsv1.AskOutcome_ASK_OUTCOME_ADDRESS_LIMIT:
		return modelCard(question, "Too many questions from your network",
			"Your network address has used the questions it may ask the model in the hour or the day, from every session on it. "+
				"You can ask it again "+resets+". The commands still answer from your own record.")
	case modelsv1.AskOutcome_ASK_OUTCOME_BUSY:
		return modelCard(question, "The model is busy",
			"Other questions are using it right now. Try again in a few seconds; the commands still answer from your own record.")
	case modelsv1.AskOutcome_ASK_OUTCOME_NOT_ADMITTED, modelsv1.AskOutcome_ASK_OUTCOME_UNSPECIFIED:
		return modelCard(question, "The model couldn't be checked",
			"The box couldn't confirm that the model may answer now. Try again in a moment; the commands answer from your own record.")
	case modelsv1.AskOutcome_ASK_OUTCOME_ANSWERED, modelsv1.AskOutcome_ASK_OUTCOME_MODEL_DOWN, modelsv1.AskOutcome_ASK_OUTCOME_TIER_DENIED,
		modelsv1.AskOutcome_ASK_OUTCOME_BAD_FORM, modelsv1.AskOutcome_ASK_OUTCOME_OUT_OF_TOKENS, modelsv1.AskOutcome_ASK_OUTCOME_UNFINISHED,
		modelsv1.AskOutcome_ASK_OUTCOME_FAILED:
	}
	return modelFailureCard(question, m.GetOutcome())
}

// modelFailureCard is the card of a question that reached the model and got no
// answer.
func modelFailureCard(question string, o modelsv1.AskOutcome) answerCard {
	known := map[modelsv1.AskOutcome]struct{ title, text string }{
		modelsv1.AskOutcome_ASK_OUTCOME_TIER_DENIED: {
			"No model may see this question",
			"A question may carry amounts or holdings, so it is T0 data, and the owner has not allowed any model on the Ask box's route to receive T0. Nothing was sent. The box's commands still answer from your own record.",
		},
		modelsv1.AskOutcome_ASK_OUTCOME_MODEL_DOWN: {
			"The model didn't answer",
			"Every model on the route was down or too slow. Try again in a moment; the commands answer from your own record.",
		},
		modelsv1.AskOutcome_ASK_OUTCOME_BAD_FORM: {
			"The model couldn't answer",
			"It didn't reply in the form the box needs. Try again, or use a command: they answer from your own record.",
		},
		modelsv1.AskOutcome_ASK_OUTCOME_OUT_OF_TOKENS: {
			"The model didn't finish",
			"It used up what it may write for one question before it answered. A model's hidden thinking counts too, so a simple question can end this way. " +
				"Whoever runs this OpenFief can turn the model's thinking off or raise the limit. The commands still answer from your own record.",
		},
		modelsv1.AskOutcome_ASK_OUTCOME_UNFINISHED: {
			"The model didn't finish",
			"It kept asking for more data than one question may read. Ask something narrower, or use a command.",
		},
	}
	if w, ok := known[o]; ok {
		return modelCard(question, w.title, w.text)
	}
	return modelCard(question, "The model couldn't answer", "Something went wrong asking it. The commands answer from your own record.")
}

// resetsAt is when the limit of a refused question ends, the zero time when the
// core named none.
func resetsAt(m *modelsv1.AskQuestionResponse) time.Time {
	if t := m.GetResetsAt(); t.IsValid() {
		return t.AsTime()
	}
	return time.Time{}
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

// modelCard is a card about the model that lists the commands the box
// understands.
func modelCard(question, title, text string) answerCard {
	return answerCard{Question: question, Title: title, Text: text, Help: answer.KnownCommands(), Source: "The model gave no answer"}
}
