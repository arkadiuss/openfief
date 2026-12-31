package connectapi_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/selling"
	"github.com/arkadiuss/openfief/internal/views/connectapi"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// salePorts are the SaleService's ports: they keep what they were asked, and answer with what is set,
// or with the error every call returns.
type salePorts struct {
	fiefPorts

	preview views.SalePreview
	result  views.SaleResult
	asked   []string
}

func (p *salePorts) CheckOwner(ctx context.Context, origin, token string) error {
	if token == "" {
		return selling.ErrNoSession
	}
	if token == "viewer" {
		return selling.ErrNotOwner
	}
	return p.fiefPorts.CheckOwner(ctx, origin, token)
}

func (p *salePorts) Preview(_ context.Context, of *views.SaleOf, below *kernel.Decimal) (views.SalePreview, error) {
	p.asked = append(p.asked, fmt.Sprintf("preview %v%s %v at %v", of.Fiefs, of.Order, of.Scope, below))
	return p.preview, p.err
}

func (p *salePorts) Begin(_ context.Context, _ selling.Caller, o *views.SaleOrder) (selling.Ceremony, error) {
	var line strings.Builder
	line.WriteString("begin " + o.BelowPercent.String())
	for i := range o.Holdings {
		h := &o.Holdings[i]
		fmt.Fprintf(&line, " %s %s %s %s", h.Fief, h.Instrument.Symbol, h.Units, h.Pricing)
		if h.Price != nil {
			line.WriteString(" " + h.Price.String())
		}
	}
	p.asked = append(p.asked, line.String())
	return selling.Ceremony{ID: "ceremony", Options: []byte("{}"), ExpiresAt: time.Date(2026, 3, 2, 10, 5, 0, 0, time.UTC)}, p.err
}

func (p *salePorts) Sell(_ context.Context, _ selling.Caller, ceremony string, _ []byte) (views.SaleResult, error) {
	p.asked = append(p.asked, "sell "+ceremony)
	return p.result, p.err
}

func (p *salePorts) Cancel(_ context.Context, _ selling.Caller, order string) error {
	p.asked = append(p.asked, "cancel "+order)
	return p.err
}

func saleClient(t *testing.T, p *salePorts, log *bytes.Buffer) viewsv1connect.SaleServiceClient { //nolint:ireturn // the generated client is an interface
	t.Helper()
	through := connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc { return next })
	mux := http.NewServeMux()
	mux.Handle(connectapi.NewSales(selling.New(p, p), through, slog.New(slog.NewTextHandler(log, nil))))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return viewsv1connect.NewSaleServiceClient(srv.Client(), srv.URL)
}

// saleISIN is a made-up instrument's.
const saleISIN = "XS0000000009"

func aSaleOf(session string, change func(*viewsv1.SaleOrderHolding)) *viewsv1.BeginSaleRequest {
	h := &viewsv1.SaleOrderHolding{
		FiefId: "fief-1", Instrument: &viewsv1.Instrument{Isin: saleISIN, Symbol: "SYNF"}, Quantity: "2", Pricing: viewsv1.SalePricing_SALE_PRICING_PERCENT,
	}
	change(h)
	return &viewsv1.BeginSaleRequest{SessionToken: session, BelowPercent: "3", Holdings: []*viewsv1.SaleOrderHolding{h}}
}

// saleCalls makes each call of the service in the session.
func saleCalls(ctx context.Context, c viewsv1connect.SaleServiceClient, session string) map[string]error {
	out := map[string]error{}
	_, out["PreviewSale"] = c.PreviewSale(ctx, connect.NewRequest(&viewsv1.PreviewSaleRequest{SessionToken: session, FiefIds: []string{"fief-1"}}))
	_, out["BeginSale"] = c.BeginSale(ctx, connect.NewRequest(aSaleOf(session, func(*viewsv1.SaleOrderHolding) {})))
	_, out["CancelSale"] = c.CancelSale(ctx, connect.NewRequest(&viewsv1.CancelSaleRequest{SessionToken: session, OrderId: "sale-1"}))
	_, out["Sell"] = c.Sell(ctx, connect.NewRequest(&viewsv1.SellRequest{SessionToken: session, CeremonyId: "ceremony", CredentialJson: theCredential}))
	return out
}

