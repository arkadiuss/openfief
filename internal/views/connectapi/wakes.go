package connectapi

import (
	"context"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/views"
	thesisv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/thesis/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// ListFiefWakes returns a page of the wakes of a fief's agent.
func (s *fiefService) ListFiefWakes(ctx context.Context, req *connect.Request[viewsv1.ListFiefWakesRequest]) (*connect.Response[viewsv1.ListFiefWakesResponse], error) {
	got, err := s.fiefs.Wakes(ctx, callerOf(req.Msg), req.Msg.GetFiefId(), pageOf(req.Msg))
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &viewsv1.ListFiefWakesResponse{NextPageToken: got.Next, ReviewsWithheld: got.Withheld}
	for i := range got.Wakes {
		out.Wakes = append(out.Wakes, pbFiefWake(&got.Wakes[i]))
	}
	if p := got.Plan; p != nil {
		out.Plan = &viewsv1.FiefWakePlan{NextScheduledAt: pbStamp(p.Next), EventWakesADay: pbCount(p.EventWakes), AgentsOn: p.AgentsOn}
	}
	return connect.NewResponse(out), nil
}

// GetFiefWake returns one wake with its review.
func (s *fiefService) GetFiefWake(ctx context.Context, req *connect.Request[viewsv1.GetFiefWakeRequest]) (*connect.Response[viewsv1.GetFiefWakeResponse], error) {
	got, err := s.fiefs.Wake(ctx, callerOf(req.Msg), req.Msg.GetFiefId(), req.Msg.GetWakeId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.GetFiefWakeResponse{
		Wake: pbFiefWake(&got.Wake), Review: pbFiefReview(got.Review), Orders: pbFiefOrders(got.Orders),
		MoreOrders: got.MoreOrders, Between: pbFiefSpan(got.Between), Since: pbFiefSpan(got.Since),
	}), nil
}

// pbFiefWake converts a wake. A word the contract doesn't have is unspecified.
func pbFiefWake(w *views.FiefWake) *viewsv1.FiefWake {
	out := &viewsv1.FiefWake{
		Id: w.ID, BeganAt: pbStamp(w.Began), Withheld: w.Withheld, Reviewed: w.Reviewed,
		Cause:   fiefWord[viewsv1.FiefWakeCause](viewsv1.FiefWakeCause_value, "FIEF_WAKE_CAUSE_", w.Cause),
		Intents: &viewsv1.FiefIntentCounts{Allowed: pbCount(w.Intents.Allowed), Denied: pbCount(w.Intents.Denied), Unreadable: pbCount(w.Intents.Unreadable)},
	}
	for _, e := range w.Events {
		out.Events = append(out.Events, fiefWord[viewsv1.FiefWakeEvent](viewsv1.FiefWakeEvent_value, "FIEF_WAKE_EVENT_", e))
	}
	// A forgotten wake keeps nothing of how it ended.
	if !w.Withheld && !w.Forgotten {
		out.End = fiefWord[viewsv1.FiefWakeEnd](viewsv1.FiefWakeEnd_value, "FIEF_WAKE_END_", string(w.End))
	}
	return out
}

func pbFiefReview(r *views.FiefReview) *viewsv1.FiefReview {
	if r == nil {
		return nil
	}
	out := &viewsv1.FiefReview{
		WrittenAt: pbStamp(r.Written), ThesisVersion: pbCount(r.ThesisVersion), NearestInvalidation: r.Nearest, LooksAgainOn: r.LooksAgain,
		ThesisHolds: fiefWord[viewsv1.FiefThesisHolds](viewsv1.FiefThesisHolds_value, "FIEF_THESIS_HOLDS_", r.Holds),
	}
	for _, c := range r.Changes {
		out.Changes = append(out.Changes, &viewsv1.FiefReviewChange{Change: c.Change, Sources: c.Sources})
	}
	for i := range r.Holdings {
		h := &r.Holdings[i]
		out.Holdings = append(out.Holdings, &viewsv1.FiefReviewHolding{Reason: h.Reason, Instrument: &viewsv1.FiefNamedInstrument{
			Isin: h.Instrument.ISIN, Symbol: h.Instrument.Symbol, Name: h.Instrument.Name, Unknown: !h.Instrument.Recorded,
		}})
	}
	for _, i := range r.Intentions {
		out.Intentions = append(out.Intentions, &viewsv1.FiefReviewIntention{Intention: i.Intention, WaitsFor: i.WaitsFor})
	}
	out.Records = pbReviewRecords(r.Records)
	if p := r.Proposal; p != nil {
		out.ThesisProposal = &viewsv1.FiefThesisProposal{
			Why: p.Why, AcceptedVersion: pbCount(p.AcceptedAs), Draft: &thesisv1.ThesisDraft{
				Statement: p.Statement, Instruments: p.Instruments, Invalidation: p.Invalidation, Sources: p.Sources,
				Horizon: fiefWord[thesisv1.Horizon](thesisv1.Horizon_value, "HORIZON_", p.Horizon),
			},
		}
	}
	return out
}

func pbReviewRecords(r *views.FiefReviewRecords) *viewsv1.FiefReviewRecords {
	if r == nil {
		return nil
	}
	out := &viewsv1.FiefReviewRecords{
		ValueUnknown: pbRecordUnknown(r.ValueUnknown), FallUnknown: pbRecordUnknown(r.FallUnknown),
		DrawdownLimitUnknown: pbRecordUnknown(r.LimitUnknown), HoldingsUnknown: pbRecordUnknown(r.HoldingsUnknown),
	}
	if v := r.Value; v != nil {
		out.Value = &viewsv1.FiefRecordedValue{Value: pbMoney(v.Value), Peak: pbMoney(v.Peak), ByOldPrices: v.ByOldPrices}
		if !v.PricedOn.IsZero() {
			out.Value.PricedOn = v.PricedOn.String()
		}
	}
	if r.Fall != nil {
		out.FallPercentOfPeak = r.Fall.String()
	}
	if r.DrawdownLimit != nil {
		out.DrawdownLimitPercentOfPeak = r.DrawdownLimit.String()
	}
	for _, h := range r.Holdings {
		out.Holdings = append(out.Holdings, &viewsv1.FiefRecordedHolding{Instrument: pbTraded(h.Instrument), Quantity: h.Quantity.String(), Cost: pbMoney(h.Cost)})
	}
	return out
}

func pbFiefSpan(s *views.FiefSpan) *viewsv1.FiefSpan {
	if s == nil {
		return nil
	}
	out := &viewsv1.FiefSpan{More: s.More, EndedOrders: pbFiefOrders(s.Ended), DeniedOrders: pbFiefOrders(s.Denied)}
	for i := range s.History {
		out.History = append(out.History, pbFiefEntry(&s.History[i]))
	}
	for i := range s.Filled {
		fill := s.Filled[i].Fill
		out.Fills = append(out.Fills, &viewsv1.FiefSpanFill{Order: pbFiefOrder(&s.Filled[i].Order), Fill: pbFiefFill(&fill)})
	}
	return out
}

// pbRecordUnknown answers why a figure of a review's records isn't known.
func pbRecordUnknown(u *views.FiefValueUnknown) *viewsv1.FiefValueUnknown {
	out := pbValueUnknown(u)
	if out == nil {
		return nil
	}
	if u.Why == views.FiefNotOpen {
		out.Reason, out.FiefNotOpen = viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_UNSPECIFIED, true
	}
	if !u.Day.IsZero() {
		out.Day = u.Day.String()
	}
	return out
}
