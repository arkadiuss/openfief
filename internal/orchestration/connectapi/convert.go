package connectapi

import (
	"fmt"
	"math"
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/orchestration/app/agenttools"
	"github.com/arkadiuss/openfief/internal/thesis"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
)

// reasons are the contract's words for why a call is refused. In this table and the others of its
// kind one that is missing would tell the agent "unspecified", so a test asks for each.
func reasons() map[agenttools.Reason]agentv1.CallRefusalReason {
	return map[agenttools.Reason]agentv1.CallRefusalReason{
		agenttools.ReasonWakeOver:      agentv1.CallRefusalReason_CALL_REFUSAL_REASON_WAKE_OVER,
		agenttools.ReasonAgentsOff:     agentv1.CallRefusalReason_CALL_REFUSAL_REASON_AGENTS_OFF,
		agenttools.ReasonKilled:        agentv1.CallRefusalReason_CALL_REFUSAL_REASON_KILLED,
		agenttools.ReasonFiefNotActive: agentv1.CallRefusalReason_CALL_REFUSAL_REASON_FIEF_NOT_ACTIVE,
	}
}

// causes are why an agent is woken.
func causes() map[orchestration.Cause]agentv1.WakeCause {
	return map[orchestration.Cause]agentv1.WakeCause{
		orchestration.CauseSchedule:   agentv1.WakeCause_WAKE_CAUSE_SCHEDULE,
		orchestration.CauseEvent:      agentv1.WakeCause_WAKE_CAUSE_EVENTS,
		orchestration.CauseActivation: agentv1.WakeCause_WAKE_CAUSE_ACTIVATION,
	}
}

// eventKinds are what happened to a fief. The news trigger is missing: nothing sends it yet, and the
// contract has no word for it.
func eventKinds() map[orchestration.EventKind]agentv1.WakeEventKind {
	return map[orchestration.EventKind]agentv1.WakeEventKind{
		orchestration.EventFill:            agentv1.WakeEventKind_WAKE_EVENT_KIND_FILLED,
		orchestration.EventApprovalDecided: agentv1.WakeEventKind_WAKE_EVENT_KIND_OWNER_ANSWERED,
		orchestration.EventPolicyDenied:    agentv1.WakeEventKind_WAKE_EVENT_KIND_RULE_DENIED,
		orchestration.EventActivated:       agentv1.WakeEventKind_WAKE_EVENT_KIND_ACTIVATED,
		orchestration.EventLeaseBreach:     agentv1.WakeEventKind_WAKE_EVENT_KIND_SUSPENDED,
		orchestration.EventKill:            agentv1.WakeEventKind_WAKE_EVENT_KIND_KILLED,
		orchestration.EventPriceTrigger:    agentv1.WakeEventKind_WAKE_EVENT_KIND_PRICE_MOVED,
	}
}

// modes are how far the owner lets an agent act.
func modes() map[fiefs.Mode]agentv1.FiefMode {
	return map[fiefs.Mode]agentv1.FiefMode{
		fiefs.ModeDraftOnly:   agentv1.FiefMode_FIEF_MODE_DRAFT_ONLY,
		fiefs.ModeManual:      agentv1.FiefMode_FIEF_MODE_MANUAL,
		fiefs.ModeApproveEach: agentv1.FiefMode_FIEF_MODE_APPROVE_EACH,
		fiefs.ModeAutotrade:   agentv1.FiefMode_FIEF_MODE_AUTOTRADE,
	}
}

// horizons are how long a thesis is meant to hold.
func horizons() map[thesis.Horizon]agentv1.Horizon {
	return map[thesis.Horizon]agentv1.Horizon{
		thesis.HorizonLongTerm:  agentv1.Horizon_HORIZON_LONG_TERM,
		thesis.HorizonShortTerm: agentv1.Horizon_HORIZON_SHORT_TERM,
	}
}

// sides are what an intent does.
func sides() map[fiefs.Side]agentv1.Side {
	return map[fiefs.Side]agentv1.Side{
		fiefs.SideBuy:  agentv1.Side_SIDE_BUY,
		fiefs.SideSell: agentv1.Side_SIDE_SELL,
	}
}