// TestOnlyTheOwnerIsServedSales calls each without the owner's session. Sell checks the session itself,
// with the signature.
func TestOnlyTheOwnerIsServedSales(t *testing.T) {
	t.Parallel()
	for session, want := range map[string]connect.Code{"": connect.CodeUnauthenticated, "viewer": connect.CodePermissionDenied} {
		p := &salePorts{}
		for name, err := range saleCalls(t.Context(), saleClient(t, p, &bytes.Buffer{}), session) {
			if name != "Sell" && connect.CodeOf(err) != want {
				t.Errorf("%s in the session %q: %v, want %s", name, session, err, want)
			}
		}
		if len(p.asked) != 1 {
			t.Errorf("the core was asked %q, want only the signed sale", p.asked)
		}
	}
}

// TestASaleOfNothingIsRefused previews and begins sales that name nothing, or nothing that can be sold.
func TestASaleOfNothingIsRefused(t *testing.T) {
	t.Parallel()
	p := &salePorts{}
	c := saleClient(t, p, &bytes.Buffer{})
	for name, m := range map[string]*viewsv1.PreviewSaleRequest{
		"no fief":              {},
		"a fief without an ID": {FiefIds: []string{""}},
		"a fief and an order":  {FiefIds: []string{"fief-1"}, OrderId: "sale-1"},
		"a scope of no kind":   {Scope: &viewsv1.KillScope{Id: "agent-1"}},
		"a percentage in text": {FiefIds: []string{"fief-1"}, BelowPercent: "three"},
	} {
		m.SessionToken = "owner"
		if _, err := c.PreviewSale(t.Context(), connect.NewRequest(m)); connect.CodeOf(err) != connect.CodeInvalidArgument {
			t.Errorf("previewing %s: %v, want %s", name, err, connect.CodeInvalidArgument)
		}
	}
	price := func(amount, currency string) *viewsv1.Money {
		return &viewsv1.Money{Amount: amount, Currency: currency}
	}
	owners := viewsv1.SalePricing_SALE_PRICING_PRICE
	for name, change := range map[string]func(*viewsv1.SaleOrderHolding){
		"no fief":                    func(h *viewsv1.SaleOrderHolding) { h.FiefId = "" },
		"no units":                   func(h *viewsv1.SaleOrderHolding) { h.Quantity = "0" },
		"units in text":              func(h *viewsv1.SaleOrderHolding) { h.Quantity = "two" },
		"no instrument":              func(h *viewsv1.SaleOrderHolding) { h.Instrument = nil },
		"no pricing":                 func(h *viewsv1.SaleOrderHolding) { h.Pricing = 0 },
		"a later pricing":            func(h *viewsv1.SaleOrderHolding) { h.Pricing = 99 },
		"the owner's without one":    func(h *viewsv1.SaleOrderHolding) { h.Pricing = owners },
		"a percentage with a price":  func(h *viewsv1.SaleOrderHolding) { h.Price = price("9.50", "PLN") },
		"a price of nothing":         func(h *viewsv1.SaleOrderHolding) { h.Pricing, h.Price = owners, price("0", "PLN") },
		"a price without a currency": func(h *viewsv1.SaleOrderHolding) { h.Pricing, h.Price = owners, price("9.50", "") },
		"a price in text":            func(h *viewsv1.SaleOrderHolding) { h.Pricing, h.Price = owners, price("nine", "PLN") },
	} {
		if _, err := c.BeginSale(t.Context(), connect.NewRequest(aSaleOf("owner", change))); connect.CodeOf(err) != connect.CodeInvalidArgument {
			t.Errorf("beginning %s: %v, want %s", name, err, connect.CodeInvalidArgument)
		}
	}
	if _, err := c.BeginSale(t.Context(), connect.NewRequest(&viewsv1.BeginSaleRequest{SessionToken: "owner", BelowPercent: "3"})); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("beginning one of no holdings: %v", err)
	}
	many := aSaleOf("owner", func(*viewsv1.SaleOrderHolding) {})
	for len(many.GetHoldings()) <= views.MaxSaleHoldings {
		many.Holdings = append(many.Holdings, many.GetHoldings()[0])
	}
	if _, err := c.BeginSale(t.Context(), connect.NewRequest(many)); saleReason(err) != viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_TOO_MANY_HOLDINGS {
		t.Errorf("beginning one of %d holdings: %v", len(many.GetHoldings()), err)
	}
	if len(p.asked) != 0 {
		t.Errorf("the core was asked %q", p.asked)
	}
}

