package ui

import (
	"fmt"
	"strings"

	modelsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1"
)

// The horizons of a thesis suggestion, as the form that saves one spells them.
const (
	horizonLongTerm  = "long_term"
	horizonShortTerm = "short_term"
)

// thesisCard is a thesis suggestion as the page shows it: its fields in words
// and as the form posts them, and whether the owner may save it as a draft.
// Its field names are those of a saved version, so one fragment draws both.
type thesisCard struct {
	Statement    string
	Horizon      string
	HorizonKey   string
	ShortTerm    bool
	Instruments  []string
	Invalidation []string
	Sources      []string
	// CanSave is true when the page can save it: the core serves draft theses
	// and the person is the owner.
	CanSave bool
}

// cardOfThesis returns the card of a thesis the core checked, nil for none.
func cardOfThesis(t *modelsv1.AskThesis) *thesisCard {
	if t == nil {
		return nil
	}
	c := &thesisCard{
		Statement: t.GetStatement(), HorizonKey: horizonKey(t.GetHorizon()), Horizon: "Long-term", Instruments: t.GetInstruments(),
		Invalidation: t.GetInvalidation(), Sources: t.GetSources(),
	}
	if c.HorizonKey == horizonShortTerm {
		c.Horizon, c.ShortTerm = "Short-term", true
	}
	return c
}

// summary is the thesis in one line, as the conversation's history carries it
// for the next question.
func (c *thesisCard) summary() string {
	return fmt.Sprintf("Suggested thesis (%s): %s Instruments: %s. Wrong if: %s Sources: %s",
		c.Horizon, c.Statement, strings.Join(c.Instruments, ", "), strings.Join(c.Invalidation, "; "), strings.Join(c.Sources, "; "))
}

// The words the page says around a thesis suggestion and an opinion.
const (
	// thesisCardNote sits under the suggestion, next to the button that saves it.
	thesisCardNote = "A suggestion from an AI model, not investment advice. It holds no lease size: how much an agent may hold is yours to decide, " +
		"and saving it only keeps the text as a draft on the Theses page."
	// opinionsIneligibleNote is what the box says when the owner turned opinions
	// on and the route is all that keeps them off (D-206, D-225).
	opinionsIneligibleNote = "Opinions are on in Settings, but no model on the Ask box's route is allowed to receive your question and cards (T0), " +
		"a thesis's text (T1) and prices (T2) together, so this answer gives none. Allow one on the Models page."
	// notEvaluatedNote follows the name of a model no run of the eval has
	// covered (D-222), and notEvaluatedForOpinionsNote, with opinions on, of
	// one that has not passed the opinions set on its host (D-225).
	notEvaluatedNote            = "not evaluated by OpenFief"
	notEvaluatedForOpinionsNote = "not evaluated for opinions by OpenFief"
	// notAdviceNote is the sentence every model answer carries (D-222), and with
	// opinions on it is followed by one that says what an opinion is, so the line
	// of D-222 stays whole.
	notAdviceNote         = "Not investment advice."
	opinionsNotAdviceNote = notAdviceNote + " This is an AI model's opinion from your cards and public prices, and it never acts."
)
