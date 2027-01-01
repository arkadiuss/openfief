// Package agenttest tests an agent without a cluster, an order gateway or a
// broker: Core stands in for the OpenFief core on both sides of the agent
// contract. It wakes the agent over HTTP through the server ServeAgent runs, and
// answers its calls from a Setup.
//
// It checks what the contract says of a request's shape, and nothing of the
// fief's rules: Setup.Verdict stands in for those.
package agenttest

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1/agentv1connect"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

// coreToken is the token Core presents to the agent.
const coreToken = "agenttest-core"

// The sizes of a page of intents.
const (
	defaultPage = 20
	maxPage     = 100
)

// maxPriceDays is how many days apart the first and the last day of ListPrices may be.
const maxPriceDays = 400

// The errors of a refused call, as fixed as the core's.
var (
	errMayNot        = errors.New("this plugin may not make this call")
	errMalformed     = errors.New("malformed request")
	errNoIntent      = errors.New("no such intent")
	errNoReview      = errors.New("a review is required")
	errReviewWritten = errors.New("the wake has a review that says something else")
	errNotNow        = errors.New("the agent may not call now")
	// ErrNeverAwake reports a wake that ended before the agent said it was awake.
	ErrNeverAwake = errors.New("the agent never said that it was awake")
)

var (
	intentIDForm = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	decimalForm  = regexp.MustCompile(`^\d+(\.\d+)?$`)
	zeroForm     = regexp.MustCompile(`^0+(\.0+)?$`)
)

// Setup is the world Core shows an agent. A nil field is an empty message.
type Setup struct {
	Fief   *agentv1.Fief
	Thesis *agentv1.Thesis
	// Prices are the daily closes by ISIN, oldest first.
	Prices map[string][]*agentv1.DailyPrice
	// Verdict answers an intent that is well-formed, whose ID is new. It gets the
	// request and returns the answer; nil takes every intent as
	// INTENT_STATUS_RESERVED.
	Verdict func(req *agentv1.SubmitIntentRequest) *agentv1.SubmitIntentResponse
}

// Core is a stand-in for the OpenFief core. Its methods may be called while a
// wake runs.
type Core struct {
	agentv1connect.UnimplementedAgentToolsServiceHandler

	agent agentv1connect.AgentServiceClient

	mu      sync.Mutex
	setup   Setup
	wake    *agentv1.Wake
	wakes   int
	ended   map[string]bool
	refuse  agentv1.CallRefusalReason
	sent    []*agentv1.SubmitIntentRequest
	intents []*agentv1.Intent
	reviews []writtenReview
}

// writtenReview is a review and the wake it was written in.
type writtenReview struct {
	wake    string
	written *agentv1.WrittenReview
}

// NewCore starts a Core and the agent that does wake. Both stop with the test.
func NewCore(tb testing.TB, setup Setup, wake openfief.WakeFunc) *Core {
	tb.Helper()
	c := &Core{setup: setup, ended: map[string]bool{}}
	mux := http.NewServeMux()
	mux.Handle(agentv1connect.NewAgentToolsServiceHandler(c))
	core := httptest.NewServer(mux)
	tb.Cleanup(core.Close)
	tools := agentv1connect.NewAgentToolsServiceClient(core.Client(), core.URL)

	srv := openfief.NewAgentServer("", wake, tools, verifier{})
	agent := httptest.NewUnstartedServer(srv.Handler)
	agent.Config.Protocols = srv.Protocols
	agent.Config.ReadTimeout = srv.ReadTimeout
	agent.Start()
	tb.Cleanup(agent.Close)
	c.agent = agentv1connect.NewAgentServiceClient(agent.Client(), agent.URL)
	return c
}

type verifier struct{}

// VerifyCore accepts Core's token.
func (verifier) VerifyCore(_ context.Context, token string) error {
	if token != coreToken {
		return openfief.ErrNotCore
	}
	return nil
}

