package connectapi

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefview"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// NewFiefs returns the FiefService's path and HTTP handler over fiefs, with
// callers in front of every call to admit the view plugin that serves browsers
// only, logging to log. It is apart from the read API, whose script tokens and
// other callers a fief's records are not for (D-137).
func NewFiefs(fiefs *fiefview.Views, callers connect.Interceptor, log *slog.Logger) (string, http.Handler) {
	return viewsv1connect.NewFiefServiceHandler(&fiefService{fiefs: fiefs, log: log},
		connect.WithInterceptors(callers), connect.WithReadMaxBytes(MaxRequestBytes))
}

// fiefService implements viewsv1connect.FiefServiceHandler.
type fiefService struct {
	fiefs *fiefview.Views
	log   *slog.Logger
}

// ownersRequest is what every request of the FiefService carries.
type ownersRequest interface {
	GetOrigin() string
	GetSessionToken() string
}

func callerOf(m ownersRequest) fiefview.Caller {
	return fiefview.Caller{Origin: m.GetOrigin(), SessionToken: m.GetSessionToken()}
}

// pagedRequest is what a request for a page carries.
type pagedRequest interface {
	GetPageSize() int32
	GetPageToken() string
}

func pageOf(m pagedRequest) fiefview.Page {
	return fiefview.Page{Size: int(m.GetPageSize()), Token: m.GetPageToken()}
}

// HasFiefs says whether there is any fief.
func (s *fiefService) HasFiefs(ctx context.Context, req *connect.Request[viewsv1.HasFiefsRequest]) (*connect.Response[viewsv1.HasFiefsResponse], error) {
	found, err := s.fiefs.Any(ctx, callerOf(req.Msg))
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.HasFiefsResponse{Any: found}), nil
}

// ListFiefs returns a page of the fiefs.
func (s *fiefService) ListFiefs(ctx context.Context, req *connect.Request[viewsv1.ListFiefsRequest]) (*connect.Response[viewsv1.ListFiefsResponse], error) {
	got, next, err := s.fiefs.List(ctx, callerOf(req.Msg), pageOf(req.Msg))
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &viewsv1.ListFiefsResponse{NextPageToken: next}
	for i := range got {
		out.Fiefs = append(out.Fiefs, s.fief(ctx, &got[i]))
	}
	return connect.NewResponse(out), nil
}

// GetFief returns one fief.
func (s *fiefService) GetFief(ctx context.Context, req *connect.Request[viewsv1.GetFiefRequest]) (*connect.Response[viewsv1.GetFiefResponse], error) {
	got, err := s.fiefs.Fief(ctx, callerOf(req.Msg), req.Msg.GetFiefId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.GetFiefResponse{Fief: s.fief(ctx, &got)}), nil
}

// ListFiefOrders returns a page of a fief's orders.
func (s *fiefService) ListFiefOrders(ctx context.Context, req *connect.Request[viewsv1.ListFiefOrdersRequest]) (*connect.Response[viewsv1.ListFiefOrdersResponse], error) {
	got, next, err := s.fiefs.Orders(ctx, callerOf(req.Msg), req.Msg.GetFiefId(), req.Msg.GetAwaitingOwner(), pageOf(req.Msg))
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &viewsv1.ListFiefOrdersResponse{NextPageToken: next}
	for i := range got {
		out.Orders = append(out.Orders, pbFiefOrder(&got[i]))
	}
	return connect.NewResponse(out), nil
}

// ListFiefHistory returns a page of a fief's history.
func (s *fiefService) ListFiefHistory(ctx context.Context, req *connect.Request[viewsv1.ListFiefHistoryRequest]) (*connect.Response[viewsv1.ListFiefHistoryResponse], error) {
	got, next, err := s.fiefs.History(ctx, callerOf(req.Msg), req.Msg.GetFiefId(), pageOf(req.Msg))
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &viewsv1.ListFiefHistoryResponse{NextPageToken: next}
	for i := range got {
		out.Entries = append(out.Entries, pbFiefEntry(&got[i]))
	}
	return connect.NewResponse(out), nil
}