// TestWhatASaleSays checks the preview, the holdings that are signed, and the result by fief.
func TestWhatASaleSays(t *testing.T) {
	t.Parallel()
	pln, err := kernel.ParseCurrency("PLN")
	if err != nil {
		t.Fatal(err)
	}
	money := func(text string) *kernel.Money {
		m, bad := kernel.ParseMoney(text, pln)
		if bad != nil {
			t.Fatal(bad)
		}
		return &m
	}
	isin, err := ledger.ParseISIN(saleISIN)
	if err != nil {
		t.Fatal(err)
	}
	in := ledger.Instrument{ISIN: isin, Symbol: "SYNF"}
	p := &salePorts{
		preview: views.SalePreview{BelowPercent: kernel.NewDecimal(3, 0), Trading: true, Fiefs: []views.SaleFief{{
			ID: "fief-1", Agent: "agent-1", SleeveName: "Offensive", AccountName: "Agents", State: "suspended", Currency: pln, ByHand: true, Sellable: true,
			Holdings: []views.SaleHolding{
				{Instrument: in, Units: kernel.NewQuantity(kernel.NewDecimal(2, 0)), Latest: money("9.50"), Lowest: money("9.22"), AgeTradingDays: 1},
				{Instrument: in, Units: kernel.NewQuantity(kernel.NewDecimal(3, 0)), OnSale: kernel.NewQuantity(kernel.NewDecimal(4, 0)), CloseUnknown: true},
			},
		}}},
		result: views.SaleResult{BelowPercent: kernel.NewDecimal(3, 0), Fiefs: []views.SoldFief{
			{ID: "fief-1", Outcome: views.SaleSold, Orders: 2, Unpriced: 1, OpenEnded: 1},
			{ID: "fief-2", Outcome: views.SaleChanged},
			{ID: "fief-3", Outcome: views.SaleFailed},
			{ID: "fief-4", Outcome: views.SaleNoConnection},
		}},
	}
	c := saleClient(t, p, &bytes.Buffer{})
	seen, err := c.PreviewSale(t.Context(), connect.NewRequest(&viewsv1.PreviewSaleRequest{SessionToken: "owner", Scope: agentScope(), BelowPercent: "3"}))
	if err != nil {
		t.Fatal(err)
	}
	traded := &viewsv1.Instrument{Isin: saleISIN, Symbol: "SYNF"}
	want := &viewsv1.PreviewSaleResponse{BelowPercent: "3", Trading: true, MaxHoldings: 200, Fiefs: []*viewsv1.SaleFief{{
		FiefId: "fief-1", AgentId: "agent-1", SleeveName: "Offensive", AccountName: "Agents", State: viewsv1.FiefState_FIEF_STATE_SUSPENDED, Currency: "PLN", ByHand: true, Sellable: true,
		Holdings: []*viewsv1.SaleHolding{
			{Instrument: traded, Quantity: "2", LatestPrice: &viewsv1.Money{Amount: "9.5", Currency: "PLN"}, LowestPrice: &viewsv1.Money{Amount: "9.22", Currency: "PLN"}, PriceAgeTradingDays: 1, OnSaleQuantity: "0"},
			{Instrument: traded, Quantity: "3", OnSaleQuantity: "4", CloseUnknown: true},
		},
	}}}
	if diff := cmp.Diff(want, seen.Msg, protocmp.Transform()); diff != "" {
		t.Errorf("the preview (-want +got):\n%s", diff)
	}
	if _, err = c.BeginSale(t.Context(), connect.NewRequest(aSaleOf("owner", func(h *viewsv1.SaleOrderHolding) {
		h.Pricing, h.Price = viewsv1.SalePricing_SALE_PRICING_PRICE, &viewsv1.Money{Amount: "9.40", Currency: "PLN"}
	}))); err != nil {
		t.Fatal(err)
	}
	if got := p.asked[len(p.asked)-1]; !strings.HasPrefix(got, "begin 3 fief-1 SYNF 2 price 9.4 PLN") {
		t.Errorf("the core was asked to have %q signed", got)
	}
	sold, err := c.Sell(t.Context(), connect.NewRequest(&viewsv1.SellRequest{SessionToken: "owner", CeremonyId: "ceremony"}))
	if err != nil {
		t.Fatal(err)
	}
	did := &viewsv1.SellResponse{BelowPercent: "3", Fiefs: []*viewsv1.SoldFief{
		{FiefId: "fief-1", Outcome: viewsv1.SaleOutcome_SALE_OUTCOME_SOLD, Orders: 2, Unpriced: 1, OpenEnded: 1},
		{FiefId: "fief-2", Outcome: viewsv1.SaleOutcome_SALE_OUTCOME_CHANGED},
		{FiefId: "fief-3", Outcome: viewsv1.SaleOutcome_SALE_OUTCOME_FAILED},
		{FiefId: "fief-4", Outcome: viewsv1.SaleOutcome_SALE_OUTCOME_NO_CONNECTION},
	}}
	if diff := cmp.Diff(did, sold.Msg, protocmp.Transform()); diff != "" {
		t.Errorf("the sale (-want +got):\n%s", diff)
	}
}