// refusals are why an intent wasn't taken.
func refusals() map[agenttools.Refusal]agentv1.IntentRefusal {
	return map[agenttools.Refusal]agentv1.IntentRefusal{
		agenttools.RefusalInvalid:     agentv1.IntentRefusal_INTENT_REFUSAL_INVALID,
		agenttools.RefusalIDTaken:     agentv1.IntentRefusal_INTENT_REFUSAL_ID_TAKEN,
		agenttools.RefusalKilled:      agentv1.IntentRefusal_INTENT_REFUSAL_KILLED,
		agenttools.RefusalDraftOnly:   agentv1.IntentRefusal_INTENT_REFUSAL_DRAFT_ONLY,
		agenttools.RefusalNotActive:   agentv1.IntentRefusal_INTENT_REFUSAL_NOT_ACTIVE,
		agenttools.RefusalUnavailable: agentv1.IntentRefusal_INTENT_REFUSAL_UNAVAILABLE,
		agenttools.RefusalRateLimited: agentv1.IntentRefusal_INTENT_REFUSAL_RATE_LIMITED,
	}
}

// statuses are where an intent stands.
func statuses() map[agenttools.Status]agentv1.IntentStatus {
	return map[agenttools.Status]agentv1.IntentStatus{
		agenttools.StatusRejected:      agentv1.IntentStatus_INTENT_STATUS_REJECTED,
		agenttools.StatusReserved:      agentv1.IntentStatus_INTENT_STATUS_RESERVED,
		agenttools.StatusAwaitingOwner: agentv1.IntentStatus_INTENT_STATUS_AWAITING_OWNER,
		agenttools.StatusEnded:         agentv1.IntentStatus_INTENT_STATUS_ENDED,
		agenttools.StatusRouted:        agentv1.IntentStatus_INTENT_STATUS_ROUTED,
		agenttools.StatusWorking:       agentv1.IntentStatus_INTENT_STATUS_WORKING,
		agenttools.StatusPartlyFilled:  agentv1.IntentStatus_INTENT_STATUS_PARTIALLY_FILLED,
		agenttools.StatusFilled:        agentv1.IntentStatus_INTENT_STATUS_FILLED,
		agenttools.StatusCancelled:     agentv1.IntentStatus_INTENT_STATUS_CANCELLED,
	}
}

func wakeProto(w *agenttools.Wake) *agentv1.Wake {
	out := &agentv1.Wake{Id: w.Name, Cause: causes()[w.Cause], DueAt: timeProto(w.Due), PricesMissing: w.NoPrices, EndsAt: timeProto(w.Ends)}
	for _, e := range w.Events {
		if kind, ok := eventKinds()[e.Kind]; ok {
			out.Events = append(out.Events, &agentv1.WakeEvent{Kind: kind, IntentId: e.Intent})
		}
	}
	return out
}

func fiefProto(f *agenttools.Fief) *agentv1.Fief {
	l := &f.Limits
	out := &agentv1.Fief{
		Mode: modes()[f.Mode], Lease: moneyProto(f.Lease), Available: moneyProto(f.Available),
		Limits: &agentv1.FiefLimits{
			MaxBuy: moneyProto(l.MaxBuy), ExpiresAt: timeProto(l.Expires), PriceBandPercent: l.BandPercent.String(),
			RateLimit:   &agentv1.RateLimit{MaxIntents: int32Of(l.MaxIntents), Window: durationpb.New(l.Window)},
			MinTurnover: moneyProto(l.MinTurnover), DrawdownLimitPercent: l.DrawdownPercent.String(),
		},
	}
	for _, s := range l.Sides {
		out.Limits.Sides = append(out.Limits.Sides, sides()[s])
	}
	if l.Ceiling != nil {
		out.Limits.LeaseCeiling = moneyProto(*l.Ceiling)
	}
	for _, in := range f.Instruments {
		out.Instruments = append(out.Instruments, instrumentProto(in))
	}
	for i := range f.Holdings {
		h := &f.Holdings[i]
		out.Holdings = append(out.Holdings, &agentv1.Holding{
			Instrument: instrumentProto(h.Instrument), Quantity: h.Quantity.String(), AvailableQuantity: h.Free.String(), Cost: moneyProto(h.Cost),
		})
	}
	return out
}

func thesisProto(t *agenttools.Thesis) *agentv1.Thesis {
	d := &t.Draft
	return &agentv1.Thesis{
		Version: int32Of(t.Version), Statement: d.Statement, Horizon: horizons()[d.Horizon],
		Instruments: d.Instruments, Invalidation: d.Invalidation, Sources: d.Sources,
	}
}

