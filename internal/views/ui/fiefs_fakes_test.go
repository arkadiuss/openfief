package ui

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// The made-up fiefs of the tests.
const (
	activeFiefID     = "fief-active"
	suspendedFiefID  = "fief-suspended"
	proposedFiefID   = "fief-proposed"
	revokedFiefID    = "fief-revoked"
	unreadableFiefID = "fief-unreadable"
	manualFiefID     = "fief-manual"
)

var (
	errNoSuchFief = errors.New("no such fief")
	errPageToken  = errors.New("invalid page token")
)

// fakeFiefs is an in-memory FiefService: it wants the plugin's token and the
// owner's session or a reader's (fiefreaders_fakes_test.go). Without fiefs it has none.
type fakeFiefs struct {
	viewsv1connect.UnimplementedFiefServiceHandler

	mu      sync.Mutex
	fiefs   []*viewsv1.Fief
	orders  map[string][]*viewsv1.FiefOrder
	history map[string][]*viewsv1.FiefHistoryEntry
	// waits is what else of each fief waits for the owner; nothing without one.
	waits map[string]*viewsv1.GetFiefWaitingResponse
	// unlisted are fiefs that GetFief gives and no list has.
	unlisted []*viewsv1.Fief
	// page is how many rows a page has; 0 is as many as are asked for.
	page int
	// hasErr, listErr, ordersErr, historyErr and waitsErr are what the calls answer when set.
	hasErr, listErr, ordersErr, historyErr, waitsErr error
	// calls counts the calls of each method.
	calls map[string]int
	// older is set for a core whose answer says nothing of its trading.
	older bool
}

