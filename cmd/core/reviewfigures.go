package main

import (
	"context"
	"errors"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/views"
)

// reviewFigures answers orchestration's figures of a fief with what the fief's page shows of it, by the
// same code, so that the page and a review's records can't disagree (D-320).
type reviewFigures struct{ pages *fiefPages }

var _ orchestrationapp.Figures = reviewFigures{}

// errNotValued reports a value whose reading failed; the page's code has logged why.
var errNotValued = errors.New("the fief couldn't be valued")

// Figures returns the fief's value and holdings as its page has them now.
func (f reviewFigures) Figures(ctx context.Context, fief fiefs.ID) (orchestrationapp.ReviewRecords, error) {
	r, err := f.pages.fiefs.Read(ctx, fief)
	if err != nil {
		f.pages.logUnread(ctx, err)
		return orchestrationapp.ReviewRecords{}, err //nolint:wrapcheck // the store says what it did
	}
	shown := fiefView(&r)
	f.pages.value(ctx, &r, &shown)
	return recordedFigures(&shown)
}

// recordedInstrument names in as a review's records do, and no instrument by nothing.
func recordedInstrument(in ledger.Instrument) orchestrationapp.Instrument {
	if in == (ledger.Instrument{}) {
		return orchestrationapp.Instrument{}
	}
	return orchestrationapp.Instrument{ISIN: in.ISIN.String(), Symbol: in.Symbol}
}

// recordedFigures copies the figures of a fief's page into a review's records.
func recordedFigures(shown *views.Fief) (orchestrationapp.ReviewRecords, error) {
	var out orchestrationapp.ReviewRecords
	if shown.DrawdownLimit != nil {
		out.DrawdownLimit = *shown.DrawdownLimit
	}
	for _, h := range shown.Holdings {
		out.Holdings = append(out.Holdings, orchestrationapp.RecordedHolding{Instrument: recordedInstrument(h.Instrument), Units: h.Quantity, Cost: h.Cost})
	}
	if v := shown.Latest; v != nil {
		out.Value = &orchestrationapp.RecordedValue{Value: v.Value, Peak: v.Peak, PricedOn: v.Oldest, ByOldPrices: shown.Value == nil}
		out.Fall = &v.Fall
	}
	if u := shown.Unvalued; u != nil {
		out.ValueUnknown = orchestrationapp.Unknown{Why: u.Why, Instrument: recordedInstrument(u.Instrument)}
		if u.Why == views.FiefValueFailed {
			return out, errNotValued
		}
	}
	return out, nil
}
