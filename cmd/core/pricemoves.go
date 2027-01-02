package main

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
)

var (
	_ orchestrationapp.Lists  = (*fiefLists)(nil)
	_ orchestrationapp.Closes = (*movedCloses)(nil)
)

// fiefLists tell orchestration what is on each fief's list: the instruments its rules name.
type fiefLists struct{ fiefs fiefScope }

// List returns them.
func (l *fiefLists) List(ctx context.Context, fief fiefs.ID) ([]orchestrationapp.Instrument, error) {
	rules, err := l.fiefs.RuleSet(ctx, fief)
	if err != nil {
		return nil, fmt.Errorf("reading the fief's rules: %w", err)
	}
	if inForce := rules.InForce(); inForce != nil {
		return nil, fmt.Errorf("reading the fief's rules: %w", inForce)
	}
	spec := rules.Rules.Spec()
	out := make([]orchestrationapp.Instrument, 0, len(spec.Instruments))
	for _, in := range spec.Instruments {
		out = append(out, orchestrationapp.Instrument{ISIN: in.ISIN.String(), Symbol: in.Symbol})
	}
	return out, nil
}

// movedCloses tell orchestration an instrument's stored closes, and which of them are
// disputed (D-112).
type movedCloses struct{ closes *closePrices }

// movesWithin is how many days after the first asked for the closes are read: what a move is
// judged on is at most a few days old.
const movesWithin = 31

// Closes returns those from the day from on, with the latest before it.
func (m *movedCloses) Closes(ctx context.Context, in orchestrationapp.Instrument, from kernel.Date) ([]orchestration.DayClose, error) {
	name := in.ISIN + "/" + in.Symbol
	stored, err := m.closes.prices.PricesValuing(ctx, name, from, from.AddDays(movesWithin))
	if err != nil {
		return nil, fmt.Errorf("the stored closes: %w", err)
	}
	if len(stored) == 0 {
		return nil, nil
	}
	disputed, err := m.closes.DisputedDays(ctx, []string{name}, stored[0].Date)
	if err != nil {
		return nil, err
	}
	out := make([]orchestration.DayClose, 0, len(stored))
	for i := range stored {
		p := &stored[i]
		out = append(out, orchestration.DayClose{Day: p.Date, Price: p.Close, Disputed: disputed[name][p.Date]})
	}
	return out, nil
}