// Run wakes the agent and returns once it has ended the wake: nil when it was
// done, and an error when it failed or never awoke. wake says why; its ID may be
// left empty, and so may all of it.
func (c *Core) Run(ctx context.Context, wake *agentv1.Wake) error {
	started, ok := proto.Clone(wake).(*agentv1.Wake)
	if !ok || started == nil {
		started = &agentv1.Wake{}
	}
	c.mu.Lock()
	c.wakes++
	if started.GetId() == "" {
		started.Id = "wake-" + strconv.Itoa(c.wakes)
	}
	c.wake = started
	c.mu.Unlock()
	defer c.over(started)

	stream, err := c.agent.Wake(ctx, authorized(&agentv1.WakeRequest{WakeId: started.GetId()}))
	if err != nil {
		return fmt.Errorf("wake the agent: %w", err)
	}
	awake := stream.Receive()
	for stream.Receive() { // The contract has one message; the end is what counts.
	}
	if err := errors.Join(stream.Err(), stream.Close()); err != nil {
		return fmt.Errorf("the wake: %w", err)
	}
	if !awake {
		return ErrNeverAwake
	}
	return nil
}

// Stop stops the wake that runs, as the core does, and returns once the agent
// says that nothing of it runs. Without one it does nothing.
func (c *Core) Stop(ctx context.Context) error {
	c.mu.Lock()
	w := c.wake
	c.mu.Unlock()
	if w == nil {
		return nil
	}
	if _, err := c.agent.Stop(ctx, authorized(&agentv1.StopRequest{WakeId: w.GetId()})); err != nil {
		return fmt.Errorf("stop the wake: %w", err)
	}
	return nil
}

// Refuse makes Core refuse every call of the agent from now on, as it does once a
// kill stands, say. CALL_REFUSAL_REASON_UNSPECIFIED ends that.
func (c *Core) Refuse(reason agentv1.CallRefusalReason) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refuse = reason
}

// Update changes what Core shows the agent.
func (c *Core) Update(change func(s *Setup)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	change(&c.setup)
}

// SetIntent replaces what became of an intent the agent sent, such as with a
// fill.
func (c *Core) SetIntent(intent *agentv1.Intent) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if i := c.find(intent.GetId()); i >= 0 {
		c.intents[i] = proto.CloneOf(intent)
	}
}

// Sent returns every intent the agent sent, also those Core refused, in order.
func (c *Core) Sent() []*agentv1.SubmitIntentRequest {
	c.mu.Lock()
	defer c.mu.Unlock()
	return cloneAll(c.sent)
}

// Intents returns the intents Core took, in the order they came.
func (c *Core) Intents() []*agentv1.Intent {
	c.mu.Lock()
	defer c.mu.Unlock()
	return cloneAll(c.intents)
}

// authorized returns a request of the core's.
func authorized[T any](msg *T) *connect.Request[T] {
	req := connect.NewRequest(msg)
	req.Header().Set("Authorization", "Bearer "+coreToken)
	return req
}

// GetWake answers with the wake that runs.
func (c *Core) GetWake(_ context.Context, req *connect.Request[agentv1.GetWakeRequest]) (*connect.Response[agentv1.GetWakeResponse], error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if refusal := c.refusal(req.Msg.GetWakeId()); refusal != nil {
		return nil, refusal
	}
	out := &agentv1.GetWakeResponse{Wake: proto.CloneOf(c.wake)}
	if n := len(c.reviews); n > 0 {
		out.LastReview = proto.CloneOf(c.reviews[n-1].written)
	}
	return connect.NewResponse(out), nil
}

// WriteReview keeps the wake's review. As the core does it takes the same one again and no other
// one; it checks none of the contract's limits.
func (c *Core) WriteReview(_ context.Context, req *connect.Request[agentv1.WriteReviewRequest]) (*connect.Response[agentv1.WriteReviewResponse], error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if refusal := c.refusal(req.Msg.GetWakeId()); refusal != nil {
		return nil, refusal
	}
	if req.Msg.GetReview() == nil {
		return nil, refuse(connect.CodeInvalidArgument, errNoReview)
	}
	if n := len(c.reviews); n > 0 && c.reviews[n-1].wake == req.Msg.GetWakeId() {
		if !proto.Equal(c.reviews[n-1].written.GetReview(), req.Msg.GetReview()) {
			return nil, refuse(connect.CodeAlreadyExists, errReviewWritten)
		}
		return connect.NewResponse(&agentv1.WriteReviewResponse{}), nil
	}
	c.reviews = append(c.reviews, writtenReview{wake: req.Msg.GetWakeId(), written: &agentv1.WrittenReview{
		Review: proto.CloneOf(req.Msg.GetReview()), ThesisVersion: c.setup.Thesis.GetVersion(), WrittenAt: timestamppb.Now(),
	}})
	return connect.NewResponse(&agentv1.WriteReviewResponse{}), nil
}