// fail maps err to its Connect error. What a caller sees quotes nothing of err.
func (s *fiefService) fail(ctx context.Context, err error) *connect.Error {
	switch {
	case errors.Is(err, fiefview.ErrNoSession):
		return connect.NewError(connect.CodeUnauthenticated, kernel.PublicTextOf(err))
	case errors.Is(err, fiefview.ErrNotOwner):
		return connect.NewError(connect.CodePermissionDenied, kernel.PublicTextOf(err))
	case errors.Is(err, fiefview.ErrUnknownFief), errors.Is(err, fiefview.ErrUnknownWake):
		return connect.NewError(connect.CodeNotFound, kernel.PublicTextOf(err))
	}
	if errors.Is(err, kernel.ErrAuthzUnavailable) {
		return connect.NewError(connect.CodeUnavailable, errAuthzDown)
	}
	if msg := invalidMessage(err); msg != "" {
		return connect.NewError(connect.CodeInvalidArgument, msg)
	}
	s.log.LogAttrs(ctx, slog.LevelError, "fief call failed", slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
	return connect.NewError(connect.CodeInternal, kernel.TextFailed)
}

// fiefWord returns the number of the enum value that prefix and a word of the
// fiefs or execution context name, such as FIEF_STATE_ and "active", or 0,
// unspecified, for a word this contract doesn't have.
func fiefWord[E ~int32](values map[string]int32, prefix, word string) E { //nolint:ireturn // E is an enum, never an interface
	return E(values[prefix+strings.ToUpper(word)])
}

func pbState(s string) viewsv1.FiefState {
	return fiefWord[viewsv1.FiefState](viewsv1.FiefState_value, "FIEF_STATE_", s)
}

func pbMode(s string) viewsv1.FiefMode {
	return fiefWord[viewsv1.FiefMode](viewsv1.FiefMode_value, "FIEF_MODE_", s)
}

func pbSuspension(s string) viewsv1.FiefSuspension {
	return fiefWord[viewsv1.FiefSuspension](viewsv1.FiefSuspension_value, "FIEF_SUSPENSION_", s)
}

func pbVoided(s string) viewsv1.FiefVoiding {
	return fiefWord[viewsv1.FiefVoiding](viewsv1.FiefVoiding_value, "FIEF_VOIDING_", s)
}

func pbGains(s string) viewsv1.FiefGains {
	return fiefWord[viewsv1.FiefGains](viewsv1.FiefGains_value, "FIEF_GAINS_", s)
}

// pbStamp converts a time, the zero time to an unset one.
func pbStamp(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}

// pbOptional converts money that may be missing.
func pbOptional(m *kernel.Money) *viewsv1.Money {
	if m == nil {
		return nil
	}
	return pbMoney(*m)
}

// pbCount converts a small count or version, one out of range to 0.
func pbCount(n int) int32 {
	if n < 0 || n > math.MaxInt32 {
		return 0
	}
	return int32(n)
}

func pbTraded(in ledger.Instrument) *viewsv1.Instrument {
	return &viewsv1.Instrument{Isin: in.ISIN.String(), Symbol: in.Symbol}
}

func pbSide(sale bool) viewsv1.TradeSide {
	if sale {
		return viewsv1.TradeSide_TRADE_SIDE_SELL
	}
	return viewsv1.TradeSide_TRADE_SIDE_BUY
}

// fief converts a fief. One whose usage can't be put in percent of its lease is
// shown as unreadable, as one whose record can't be read: it hides no other.
func (s *fiefService) fief(ctx context.Context, f *views.Fief) *viewsv1.Fief {
	out := &viewsv1.Fief{Id: f.ID, State: pbState(f.State), StateSince: pbStamp(f.Since), Unreadable: true}
	for i := range f.Kills {
		out.Kills = append(out.Kills, pbKill(&f.Kills[i]))
	}
	if f.Unreadable {
		return out
	}
	usage, err := pbUsage(&f.Usage, f.Lease)
	if err != nil {
		s.log.LogAttrs(ctx, slog.LevelError, "a fief's usage can't be shown", slog.String("error", kernel.LogSafe(err)))
		return out
	}
	out.Unreadable = false
	out.AgentId, out.SleeveId, out.SleeveName = f.Agent, f.Sleeve, f.SleeveName
	out.AccountId, out.AccountName = string(f.Account), f.AccountName
	out.Mode, out.Gains = pbMode(f.Mode), pbGains(f.Gains)
	out.Lease, out.Ceiling, out.Usage, out.ExitReserveLacks = pbMoney(f.Lease), pbOptional(f.Ceiling), usage, pbOptional(f.ExitLacks)
	if f.DrawdownLimit != nil {
		out.DrawdownLimitPercentOfPeak = f.DrawdownLimit.String()
	}
	if v := f.Value; v != nil {
		out.Value = &viewsv1.FiefValue{Value: pbMoney(v.Value), Peak: pbMoney(v.Peak), FallPercentOfPeak: v.Fall.String()}
	}
	out.LatestValue, out.ValueUnknown, out.DisputedPrices = pbLatestValue(f.Latest), pbValueUnknown(f.Unvalued), pbDisputed(f.Disputed)
	out.AgentImage, out.AgentImageSince, out.AgentInstalled = f.AgentImage, pbStamp(f.AgentImageSince), f.AgentInstalled
	out.Rules, out.RulesVersion, out.Connected = pbRules(f.Rules), pbCount(f.RulesVersion), f.Connected
	setOpenAndThesis(out, f)
	for i := range f.Holdings {
		h := &f.Holdings[i]
		out.Holdings = append(out.Holdings, &viewsv1.FiefHolding{
			Instrument: pbTraded(h.Instrument), Quantity: h.Quantity.String(), Cost: pbMoney(h.Cost), ExitReserve: pbMoney(h.ExitReserve),
		})
	}
	for _, t := range f.Tradable {
		out.Tradable = append(out.Tradable, &viewsv1.FiefTradable{Instrument: pbTraded(t.Instrument), Priced: t.Priced})
	}
	for i := range f.Reservations {
		r := &f.Reservations[i]
		out.Reservations = append(out.Reservations, &viewsv1.FiefReservation{
			Id: r.ID, Side: pbSide(r.Sale), Instrument: pbTraded(r.Instrument), Quantity: r.Quantity.String(), LimitPrice: pbMoney(r.Limit), Held: pbMoney(r.Held), Owners: r.Owners,
		})
	}
	out.Suspension, out.Voided, out.HandedOverAt = pbSuspension(f.Suspension), pbVoided(f.Voided), pbStamp(f.HandedOverAt)
	return out
}

// setOpenAndThesis sets what a reader may not get of f: how many orders are open and the thesis.
func setOpenAndThesis(out *viewsv1.Fief, f *views.Fief) {
	if f.OpenOrders != nil {
		n := pbCount(*f.OpenOrders)
		out.OpenOrders = &n
	}
	out.ThesisWithheld = f.ThesisWithheld
	if !f.ThesisWithheld {
		out.Thesis = pbFiefThesis(&f.Thesis)
	}
}

func pbUsage(u *views.FiefUsage, lease kernel.Money) (*viewsv1.FiefUsage, error) {
	p, err := u.Shares(lease)
	if err != nil {
		return nil, err //nolint:wrapcheck // the caller logs what it is
	}
	return &viewsv1.FiefUsage{
		Reserved: pbMoney(u.Reserved), Cost: pbMoney(u.Cost), ExitReserve: pbMoney(u.ExitReserve), Shortfall: pbMoney(u.Shortfall),
		Total: pbMoney(u.Total), Left: pbMoney(u.Left),
		ReservedPercentOfLease: p.Reserved.String(), CostPercentOfLease: p.Cost.String(), ExitReservePercentOfLease: p.ExitReserve.String(),
		ShortfallPercentOfLease: p.Shortfall.String(), TotalPercentOfLease: p.Total.String(),
	}, nil
}

func pbFiefThesis(t *views.FiefThesis) *viewsv1.FiefThesis {
	return &viewsv1.FiefThesis{
		Id: t.ID, Version: pbCount(t.Text.Version), Statement: t.Text.Statement, Horizon: t.Text.Horizon,
		Instruments: t.Text.Instruments, Invalidation: t.Text.Invalidation, Sources: t.Text.Sources,
		ApprovedVersion: pbCount(t.Approved), LatestVersion: pbCount(t.Latest),
	}
}

func pbKill(k *views.FiefKill) *viewsv1.FiefKill {
	scope := viewsv1.FiefKillScope_FIEF_KILL_SCOPE_EVERYTHING
	switch {
	case k.Agent != "":
		scope = viewsv1.FiefKillScope_FIEF_KILL_SCOPE_AGENT
	case k.Sleeve != "":
		scope = viewsv1.FiefKillScope_FIEF_KILL_SCOPE_SLEEVE
	}
	return &viewsv1.FiefKill{Scope: scope, KilledAt: pbStamp(k.At), Unfinished: k.Unfinished, Uncertain: k.Uncertain}
}

func pbFiefOrders(orders []views.FiefOrder) []*viewsv1.FiefOrder {
	out := make([]*viewsv1.FiefOrder, 0, len(orders))
	for i := range orders {
		out = append(out, pbFiefOrder(&orders[i]))
	}
	return out
}

func pbFiefOrder(o *views.FiefOrder) *viewsv1.FiefOrder {
	out := &viewsv1.FiefOrder{Id: o.ID, Status: pbOrderStatus(o.Status), SubmittedAt: pbStamp(o.SubmittedAt), Unreadable: o.Unreadable}
	out.Unaccounted = fiefWord[viewsv1.FiefUnaccounted](viewsv1.FiefUnaccounted_value, "FIEF_UNACCOUNTED_", o.Unaccounted)
	out.SettledByOwnerAt = pbStamp(o.SettledAt)
	out.WakeId, out.WakeReview = o.WakeID, fiefWord[viewsv1.FiefWakeReview](viewsv1.FiefWakeReview_value, "FIEF_WAKE_REVIEW_", string(o.Review))
	if o.Unreadable {
		return out
	}
	out.Owners, out.ByHand, out.Side, out.Instrument = o.Owners, o.ByHand, pbSide(o.Sale), pbTraded(o.Instrument)
	out.Quantity, out.LimitPrice, out.FilledQuantity = o.Quantity.String(), pbMoney(o.Limit), o.Filled().String()
	out.ThesisVersion, out.ExpiresAt = pbCount(o.ThesisVersion), pbStamp(o.ExpiresAt)
	out.Decision = pbDecision(&o.Decision)
	if o.Routing != nil {
		out.RoutingDecision = pbDecision(o.Routing)
	}
	for i := range o.Fills {
		out.Fills = append(out.Fills, pbFiefFill(&o.Fills[i]))
	}
	return out
}

func pbFiefFill(f *views.FiefFill) *viewsv1.FiefFill {
	return &viewsv1.FiefFill{Id: f.ID, Quantity: f.Quantity.String(), Price: pbMoney(f.Price), Fee: pbMoney(f.Fee), FilledAt: pbStamp(f.At)}
}

// pbOrderStatus converts an order's status. The one that says whom it waits for
// is worded for the owner's page.
func pbOrderStatus(s string) viewsv1.FiefOrderStatus {
	if s == "awaiting_approval" {
		return viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_AWAITING_OWNER
	}
	return fiefWord[viewsv1.FiefOrderStatus](viewsv1.FiefOrderStatus_value, "FIEF_ORDER_STATUS_", s)
}

func pbDecision(d *views.FiefDecision) *viewsv1.FiefDecision {
	out := &viewsv1.FiefDecision{Allowed: d.Allowed, Rules: d.Rules, PolicyVersion: d.Version}
	if q := d.Quote; q != nil {
		out.QuotePrice, out.QuoteAgeTradingDays = pbMoney(q.Price), pbCount(q.Age)
		out.QuoteBasis = fiefWord[viewsv1.FiefQuoteBasis](viewsv1.FiefQuoteBasis_value, "FIEF_QUOTE_BASIS_", q.Basis)
	}
	return out
}

func pbFiefEntry(e *views.FiefHistoryEntry) *viewsv1.FiefHistoryEntry {
	out := &viewsv1.FiefHistoryEntry{At: pbStamp(e.At)}
	switch {
	case e.Transition != nil:
		t := e.Transition
		out.What = &viewsv1.FiefHistoryEntry_Transition{Transition: &viewsv1.FiefTransition{
			From: pbState(t.From), To: pbState(t.To), Suspension: pbSuspension(t.Suspension), Voided: pbVoided(t.Voided),
		}}
	case e.Terms != nil:
		out.What = &viewsv1.FiefHistoryEntry_Terms{Terms: pbTerms(e.Terms)}
	case e.Breach != nil:
		out.What = &viewsv1.FiefHistoryEntry_Breach{Breach: &viewsv1.FiefBreach{
			Kind: fiefWord[viewsv1.FiefBreachKind](viewsv1.FiefBreachKind_value, "FIEF_BREACH_KIND_", e.Breach.Kind), FillId: e.Breach.Fill,
		}}
	case e.Upgrade != nil:
		out.What = &viewsv1.FiefHistoryEntry_AgentUpgrade{AgentUpgrade: &viewsv1.FiefAgentUpgrade{FromImage: e.Upgrade.From, ToImage: e.Upgrade.To}}
	}
	return out
}

func pbTerms(t *views.FiefTerms) *viewsv1.FiefTermsDecision {
	out := &viewsv1.FiefTermsDecision{Event: fiefWord[viewsv1.FiefTermsEvent](viewsv1.FiefTermsEvent_value, "FIEF_TERMS_EVENT_", t.Event), Unreadable: t.Unreadable}
	if t.Unreadable {
		return out
	}
	out.Approved, out.Mode, out.Gains = t.Approved, pbMode(t.Mode), pbGains(t.Gains)
	out.Lease, out.Ceiling, out.DrawdownLimitPercentOfPeak = pbMoney(t.Lease), pbOptional(t.Ceiling), t.DrawdownLimit.String()
	return out
}