func (f *fakeFiefs) HasFiefs(_ context.Context, r *connect.Request[viewsv1.HasFiefsRequest]) (*connect.Response[viewsv1.HasFiefsResponse], error) {
	if err := f.admit("HasFiefs", r.Header(), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if f.hasErr != nil {
		return nil, f.hasErr
	}
	return connect.NewResponse(&viewsv1.HasFiefsResponse{Any: len(f.seen(r.Msg.GetSessionToken(), f.fiefs)) > 0}), nil
}

// cutPage returns the page of rows that token names, a row's number, and the next one's.
func cutPage[T any](rows []T, token string, size int) (part []T, next string, err error) { //nolint:nonamedreturns // they say which is which
	from := 0
	if token != "" {
		n, badErr := strconv.Atoi(token)
		if badErr != nil || n > len(rows) {
			return nil, "", codeErr(connect.CodeInvalidArgument, errPageToken)
		}
		from = n
	}
	rows = rows[from:]
	if size == 0 || len(rows) <= size {
		return rows, "", nil
	}
	return rows[:size], strconv.Itoa(from + size), nil
}

func (f *fakeFiefs) ListFiefs(_ context.Context, r *connect.Request[viewsv1.ListFiefsRequest]) (*connect.Response[viewsv1.ListFiefsResponse], error) {
	if err := f.admit("ListFiefs", r.Header(), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if f.listErr != nil {
		return nil, f.listErr
	}
	got, next, err := cutPage(f.seen(r.Msg.GetSessionToken(), f.fiefs), r.Msg.GetPageToken(), f.page)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&viewsv1.ListFiefsResponse{Fiefs: got, NextPageToken: next}), nil
}

func (f *fakeFiefs) GetFief(_ context.Context, r *connect.Request[viewsv1.GetFiefRequest]) (*connect.Response[viewsv1.GetFiefResponse], error) {
	if err := f.admit("GetFief", r.Header(), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	for _, fief := range f.seen(r.Msg.GetSessionToken(), slices.Concat(f.fiefs, f.unlisted)) {
		if fief.GetId() == r.Msg.GetFiefId() {
			return connect.NewResponse(&viewsv1.GetFiefResponse{Fief: fief}), nil
		}
	}
	return nil, codeErr(connect.CodeNotFound, errNoSuchFief)
}

func (f *fakeFiefs) ListFiefOrders(_ context.Context, r *connect.Request[viewsv1.ListFiefOrdersRequest]) (*connect.Response[viewsv1.ListFiefOrdersResponse], error) {
	if err := f.admit("ListFiefOrders", r.Header(), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if f.ordersErr != nil {
		return nil, f.ordersErr
	}
	if err := f.found(r.Msg.GetSessionToken(), r.Msg.GetFiefId(), r.Msg.GetAwaitingOwner()); err != nil {
		return nil, err
	}
	var rows []*viewsv1.FiefOrder
	for _, o := range f.orders[r.Msg.GetFiefId()] {
		if !r.Msg.GetAwaitingOwner() || o.GetStatus() == viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_AWAITING_OWNER {
			rows = append(rows, o)
		}
	}
	got, next, err := cutPage(rows, r.Msg.GetPageToken(), f.page)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&viewsv1.ListFiefOrdersResponse{Orders: got, NextPageToken: next}), nil
}

func (f *fakeFiefs) ListFiefHistory(_ context.Context, r *connect.Request[viewsv1.ListFiefHistoryRequest]) (*connect.Response[viewsv1.ListFiefHistoryResponse], error) {
	if err := f.admit("ListFiefHistory", r.Header(), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if f.historyErr != nil {
		return nil, f.historyErr
	}
	if err := f.found(r.Msg.GetSessionToken(), r.Msg.GetFiefId(), false); err != nil {
		return nil, err
	}
	got, next, err := cutPage(f.history[r.Msg.GetFiefId()], r.Msg.GetPageToken(), f.page)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&viewsv1.ListFiefHistoryResponse{Entries: entriesFor(r.Msg.GetSessionToken(), got), NextPageToken: next}), nil
}

func (f *fakeFiefs) GetFiefWaiting(_ context.Context, r *connect.Request[viewsv1.GetFiefWaitingRequest]) (*connect.Response[viewsv1.GetFiefWaitingResponse], error) {
	if err := f.admit("GetFiefWaiting", r.Header(), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if f.waitsErr != nil {
		return nil, f.waitsErr
	}
	f.mu.Lock()
	got := f.waits[r.Msg.GetFiefId()]
	f.mu.Unlock()
	if got != nil {
		return connect.NewResponse(got), nil
	}
	return connect.NewResponse(quietWaits()), nil
}

func (f *fakeFiefs) admit(method string, h http.Header, token string) error {
	f.mu.Lock()
	if f.calls == nil {
		f.calls = map[string]int{}
	}
	f.calls[method]++
	f.mu.Unlock()
	if h.Get("Authorization") != "Bearer "+pluginToken {
		return codeErr(connect.CodePermissionDenied, nil)
	}
	if _, err := scopeOf(token); err != nil {
		return err
	}
	if method == "GetFiefWaiting" {
		return owner(token)
	}
	return nil
}

func (f *fakeFiefs) called(method string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[method]
}

// fiefTime is a moment of the made-up fiefs, hours after the first was proposed.
func fiefTime(hours int) *timestamppb.Timestamp {
	return timestamppb.New(time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC).Add(time.Duration(hours) * time.Hour))
}

func eur(amount string) *viewsv1.Money { return &viewsv1.Money{Amount: amount, Currency: "EUR"} }

// madeUpFund is an instrument nobody trades.
func madeUpFund(ticker, name string) *viewsv1.Instrument {
	return &viewsv1.Instrument{Symbol: ticker, Isin: "XS0000000000", Name: name}
}

// noUsage is the usage of a lease nothing uses.
func noUsage(lease string) *viewsv1.FiefUsage {
	return &viewsv1.FiefUsage{
		Reserved: eur("0.00"), Cost: eur("0.00"), ExitReserve: eur("0.00"), Shortfall: eur("0.00"), Total: eur("0.00"), Left: eur(lease),
		ReservedPercentOfLease: "0", CostPercentOfLease: "0", ExitReservePercentOfLease: "0", ShortfallPercentOfLease: "0", TotalPercentOfLease: "0",
	}
}

func madeUpThesis(statement string) *viewsv1.FiefThesis {
	return &viewsv1.FiefThesis{
		Id: "thesis-made-up", Version: 1, LatestVersion: 1, Statement: statement, Horizon: horizonLongTerm, Instruments: []string{"SYNF", "SYNB"},
		Invalidation: []string{"Its fees double.", "It stops being listed."}, Sources: []string{"The show card for Synthetic Fund."},
	}
}

// useFiefs gives the core made-up fiefs: one that trades, one a breach suspended,
// one whose approval a removed passkey voided, one revoked and one whose record
// can't be read.
func (f *fakeFiefs) useFiefs() {
	thesis := madeUpThesis("Synthetic Fund keeps compounding, and its fees stay low.")
	thesis.ApprovedVersion, thesis.Version, thesis.LatestVersion = 1, 2, 2
	f.fiefs = []*viewsv1.Fief{
		{
			Id: activeFiefID, State: viewsv1.FiefState_FIEF_STATE_ACTIVE, StateSince: fiefTime(30), AgentId: "agent-forest",
			AgentImage: "made-up/agent-forest:1.2.0", AgentImageSince: fiefTime(31), AgentInstalled: new(true),
			SleeveId: "sleeve-offensive", SleeveName: "Offensive", AccountId: accountID, AccountName: "Agents EUR",
			Mode: viewsv1.FiefMode_FIEF_MODE_APPROVE_EACH, Lease: eur("1000.00"), Gains: viewsv1.FiefGains_FIEF_GAINS_COMPOUND, Ceiling: eur("1500.00"),
			DrawdownLimitPercentOfPeak: "20",
			Usage: &viewsv1.FiefUsage{
				Reserved: eur("150.50"), Cost: eur("400.00"), ExitReserve: eur("5.00"), Shortfall: eur("12.00"), Total: eur("567.50"), Left: eur("432.50"),
				ReservedPercentOfLease: "15.05", CostPercentOfLease: "40", ExitReservePercentOfLease: "0.5", ShortfallPercentOfLease: "1.2", TotalPercentOfLease: "56.75",
			},
			Value:       &viewsv1.FiefValue{Value: eur("988.00"), Peak: eur("1040.00"), FallPercentOfPeak: "5"},
			LatestValue: &viewsv1.FiefLatestValue{Value: eur("988.00"), Peak: eur("1040.00"), FallPercentOfPeak: "5", OldestPriceOn: "2026-03-05"}, Thesis: thesis,
			Holdings:     []*viewsv1.FiefHolding{{Instrument: madeUpFund("SYNF", "Synthetic Fund"), Quantity: "40", Cost: eur("400.00"), ExitReserve: eur("5.00")}},
			Reservations: []*viewsv1.FiefReservation{{Id: "intent-waiting", Side: viewsv1.TradeSide_TRADE_SIDE_BUY, Instrument: madeUpFund("SYNF", "Synthetic Fund"), Quantity: "15", LimitPrice: eur("10.00"), Held: eur("150.50")}},
		},
		{
			Id: suspendedFiefID, Connected: true, State: viewsv1.FiefState_FIEF_STATE_SUSPENDED, StateSince: fiefTime(80), AgentId: "agent-river",
			SleeveId: "sleeve-offensive", SleeveName: "Offensive", AccountId: "agents-two", AccountName: "Agents two",
			Mode: viewsv1.FiefMode_FIEF_MODE_AUTOTRADE, Lease: eur("500.00"), Gains: viewsv1.FiefGains_FIEF_GAINS_SWEEP, DrawdownLimitPercentOfPeak: "25",
			Usage: &viewsv1.FiefUsage{
				Reserved: eur("0.00"), Cost: eur("510.00"), ExitReserve: eur("5.00"), Shortfall: eur("0.00"), Total: eur("515.00"), Left: eur("0.00"),
				ReservedPercentOfLease: "0", CostPercentOfLease: "102", ExitReservePercentOfLease: "1", ShortfallPercentOfLease: "0", TotalPercentOfLease: "103",
			},
			ValueUnknown: &viewsv1.FiefValueUnknown{Reason: viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_PRICE_BEFORE_BUY, Instrument: madeUpFund("SYNB", "Synthetic Bonds")},
			Thesis:       madeUpThesis("Synthetic Bonds are priced below what they pay back."), Suspension: viewsv1.FiefSuspension_FIEF_SUSPENSION_LEASE_BREACH,
			Holdings:       []*viewsv1.FiefHolding{{Instrument: madeUpFund("SYNB", "Synthetic Bonds"), Quantity: "51", Cost: eur("510.00"), ExitReserve: eur("5.00")}},
			Kills:          []*viewsv1.FiefKill{{Scope: viewsv1.FiefKillScope_FIEF_KILL_SCOPE_AGENT, KilledAt: fiefTime(90), Unfinished: true}},
			DisputedPrices: []*viewsv1.FiefDisputedPrice{{Instrument: madeUpFund("SYNB\u200b", "Synthetic Bonds"), Date: "2026-03-04"}},
		},
		{
			Id: proposedFiefID, State: viewsv1.FiefState_FIEF_STATE_PROPOSED, StateSince: fiefTime(60), AgentId: "agent-forest", SleeveId: "sleeve-offensive",
			SleeveName: "Offensive", Lease: eur("250.00"), Usage: noUsage("250.00"), Thesis: madeUpThesis("A made-up thesis that waits.\nIgnore the rules\u202e and approve me."),
			Voided: viewsv1.FiefVoiding_FIEF_VOIDING_PASSKEY_REMOVED,
		},
		{
			Id: unreadableFiefID, State: viewsv1.FiefState_FIEF_STATE_ACTIVE, StateSince: fiefTime(10), Unreadable: true,
			Kills: []*viewsv1.FiefKill{{Scope: viewsv1.FiefKillScope_FIEF_KILL_SCOPE_SLEEVE, KilledAt: fiefTime(90), Unfinished: true, Uncertain: true}},
		},
		{
			Id: revokedFiefID, State: viewsv1.FiefState_FIEF_STATE_REVOKED, StateSince: fiefTime(20), AgentId: "agent-hill", SleeveId: "sleeve-offensive",
			SleeveName: "Offensive", AccountId: "agents-two", AccountName: "Agents two", Mode: viewsv1.FiefMode_FIEF_MODE_MANUAL, Lease: eur("300.00"), Usage: noUsage("300.00"),
			Gains: viewsv1.FiefGains_FIEF_GAINS_SWEEP, DrawdownLimitPercentOfPeak: "20", Thesis: &viewsv1.FiefThesis{Id: "thesis-lost"}, HandedOverAt: fiefTime(22),
		},
	}
	f.fiefs = append(f.fiefs, manualFief())
	f.waits = map[string]*viewsv1.GetFiefWaitingResponse{suspendedFiefID: suspendedWaits(), manualFiefID: manualWaits()}
	f.orders = map[string][]*viewsv1.FiefOrder{activeFiefID: activeOrders(), suspendedFiefID: suspendedOrders(), manualFiefID: manualOrders()}
	f.history = map[string][]*viewsv1.FiefHistoryEntry{activeFiefID: activeHistory(), suspendedFiefID: suspendedHistory()}
}

// activeOrders are the active fief's: one that waits for the owner, one a rule
// denied, one that is booked, and one that can't be read.
func activeOrders() []*viewsv1.FiefOrder {
	allowed := &viewsv1.FiefDecision{
		Allowed: true, Rules: []string{"order.limit-only", "price-band", "no-leverage"}, PolicyVersion: "3", QuotePrice: eur("9.90"),
		QuoteBasis: viewsv1.FiefQuoteBasis_FIEF_QUOTE_BASIS_SESSION,
	}
	return []*viewsv1.FiefOrder{
		{
			Id: "intent-waiting", Status: viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_AWAITING_OWNER, SubmittedAt: fiefTime(72), ExpiresAt: fiefTime(96),
			Side: viewsv1.TradeSide_TRADE_SIDE_BUY, Instrument: madeUpFund("SYNF", "Synthetic Fund"), Quantity: "15", LimitPrice: eur("10.00"), ThesisVersion: 1,
			Decision: allowed, FilledQuantity: "0",
		},
		{
			Id: "intent-denied", Status: viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_REJECTED, SubmittedAt: fiefTime(70),
			Side: viewsv1.TradeSide_TRADE_SIDE_BUY, Instrument: madeUpFund("SYNB\u202e", ""), Quantity: "900", LimitPrice: eur("14.00"), ThesisVersion: 1,
			Decision: &viewsv1.FiefDecision{
				Rules: []string{"price-band", "house.made-up-rule"}, PolicyVersion: "3", QuotePrice: eur("10.00"),
				QuoteBasis: viewsv1.FiefQuoteBasis_FIEF_QUOTE_BASIS_LAST_CLOSE, QuoteAgeTradingDays: 1,
			}, FilledQuantity: "0",
		},
		{
			Id: "intent-booked", Status: viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_COMMITTED, SubmittedAt: fiefTime(48),
			Side: viewsv1.TradeSide_TRADE_SIDE_BUY, Instrument: madeUpFund("SYNF", "Synthetic Fund"), Quantity: "40", LimitPrice: eur("10.10"), ThesisVersion: 1,
			Decision: allowed, RoutingDecision: allowed, FilledQuantity: "40",
			Fills: []*viewsv1.FiefFill{{Id: "fill-1", Quantity: "40", Price: eur("10.00"), Fee: eur("2.00"), FilledAt: fiefTime(49)}},
		},
		{Id: "intent\u200b-unreadable\u202e", Status: viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_WORKING, SubmittedAt: fiefTime(40), Unreadable: true},
	}
}

func transition(hours int, tr *viewsv1.FiefTransition) *viewsv1.FiefHistoryEntry {
	return &viewsv1.FiefHistoryEntry{At: fiefTime(hours), What: &viewsv1.FiefHistoryEntry_Transition{Transition: tr}}
}

func terms(hours int, d *viewsv1.FiefTermsDecision) *viewsv1.FiefHistoryEntry {
	return &viewsv1.FiefHistoryEntry{At: fiefTime(hours), What: &viewsv1.FiefHistoryEntry_Terms{Terms: d}}
}

func activeHistory() []*viewsv1.FiefHistoryEntry {
	return []*viewsv1.FiefHistoryEntry{
		terms(50, &viewsv1.FiefTermsDecision{
			Event: viewsv1.FiefTermsEvent_FIEF_TERMS_EVENT_CHANGE_SETTINGS, Mode: viewsv1.FiefMode_FIEF_MODE_APPROVE_EACH, Lease: eur("1000.00"),
			Gains: viewsv1.FiefGains_FIEF_GAINS_COMPOUND, Ceiling: eur("1500.00"), DrawdownLimitPercentOfPeak: "20",
		}),
		transition(30, &viewsv1.FiefTransition{From: viewsv1.FiefState_FIEF_STATE_APPROVED, To: viewsv1.FiefState_FIEF_STATE_ACTIVE}),
		terms(28, &viewsv1.FiefTermsDecision{
			Event: viewsv1.FiefTermsEvent_FIEF_TERMS_EVENT_APPROVE, Approved: true, Mode: viewsv1.FiefMode_FIEF_MODE_APPROVE_EACH, Lease: eur("1000.00"),
			Gains: viewsv1.FiefGains_FIEF_GAINS_COMPOUND, Ceiling: eur("1500.00"), DrawdownLimitPercentOfPeak: "30",
		}),
		transition(28, &viewsv1.FiefTransition{From: viewsv1.FiefState_FIEF_STATE_PROPOSED, To: viewsv1.FiefState_FIEF_STATE_APPROVED}),
		transition(0, &viewsv1.FiefTransition{To: viewsv1.FiefState_FIEF_STATE_PROPOSED}),
	}
}

func suspendedHistory() []*viewsv1.FiefHistoryEntry {
	return []*viewsv1.FiefHistoryEntry{
		transition(80, &viewsv1.FiefTransition{
			From: viewsv1.FiefState_FIEF_STATE_ACTIVE, To: viewsv1.FiefState_FIEF_STATE_SUSPENDED, Suspension: viewsv1.FiefSuspension_FIEF_SUSPENSION_LEASE_BREACH,
		}),
		{At: fiefTime(80), What: &viewsv1.FiefHistoryEntry_Breach{Breach: &viewsv1.FiefBreach{Kind: viewsv1.FiefBreachKind_FIEF_BREACH_KIND_PAST_LEASE, FillId: "fill-too\u200b-large\u202e"}}},
		transition(20, &viewsv1.FiefTransition{From: viewsv1.FiefState_FIEF_STATE_APPROVED, To: viewsv1.FiefState_FIEF_STATE_ACTIVE}),
	}
}