// Reviews returns the reviews the agent wrote, oldest first.
func (c *Core) Reviews() []*agentv1.Review {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]*agentv1.Review, 0, len(c.reviews))
	for _, r := range c.reviews {
		out = append(out, proto.CloneOf(r.written.GetReview()))
	}
	return out
}

// GetFief answers with Setup.Fief.
func (c *Core) GetFief(_ context.Context, req *connect.Request[agentv1.GetFiefRequest]) (*connect.Response[agentv1.GetFiefResponse], error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if refusal := c.refusal(req.Msg.GetWakeId()); refusal != nil {
		return nil, refusal
	}
	return connect.NewResponse(&agentv1.GetFiefResponse{Fief: proto.CloneOf(c.setup.Fief)}), nil
}

// GetThesis answers with Setup.Thesis.
func (c *Core) GetThesis(_ context.Context, req *connect.Request[agentv1.GetThesisRequest]) (*connect.Response[agentv1.GetThesisResponse], error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if refusal := c.refusal(req.Msg.GetWakeId()); refusal != nil {
		return nil, refusal
	}
	return connect.NewResponse(&agentv1.GetThesisResponse{Thesis: proto.CloneOf(c.setup.Thesis)}), nil
}

// ListPrices answers from Setup.Prices, for the instruments the fief lists or
// holds.
func (c *Core) ListPrices(_ context.Context, req *connect.Request[agentv1.ListPricesRequest]) (*connect.Response[agentv1.ListPricesResponse], error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if refusal := c.refusal(req.Msg.GetWakeId()); refusal != nil {
		return nil, refusal
	}
	asked := req.Msg.GetInstrument()
	known := slices.ContainsFunc(c.setup.Fief.GetInstruments(), func(i *agentv1.Instrument) bool { return proto.Equal(i, asked) }) ||
		slices.ContainsFunc(c.setup.Fief.GetHoldings(), func(h *agentv1.Holding) bool { return proto.Equal(h.GetInstrument(), asked) })
	if !known {
		return nil, refuse(connect.CodePermissionDenied, errMayNot)
	}
	if !pricedDays(req.Msg.GetFrom(), req.Msg.GetTo()) {
		return nil, refuse(connect.CodeInvalidArgument, errMalformed)
	}
	var out []*agentv1.DailyPrice
	for _, p := range c.setup.Prices[asked.GetIsin()] {
		if p.GetDate() >= req.Msg.GetFrom() && p.GetDate() <= req.Msg.GetTo() {
			out = append(out, proto.CloneOf(p))
		}
	}
	return connect.NewResponse(&agentv1.ListPricesResponse{Prices: out}), nil
}

// pricedDays reports whether the contract allows a request for the closes from one day
// to another.
func pricedDays(from, to string) bool {
	first, err := time.Parse(time.DateOnly, from)
	if err != nil {
		return false
	}
	last, err := time.Parse(time.DateOnly, to)
	return err == nil && !last.Before(first) && !last.After(first.AddDate(0, 0, maxPriceDays))
}

// SubmitIntent refuses an intent the contract doesn't allow and hands any other
// to Setup.Verdict.
func (c *Core) SubmitIntent(_ context.Context, req *connect.Request[agentv1.SubmitIntentRequest]) (*connect.Response[agentv1.SubmitIntentResponse], error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if refusal := c.refusal(req.Msg.GetWakeId()); refusal != nil {
		return nil, refusal
	}
	c.sent = append(c.sent, proto.CloneOf(req.Msg))
	switch {
	case !wellFormed(req.Msg), !inLeaseCurrency(&c.setup, req.Msg.GetLimitPrice()):
		return refused(agentv1.IntentRefusal_INTENT_REFUSAL_INVALID), nil
	case c.find(req.Msg.GetIntentId()) >= 0:
		return refused(agentv1.IntentRefusal_INTENT_REFUSAL_ID_TAKEN), nil
	}
	resp := &agentv1.SubmitIntentResponse{Result: &agentv1.SubmitIntentResponse_Intent{
		Intent: Taken(req.Msg, agentv1.IntentStatus_INTENT_STATUS_RESERVED),
	}}
	if c.setup.Verdict != nil {
		resp = proto.CloneOf(c.setup.Verdict(proto.CloneOf(req.Msg)))
	}
	if intent := resp.GetIntent(); intent != nil {
		c.intents = append(c.intents, proto.CloneOf(intent))
	}
	return connect.NewResponse(resp), nil
}

