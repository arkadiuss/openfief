package ui

import (
	"encoding/json"
	"strings"

	"github.com/arkadiuss/openfief/internal/views/app/answer"
)

// The Ask box holds a conversation (D-224). It lives only in the browser tab,
// which sends the earlier turns with each question; the page passes them on to
// the core, capped (answer.CapTurns), and neither keeps nor logs any of it
// (D-203, GR-12).
const (
	// maxHistoryCardRows is how many of a card's rows its summary keeps: the
	// summary holds the card's title, text and first rows, never its HTML.
	maxHistoryCardRows = 5
	// maxAskBody caps the body of a question's request, history included; a
	// request over it is refused.
	maxAskBody = 64 << 10
	// historyField is the form field that carries the earlier turns, as JSON.
	historyField = "history"
)

// askTurn is one earlier turn of the conversation as the browser sends it.
type askTurn = answer.Turn

// parseHistory reads the history field: a JSON array of turns, capped
// (answer.CapTurns). Text that is not that array is dropped whole, and the question
// is then asked on its own.
func parseHistory(raw string) []askTurn {
	if strings.TrimSpace(raw) == "" || len(raw) > maxAskBody {
		return nil
	}
	var turns []askTurn
	dec := json.NewDecoder(strings.NewReader(raw))
	if err := dec.Decode(&turns); err != nil || dec.More() {
		return nil
	}
	return answer.CapTurns(turns)
}

// turnOf returns the turn a card adds to the conversation: its question, the
// answer's text and the compact summaries of the cards it shows. It reports
// false for a card that is no answer to remember: the model's failure, a check
// that is still needed, and the commands the box lists for a question it does
// not understand.
func turnOf(card *answerCard) (askTurn, bool) {
	if card.Source != "" || card.CheckNeeded || len(card.Help) > 0 {
		return askTurn{}, false
	}
	t := askTurn{Question: card.Question}
	if card.Model != "" {
		t.Answer = card.Text
		if card.Thesis != nil {
			t.Answer = strings.TrimSpace(card.Text + " " + card.Thesis.summary())
		}
		for i := range card.Used {
			t.Cards = append(t.Cards, cardSummary(&card.Used[i]))
		}
	} else {
		t.Answer = strings.TrimSpace(card.Title + ". " + card.Text)
		t.Cards = []string{cardSummary(card)}
	}
	capped := answer.CapTurns([]askTurn{t})
	if len(capped) == 0 {
		return askTurn{}, false
	}
	return capped[0], true
}

// cardSummary is a card in one line: its title, its text and its first rows as
// label, detail and figure.
func cardSummary(c *answerCard) string {
	parts := []string{c.Title, c.Text}
	for i, row := range c.Rows {
		if i == maxHistoryCardRows {
			break
		}
		parts = append(parts, strings.TrimSpace(row.Label+" "+row.Detail+" "+row.Figure))
	}
	var kept []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, "; ")
}

// turnData is the turn a card adds, as the JSON the page keeps with the answer
// (data-turn) and sends back with the next question; empty for a card that adds
// none.
func turnData(card *answerCard) string {
	t, ok := turnOf(card)
	if !ok {
		return ""
	}
	out, err := json.Marshal(t)
	if err != nil {
		return ""
	}
	return string(out)
}