// intentProto returns the intent for its agent. Why one ended is told only when a rule did it:
// nothing keeps any other reason, so the agent is never told of a withdrawal it didn't make.
func intentProto(i *agenttools.Intent) *agentv1.Intent {
	out := &agentv1.Intent{
		Id: i.ID, Instrument: instrumentProto(i.Instrument), Side: sides()[i.Side], Quantity: i.Quantity.String(), LimitPrice: moneyProto(i.Limit),
		ThesisVersion: int32Of(i.ThesisVersion), SubmittedAt: timeProto(i.Submitted), ExpiresAt: timeProto(i.Expires), Status: statuses()[i.Status],
		DeniedBy: i.DeniedBy, FilledQuantity: i.Filled.String(),
	}
	if i.Status == agenttools.StatusEnded && len(i.DeniedBy) > 0 {
		out.EndReason = agentv1.IntentEndReason_INTENT_END_REASON_RULE_DENIED
	}
	for k := range i.Fills {
		f := &i.Fills[k]
		out.Fills = append(out.Fills, &agentv1.Fill{Quantity: f.Quantity.String(), Price: moneyProto(f.Price), Fee: moneyProto(f.Fee), FilledAt: timeProto(f.At)})
	}
	return out
}

// newIntentOf returns the intent that m asks for, or agenttools.ErrMalformed for one the contract
// doesn't allow, such as one without a limit price.
func newIntentOf(m *agentv1.SubmitIntentRequest) (*agenttools.NewIntent, error) {
	limit, err := limitOf(m.GetLimitPrice())
	if err != nil {
		return nil, err
	}
	quantity, err := kernel.ParseQuantity(m.GetQuantity())
	if err != nil || !plainDecimal(m.GetQuantity()) || quantity.Sign() <= 0 {
		return nil, fmt.Errorf("%w: the quantity", agenttools.ErrMalformed)
	}
	out := &agenttools.NewIntent{
		ID: m.GetIntentId(), Instrument: instrumentOf(m.GetInstrument()), Quantity: quantity, Limit: limit, ThesisVersion: int(m.GetThesisVersion()),
	}
	out.Side = sideOf(m.GetSide())
	if out.Side == "" || out.ThesisVersion <= 0 {
		return nil, fmt.Errorf("%w: its side or the version of the thesis", agenttools.ErrMalformed)
	}
	if ends := m.GetExpiresAt(); ends != nil {
		if ends.CheckValid() != nil {
			return nil, fmt.Errorf("%w: when it ends", agenttools.ErrMalformed)
		}
		out.Expires = ends.AsTime()
	}
	return out, nil
}

// limitOf returns the limit price, which has to be more than nothing.
func limitOf(m *agentv1.Money) (kernel.Money, error) {
	currency, err := kernel.ParseCurrency(m.GetCurrency())
	if err != nil {
		return kernel.Money{}, fmt.Errorf("%w: the limit price's currency", agenttools.ErrMalformed)
	}
	limit, err := kernel.ParseMoney(m.GetAmount(), currency)
	if err != nil || !plainDecimal(m.GetAmount()) || limit.Sign() <= 0 {
		return kernel.Money{}, fmt.Errorf("%w: the limit price", agenttools.ErrMalformed)
	}
	return limit, nil
}

// sideOf returns the side, empty for none the contract has.
func sideOf(m agentv1.Side) fiefs.Side {
	for side, named := range sides() {
		if named == m {
			return side
		}
	}
	return ""
}

// plainDecimal says whether s is a number as the contract writes one: digits and an optional
// fractional part, with no sign, exponent or grouping.
func plainDecimal(s string) bool {
	whole, part, dotted := strings.Cut(s, ".")
	return digits(whole) && (!dotted || digits(part))
}

func digits(s string) bool { return s != "" && strings.Trim(s, "0123456789") == "" }

func instrumentOf(m *agentv1.Instrument) agenttools.Instrument {
	return agenttools.Instrument{ISIN: m.GetIsin(), Symbol: m.GetSymbol()}
}

func instrumentProto(in agenttools.Instrument) *agentv1.Instrument {
	return &agentv1.Instrument{Isin: in.ISIN, Symbol: in.Symbol}
}

func moneyProto(m kernel.Money) *agentv1.Money {
	return &agentv1.Money{Amount: m.Amount().String(), Currency: m.Currency().String()}
}

// timeProto returns t, nil for the zero time.
func timeProto(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}

// int32Of returns n, or the largest number the contract can say when n is over it.
func int32Of(n int) int32 { return int32(min(max(n, 0), math.MaxInt32)) }