func refused(r agentv1.IntentRefusal) *connect.Response[agentv1.SubmitIntentResponse] {
	return connect.NewResponse(&agentv1.SubmitIntentResponse{Result: &agentv1.SubmitIntentResponse_Refusal{Refusal: r}})
}

// Taken returns the intent the core keeps of req, in status, submitted now.
func Taken(req *agentv1.SubmitIntentRequest, status agentv1.IntentStatus) *agentv1.Intent {
	return &agentv1.Intent{
		Id: req.GetIntentId(), Instrument: req.GetInstrument(), Side: req.GetSide(), Quantity: req.GetQuantity(),
		LimitPrice: req.GetLimitPrice(), ThesisVersion: req.GetThesisVersion(), SubmittedAt: timestamppb.Now(),
		ExpiresAt: req.GetExpiresAt(), Status: status, FilledQuantity: "0",
	}
}

// wellFormed reports whether the contract allows the request's shape.
func wellFormed(m *agentv1.SubmitIntentRequest) bool {
	side := m.GetSide() == agentv1.Side_SIDE_BUY || m.GetSide() == agentv1.Side_SIDE_SELL
	return intentIDForm.MatchString(m.GetIntentId()) && side &&
		m.GetInstrument().GetIsin() != "" && m.GetInstrument().GetSymbol() != "" &&
		positive(m.GetQuantity()) && positive(m.GetLimitPrice().GetAmount()) && m.GetLimitPrice().GetCurrency() != "" &&
		m.GetThesisVersion() > 0
}

// inLeaseCurrency reports whether a price is in the lease's currency. A Setup without a
// lease takes any.
func inLeaseCurrency(setup *Setup, price *agentv1.Money) bool {
	lease := setup.Fief.GetLease().GetCurrency()
	return lease == "" || price.GetCurrency() == lease
}

func positive(decimal string) bool {
	return decimalForm.MatchString(decimal) && !zeroForm.MatchString(decimal)
}

// GetIntent answers with an intent Core took.
func (c *Core) GetIntent(_ context.Context, req *connect.Request[agentv1.GetIntentRequest]) (*connect.Response[agentv1.GetIntentResponse], error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if refusal := c.refusal(req.Msg.GetWakeId()); refusal != nil {
		return nil, refusal
	}
	i := c.find(req.Msg.GetIntentId())
	if i < 0 {
		return nil, refuse(connect.CodeNotFound, errNoIntent)
	}
	return connect.NewResponse(&agentv1.GetIntentResponse{Intent: proto.CloneOf(c.intents[i])}), nil
}

// ListIntents answers with the intents Core took, the latest first.
func (c *Core) ListIntents(_ context.Context, req *connect.Request[agentv1.ListIntentsRequest]) (*connect.Response[agentv1.ListIntentsResponse], error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if refusal := c.refusal(req.Msg.GetWakeId()); refusal != nil {
		return nil, refusal
	}
	at, err := page(req.Msg)
	if err != nil {
		return nil, refuse(connect.CodeInvalidArgument, err)
	}
	var all []*agentv1.Intent
	for _, i := range slices.Backward(c.intents) {
		if !req.Msg.GetOpenOnly() || Open(i.GetStatus()) {
			all = append(all, i)
		}
	}
	resp := &agentv1.ListIntentsResponse{Intents: cloneAll(all[min(at.skip, len(all)):min(at.skip+at.size, len(all))])}
	if at.skip+at.size < len(all) {
		resp.NextPageToken = strconv.Itoa(at.skip + at.size)
	}
	return connect.NewResponse(resp), nil
}

// span is a page of a list: how many come before it and how many it holds.
type span struct{ skip, size int }

