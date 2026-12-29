package ui

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"

	modelsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1"
)

// TestOutcomeCardSaysWhyTheModelGaveNoAnswer checks the card of every way a
// question ends without an answer, and which of them went as far as the model.
func TestOutcomeCardSaysWhyTheModelGaveNoAnswer(t *testing.T) {
	t.Parallel()
	tests := []struct {
		outcome     modelsv1.AskOutcome
		wantTitle   string
		wantReached bool
	}{
		{modelsv1.AskOutcome_ASK_OUTCOME_UNSPECIFIED, "The model couldn't be checked", false},
		{modelsv1.AskOutcome_ASK_OUTCOME_NOT_ADMITTED, "The model couldn't be checked", false},
		{modelsv1.AskOutcome_ASK_OUTCOME_NO_MODEL, "I can't answer that yet", false},
		{modelsv1.AskOutcome_ASK_OUTCOME_BUDGET_SPENT, "The day's budget for the model is used up", false},
		{modelsv1.AskOutcome_ASK_OUTCOME_SESSION_LIMIT, "You've asked the model enough for now", false},
		{modelsv1.AskOutcome_ASK_OUTCOME_ADDRESS_LIMIT, "Too many questions from your network", false},
		{modelsv1.AskOutcome_ASK_OUTCOME_BUSY, "The model is busy", true},
		{modelsv1.AskOutcome_ASK_OUTCOME_MODEL_DOWN, "The model didn't answer", true},
		{modelsv1.AskOutcome_ASK_OUTCOME_TIER_DENIED, "No model may see this question", true},
		{modelsv1.AskOutcome_ASK_OUTCOME_BAD_FORM, "The model couldn't answer", true},
		{modelsv1.AskOutcome_ASK_OUTCOME_OUT_OF_TOKENS, "The model didn't finish", true},
		{modelsv1.AskOutcome_ASK_OUTCOME_UNFINISHED, "The model didn't finish", true},
		{modelsv1.AskOutcome_ASK_OUTCOME_FAILED, "The model couldn't answer", true},
	}
	if want := len(modelsv1.AskOutcome_name) - 1; len(tests) != want {
		t.Errorf("%d outcomes checked, want all %d but the answered one", len(tests), want)
	}
	for _, tt := range tests {
		card := outcomeCard("how much?", &modelsv1.AskQuestionResponse{Outcome: tt.outcome, Text: "ignored", Model: "p/m"}, time.Now())
		if card.Title != tt.wantTitle || card.Question != "how much?" || card.Model != "" || card.Text == "ignored" || len(card.Help) == 0 {
			t.Errorf("%v: card = %+v, want %q with the commands and nothing of a model's", tt.outcome, card, tt.wantTitle)
		}
		if got := reachedTheModel(tt.outcome); got != tt.wantReached {
			t.Errorf("reachedTheModel(%v) = %v, want %v", tt.outcome, got, tt.wantReached)
		}
	}
}

// TestOutOfTokensCardNamesTheThinking checks that a question that ran out of output
// tokens is put down to the model's thinking too and to what the installation can
// change, not to the question.
func TestOutOfTokensCardNamesTheThinking(t *testing.T) {
	t.Parallel()
	card := outcomeCard("how are you?", &modelsv1.AskQuestionResponse{Outcome: modelsv1.AskOutcome_ASK_OUTCOME_OUT_OF_TOKENS}, time.Now())
	if !strings.Contains(card.Text, "thinking counts too") || !strings.Contains(card.Text, "raise the limit") || strings.Contains(card.Text, "narrower") {
		t.Errorf("text = %q, want the thinking and the limit named", card.Text)
	}
}