// TestWhatASaleThatIsRefusedSays checks the code, the reason and the log of each error. No line has any
// part of the signature.
func TestWhatASaleThatIsRefusedSays(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		err    error
		code   connect.Code
		reason viewsv1.SaleRefusalReason
	}{
		{selling.ErrNoSession, connect.CodeUnauthenticated, 0},
		{selling.ErrNotOwner, connect.CodePermissionDenied, 0},
		{selling.ErrUnknown, connect.CodeNotFound, 0},
		{selling.ErrInvalidPercent, connect.CodeInvalidArgument, 0},
		{selling.ErrNoPasskey, connect.CodeFailedPrecondition, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_NO_PASSKEY},
		{selling.ErrNotSigned, connect.CodeFailedPrecondition, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_NOT_SIGNED},
		{selling.ErrCeremonyOver, connect.CodeFailedPrecondition, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_CEREMONY_OVER},
		{selling.ErrTradingOff, connect.CodeFailedPrecondition, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_TRADING_OFF},
		{selling.ErrNotASale, connect.CodeFailedPrecondition, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_NOT_A_SALE},
		{selling.ErrCancelUnconfirmed, connect.CodeFailedPrecondition, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_CANCEL_UNCONFIRMED},
		{views.ErrSaleTooLarge, connect.CodeFailedPrecondition, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_TOO_MANY_HOLDINGS},
		{selling.ErrPlacedByHand, connect.CodeFailedPrecondition, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_PLACED_BY_HAND},
		{selling.ErrTransactionHeld, connect.CodeFailedPrecondition, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_TRANSACTION_HELD},
		{selling.ErrSaleMovedOn, connect.CodeFailedPrecondition, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_SALE_MOVED_ON},
		{errUnread, connect.CodeInternal, 0},
	} {
		p, log := &salePorts{}, &bytes.Buffer{}
		p.err = fmt.Errorf("at the store: %w", tt.err)
		_, err := saleClient(t, p, log).Sell(t.Context(), connect.NewRequest(&viewsv1.SellRequest{SessionToken: "owner", CeremonyId: "ceremony", CredentialJson: theCredential}))
		if connect.CodeOf(err) != tt.code || saleReason(err) != tt.reason {
			t.Errorf("%v: %v for %s, want %s for %s", tt.err, err, saleReason(err), tt.code, tt.reason)
		}
		if strings.Contains(err.Error(), "store") || strings.Contains(log.String(), "part-of-a-signature") || strings.Contains(log.String(), "agent-1") {
			t.Errorf("%v: the caller reads %q and the log says %q", tt.err, err, log)
		}
	}
}

// errUnread is a failure that names what no caller and no log may read.
var errUnread = errors.New("a table of agent-1")

func saleReason(err error) viewsv1.SaleRefusalReason {
	var ce *connect.Error
	if !errors.As(err, &ce) {
		return 0
	}
	for _, d := range ce.Details() {
		if msg, bad := d.Value(); bad == nil {
			if r, is := msg.(*viewsv1.SaleRefused); is {
				return r.GetReason()
			}
		}
	}
	return 0
}