// page returns the page a request asks for, or errMalformed for one the contract
// doesn't allow.
func page(m *agentv1.ListIntentsRequest) (span, error) {
	at := span{size: int(m.GetPageSize())}
	if at.size == 0 {
		at.size = defaultPage
	}
	if at.size < 0 || at.size > maxPage {
		return span{}, errMalformed
	}
	if token := m.GetPageToken(); token != "" {
		n, err := strconv.Atoi(token)
		if err != nil || n < 0 {
			return span{}, errMalformed
		}
		at.skip = n
	}
	return at, nil
}

// Open reports whether an intent in this status may still be filled.
func Open(s agentv1.IntentStatus) bool {
	switch s {
	case agentv1.IntentStatus_INTENT_STATUS_RESERVED, agentv1.IntentStatus_INTENT_STATUS_AWAITING_OWNER,
		agentv1.IntentStatus_INTENT_STATUS_ROUTED, agentv1.IntentStatus_INTENT_STATUS_WORKING,
		agentv1.IntentStatus_INTENT_STATUS_PARTIALLY_FILLED:
		return true
	case agentv1.IntentStatus_INTENT_STATUS_UNSPECIFIED, agentv1.IntentStatus_INTENT_STATUS_REJECTED,
		agentv1.IntentStatus_INTENT_STATUS_ENDED, agentv1.IntentStatus_INTENT_STATUS_FILLED,
		agentv1.IntentStatus_INTENT_STATUS_CANCELLED:
	}
	return false
}

// WithdrawIntent ends an intent that is no order yet at once. One that is an
// order stays as it is until SetIntent changes it, as a broker takes its time.
func (c *Core) WithdrawIntent(_ context.Context, req *connect.Request[agentv1.WithdrawIntentRequest]) (*connect.Response[agentv1.WithdrawIntentResponse], error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if refusal := c.refusal(req.Msg.GetWakeId()); refusal != nil {
		return nil, refusal
	}
	i := c.find(req.Msg.GetIntentId())
	if i < 0 {
		return nil, refuse(connect.CodeNotFound, errNoIntent)
	}
	intent := c.intents[i]
	if s := intent.GetStatus(); s == agentv1.IntentStatus_INTENT_STATUS_RESERVED || s == agentv1.IntentStatus_INTENT_STATUS_AWAITING_OWNER {
		intent.Status = agentv1.IntentStatus_INTENT_STATUS_ENDED
		intent.EndReason = agentv1.IntentEndReason_INTENT_END_REASON_WITHDRAWN
	}
	return connect.NewResponse(&agentv1.WithdrawIntentResponse{Intent: proto.CloneOf(intent)}), nil
}

// over refuses the calls of a wake that has ended.
func (c *Core) over(w *agentv1.Wake) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ended[w.GetId()] = true
	if c.wake == w {
		c.wake = nil
	}
}

// refusal refuses a call as the core does: one that isn't made in the wake that
// runs, or that Refuse refuses. The caller holds c.mu.
func (c *Core) refusal(wakeID string) *connect.Error {
	reason := c.refuse
	if c.wake == nil || c.wake.GetId() != wakeID {
		if !c.ended[wakeID] {
			return connect.NewError(connect.CodePermissionDenied, errMayNot)
		}
		reason = agentv1.CallRefusalReason_CALL_REFUSAL_REASON_WAKE_OVER
	}
	if reason == agentv1.CallRefusalReason_CALL_REFUSAL_REASON_UNSPECIFIED {
		return nil
	}
	err := connect.NewError(connect.CodeFailedPrecondition, errNotNow)
	detail, detailErr := connect.NewErrorDetail(&agentv1.CallRefusal{Reason: reason})
	if detailErr != nil {
		return connect.NewError(connect.CodeInternal, detailErr)
	}
	err.AddDetail(detail)
	return err
}

// find returns the index of an intent, or -1. The caller holds c.mu.
func (c *Core) find(id string) int {
	return slices.IndexFunc(c.intents, func(i *agentv1.Intent) bool { return i.GetId() == id })
}

// refuse returns the error of a refused call.
func refuse(code connect.Code, err error) *connect.Error { return connect.NewError(code, err) }

// cloneAll copies messages, so that no caller shares Core's.
func cloneAll[M proto.Message](ms []M) []M {
	out := make([]M, 0, len(ms))
	for _, m := range ms {
		out = append(out, proto.CloneOf(m))
	}
	return out
}