// TestPageHrefIsTheUIsOwnLink checks that each page the core names is the
// address the box's own commands link to, that a page this UI doesn't know has
// none, and that an argument can't add to the address.
func TestPageHrefIsTheUIsOwnLink(t *testing.T) {
	t.Parallel()
	var links pageLinks
	tests := []struct {
		page modelsv1.AskPage
		arg  string
		want string
	}{
		{modelsv1.AskPage_ASK_PAGE_UNSPECIFIED, "x", ""},
		{modelsv1.AskPage(99), "x", ""},
		{modelsv1.AskPage_ASK_PAGE_INBOX, "", links.Inbox()},
		{modelsv1.AskPage_ASK_PAGE_INBOX_ITEM, "12", links.InboxItem(12)},
		{modelsv1.AskPage_ASK_PAGE_PLUGINS, "", links.Plugins()},
		{modelsv1.AskPage_ASK_PAGE_ACCOUNT, "a-1", links.Account("a-1")},
		{modelsv1.AskPage_ASK_PAGE_SLEEVE, "core", links.Sleeve("core")},
		{modelsv1.AskPage_ASK_PAGE_INSTRUMENT, "XS0000000009", links.Instrument("XS0000000009")},
		{modelsv1.AskPage_ASK_PAGE_ALLOCATION, "currency", links.Allocation("currency")},
		{modelsv1.AskPage_ASK_PAGE_OVERVIEW, "2026-03-31", links.Overview("2026-03-31")},
		{modelsv1.AskPage_ASK_PAGE_PERFORMANCE, "2026-01-01", links.PerformanceChart("2026-01-01")},
	}
	for _, tt := range tests {
		if got := pageHref(&modelsv1.AskLink{Page: tt.page, Argument: tt.arg}); got != tt.want {
			t.Errorf("pageHref(%v, %q) = %q, want %q", tt.page, tt.arg, got, tt.want)
		}
	}
	if got := pageHref(nil); got != "" {
		t.Errorf("no link leads to %q", got)
	}
	for page := range modelsv1.AskPage_name {
		got := pageHref(&modelsv1.AskLink{Page: modelsv1.AskPage(page), Argument: "\"><script>//evil.example"})
		if strings.ContainsAny(got, "\"<>") || strings.HasPrefix(got, "//") || strings.Contains(got, "javascript:") {
			t.Errorf("page %d leads to %q, want an address of this UI alone", page, got)
		}
	}
}

// TestAskBoxWithACoreThatCannotRunTheConversation checks the call to the core
// itself failing (D-231): a core too old to have the call is said to be, one
// that is down or fails gets the card of a model that gave no answer, and an
// ended session goes to the login page. Each keeps the commands and is logged by
// its code alone.
func TestAskBoxWithACoreThatCannotRunTheConversation(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		code connect.Code
		want string
	}{
		{"a core older than the page", connect.CodeUnimplemented, "The core is older than this page"},
		{"a core that is down", connect.CodeUnavailable, "The model didn&#39;t answer"},
		{"a core that took too long", connect.CodeDeadlineExceeded, "The model didn&#39;t answer"},
		{"a core that failed", connect.CodeInternal, "The model couldn&#39;t answer"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var logged strings.Builder
			h := newHarnessLogging(t, slog.New(slog.NewTextHandler(&logged, nil)))
			h.askModel.turnOn("T0", "T2")
			h.askModel.askErr = connect.NewError(tt.code, errSecretDetail)
			rec := h.asks(t, ownerSession, "what is secret-question?")
			wantStatus(t, rec, http.StatusOK)
			wantBody(t, rec, tt.want, "The model gave no answer", `class="ask-help"`, "What needs me")
			wantNoBody(t, rec, "secret-detail", "Answered by")
			if got := logged.String(); strings.Contains(got, "secret") || !strings.Contains(got, "ask model call failed") {
				t.Errorf("log = %q, want the code alone", got)
			}
			wantBody(t, h.asks(t, ownerSession, "allocation by currency"), "Answered from your data · no AI model")
		})
	}
	t.Run("an ended session", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		h.askModel.turnOn("T0", "T2")
		h.askModel.askErr = connect.NewError(connect.CodeUnauthenticated, nil)
		wantStatus(t, h.asks(t, ownerSession, "how much?"), http.StatusUnauthorized)
	})
}

// errSecretDetail is an error whose text must not reach the page or the log.
var errSecretDetail = errors.New("secret-detail")
