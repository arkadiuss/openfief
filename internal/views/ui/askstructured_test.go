package ui

import (
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/ask"
	"github.com/arkadiuss/openfief/internal/modelrouter"
)

func TestTheClientAsksTheSchemaOnlyForTheAnswer(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.askModel.turnOn("T0", "T2")
	h.askModel.say(
		scriptedReply{calls: []modelrouter.ToolCall{toolCall("value", `{}`)}},
		scriptedReply{text: "plain words"},
		scriptedReply{text: answerText("It is 10.", "c1")},
	)
	rec := h.asks(t, ownerSession, "how am I doing?")
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "It is 10.", "Answered by m")
	if diff := cmp.Diff([]string{"", "", ask.Schema(false)}, h.askModel.schemas); diff != "" {
		t.Errorf("response schema of each call (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([][]string{{"allocation", "calc", "performance", "show", "sync_status", "value", "what_needs_me"}, {"allocation", "calc", "performance", "show", "sync_status", "value", "what_needs_me"}, {}},
		[][]string{sortedCopy(h.askModel.toolsSeen(0)), sortedCopy(h.askModel.toolsSeen(1)), h.askModel.toolsSeen(2)}); diff != "" {
		t.Errorf("tools of each call (-want +got):\n%s", diff)
	}
}

// TestAskBoxDrawsEachKindOfAnswer checks the page for the three kinds of the
// model's structured answer: an answer with its cards, a clarifying answer whose
// candidates are choices that ask the box's own show command, and a refusal whose
// suggestions are command chips; and a reply that is no answer, as an error.
func TestAskBoxDrawsEachKindOfAnswer(t *testing.T) {
	t.Parallel()
	t.Run("a clarifying answer draws its candidates as choices", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		h.askModel.turnOn("T0", "T2")
		h.askModel.say(scriptedReply{calls: []modelrouter.ToolCall{toolCall("show", `{"name":"Synthetic"}`)}},
			scriptedReply{text: answerJSON("clarify", "Which fund do you mean?", nil, []string{"Synthetic Fund", "Synthetic brokerage", "Demo <b>Fund</b>"})})
		rec := h.asks(t, ownerSession, "I mean the fund")
		wantStatus(t, rec, http.StatusOK)
		wantBody(t, rec,
			"Which fund do you mean?", "From m", `class="chips ask-choices"`, `aria-label="Which one do you mean"`,
			`href="/?q=Show&#43;Synthetic&#43;Fund#ask"`, `hx-post="/ask" hx-vals="{&#34;q&#34;:&#34;Show Synthetic Fund&#34;}"`, `>Synthetic Fund</a>`, `>Synthetic brokerage</a>`,
		)
		// A name no card the model read holds is dropped, and never drawn.
		wantNoBody(t, rec, `class="chips ask-suggestions"`, "Answered by", "Demo <b>Fund</b>", "Demo &lt;b&gt;Fund")
	})
	t.Run("a refusal draws the box's own commands as chips, not the model's", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		h.askModel.turnOn("T0", "T2")
		h.askModel.say(scriptedReply{text: `{"kind":"refuse","text":"I can only read, so I can't sell anything.","cards":[],"suggestions":["Write me a poem","Allocation by currency"],"candidates":[]}`})
		rec := h.asks(t, ownerSession, "sell everything")
		wantStatus(t, rec, http.StatusOK)
		wantBody(t, rec,
			"I can only read, so I can&#39;t sell anything.", "From m", `class="chips ask-suggestions"`, `aria-label="Commands you can ask instead"`,
			`href="/?q=What&#43;needs&#43;me%3F#ask"`, `hx-post="/ask" hx-vals="{&#34;q&#34;:&#34;Allocation by currency&#34;}"`, `>Allocation by currency</a>`, `>Performance this year</a>`,
		)
		wantNoBody(t, rec, `class="chips ask-choices"`, "Answered by", `class="used-card"`, "Write me a poem")
	})
	t.Run("a refusal's chip is answered by the box itself, at once", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		h.askModel.turnOn("T0", "T2")
		rec := h.asks(t, ownerSession, "Allocation by currency")
		wantStatus(t, rec, http.StatusOK)
		wantBody(t, rec, "Answered from your data · no AI model")
		if n := h.askModel.generated(); n != 0 {
			t.Errorf("the model was asked %d times for a chip", n)
		}
	})
	t.Run("a model that does not reply in the form is an error the page calls could not answer", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		h.askModel.turnOn("T0", "T2")
		h.askModel.say(scriptedReply{text: "plain"}, scriptedReply{text: "plain again"}, scriptedReply{text: "{}"})
		rec := h.asks(t, ownerSession, "how diversified am I?")
		wantStatus(t, rec, http.StatusOK)
		wantBody(t, rec, "The model couldn&#39;t answer", "reply in the form the box needs", "The model gave no answer", "What needs me")
		wantNoBody(t, rec, "Answered by", "From p/m", "plain again")
	})
}
