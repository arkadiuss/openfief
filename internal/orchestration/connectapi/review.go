package connectapi

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/thesis"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
)

// holdsValues are the contract's answers to whether a thesis holds.
func holdsValues() map[agentv1.ThesisHolds]orchestration.ThesisHolds {
	return map[agentv1.ThesisHolds]orchestration.ThesisHolds{
		agentv1.ThesisHolds_THESIS_HOLDS_YES:    orchestration.ThesisHoldsYes,
		agentv1.ThesisHolds_THESIS_HOLDS_NO:     orchestration.ThesisHoldsNo,
		agentv1.ThesisHolds_THESIS_HOLDS_UNSURE: orchestration.ThesisHoldsUnsure,
	}
}

// reviewOf returns the review r says, and nil for none or for one whose day it looks again
// is no day. An answer the contract doesn't know is empty, which the domain refuses.
func reviewOf(r *agentv1.Review) *orchestration.Review {
	if r == nil {
		return nil
	}
	out := &orchestration.Review{Holds: holdsValues()[r.GetThesisHolds()], Nearest: r.GetNearestInvalidation()}
	for _, c := range r.GetChanges() {
		out.Changes = append(out.Changes, orchestration.ReviewChange{Change: c.GetChange(), Sources: c.GetSources()})
	}
	for _, h := range r.GetHoldings() {
		in := h.GetInstrument()
		out.Holdings = append(out.Holdings, orchestration.ReviewHolding{ISIN: in.GetIsin(), Symbol: in.GetSymbol(), Reason: h.GetReason()})
	}
	for _, i := range r.GetIntentions() {
		out.Intentions = append(out.Intentions, orchestration.ReviewIntention{Intention: i.GetIntention(), WaitsFor: i.GetWaitsFor()})
	}
	if p := r.GetThesisProposal(); p != nil {
		out.Proposal = &orchestration.ThesisProposal{Why: p.GetWhy(), Draft: thesis.Draft{
			Statement: p.GetStatement(), Instruments: p.GetInstruments(), Invalidation: p.GetInvalidation(), Sources: p.GetSources(),
		}}
		for horizon, value := range horizons() {
			if value == p.GetHorizon() {
				out.Proposal.Draft.Horizon = horizon
			}
		}
	}
	if day := r.GetLooksAgain(); day != "" {
		var err error
		if out.LooksAgain, err = kernel.ParseDate(day); err != nil {
			return nil
		}
	}
	return out
}

// writtenReviewProto returns w as the contract says it, nil for none.
func writtenReviewProto(w *app.WrittenReview) *agentv1.WrittenReview {
	if w == nil {
		return nil
	}
	r := &w.Review
	out := &agentv1.Review{NearestInvalidation: r.Nearest}
	for value, holds := range holdsValues() {
		if holds == r.Holds {
			out.ThesisHolds = value
		}
	}
	for _, c := range r.Changes {
		out.Changes = append(out.Changes, &agentv1.ReviewChange{Change: c.Change, Sources: c.Sources})
	}
	for _, h := range r.Holdings {
		out.Holdings = append(out.Holdings, &agentv1.ReviewHolding{Instrument: &agentv1.Instrument{Isin: h.ISIN, Symbol: h.Symbol}, Reason: h.Reason})
	}
	for _, i := range r.Intentions {
		out.Intentions = append(out.Intentions, &agentv1.ReviewIntention{Intention: i.Intention, WaitsFor: i.WaitsFor})
	}
	if !r.LooksAgain.IsZero() {
		out.LooksAgain = r.LooksAgain.String()
	}
	if p := r.Proposal; p != nil {
		d := &p.Draft
		out.ThesisProposal = &agentv1.ThesisProposal{
			Statement: d.Statement, Horizon: horizons()[d.Horizon], Instruments: d.Instruments,
			Invalidation: d.Invalidation, Sources: d.Sources, Why: p.Why,
		}
	}
	return &agentv1.WrittenReview{Review: out, ThesisVersion: int32(w.ThesisVersion), WrittenAt: timestamppb.New(w.Written)} //nolint:gosec // a thesis has far fewer versions
}
