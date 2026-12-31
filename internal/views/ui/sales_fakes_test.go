package ui

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"sync"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// fakeSales is an in-memory SaleService that says what is set. It takes any credential that isn't empty
// as a signature, once for each ceremony.
type fakeSales struct {
	viewsv1connect.UnimplementedSaleServiceHandler

	mu    sync.Mutex
	fiefs []*viewsv1.SaleFief
	// asked, begun and cancelled are the last request of each kind.
	asked     *viewsv1.PreviewSaleRequest
	begun     *viewsv1.BeginSaleRequest
	cancelled string
	open      bool
	noTrading bool
	// most is how many holdings one sale takes, 0 for a core that doesn't say.
	most int32
	// outcomes are what comes of each fief's sale, sold for one that has none.
	outcomes map[string]*viewsv1.SoldFief
	// ordered, if set, is told of each sale that is ordered.
	ordered func(fief string, sale *viewsv1.FiefOrder)
	// silent has the sale run and the answer get lost.
	silent bool
	// refuses is why everything but the preview does nothing, and previewErr what the preview answers.
	refuses    viewsv1.SaleRefusalReason
	previewErr error
}

// saleOfTwo is a suspended fief with a holding that has a price and one that hasn't.
func saleOfTwo() *viewsv1.SaleFief {
	return &viewsv1.SaleFief{
		FiefId: suspendedFiefID, AgentId: "agent-river", SleeveName: "Offensive", AccountName: "Agents two", State: viewsv1.FiefState_FIEF_STATE_SUSPENDED,
		Currency: "EUR", Connected: true, Sellable: true,
		Holdings: []*viewsv1.SaleHolding{
			{Instrument: madeUpFund("SYNB", "Synthetic Bonds"), Quantity: "51", LatestPrice: eur("9.50"), LowestPrice: eur("9.22"), PriceAgeTradingDays: 1},
			{Instrument: madeUpFund("SYNF", "Synthetic Fund"), Quantity: "4"},
		},
	}
}

func (f *fakeSales) PreviewSale(_ context.Context, r *connect.Request[viewsv1.PreviewSaleRequest]) (*connect.Response[viewsv1.PreviewSaleResponse], error) {
	if err := f.admit(r.Header().Get("Authorization"), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.asked = r.Msg
	if f.previewErr != nil {
		return nil, f.previewErr
	}
	below := r.Msg.GetBelowPercent()
	if below == "" {
		below = "3"
	}
	fiefs := make([]*viewsv1.SaleFief, 0, len(f.fiefs))
	for _, s := range f.fiefs { // a sale changes them while this answer is written
		fiefs = append(fiefs, proto.CloneOf(s))
	}
	return connect.NewResponse(&viewsv1.PreviewSaleResponse{Fiefs: fiefs, BelowPercent: below, Trading: !f.noTrading, MaxHoldings: f.most}), nil
}

func (f *fakeSales) BeginSale(_ context.Context, r *connect.Request[viewsv1.BeginSaleRequest]) (*connect.Response[viewsv1.BeginSaleResponse], error) {
	if err := f.admit(r.Header().Get("Authorization"), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if err := f.refusal(); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.begun, f.open = r.Msg, true
	return connect.NewResponse(&viewsv1.BeginSaleResponse{CeremonyId: "c-sale", OptionsJson: checkOptions, ExpiresAt: timestamppb.Now()}), nil
}

func (f *fakeSales) Sell(_ context.Context, r *connect.Request[viewsv1.SellRequest]) (*connect.Response[viewsv1.SellResponse], error) {
	if err := f.admit(r.Header().Get("Authorization"), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if err := f.refusal(); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.open || r.Msg.GetCeremonyId() != "c-sale" || r.Msg.GetCredentialJson() == "" {
		return nil, codeErr(connect.CodeInvalidArgument, errNothingDone)
	}
	f.open = false
	if f.silent {
		return nil, codeErr(connect.CodeUnavailable, nil)
	}
	out, seen := &viewsv1.SellResponse{BelowPercent: f.begun.GetBelowPercent()}, []string{}
	for _, h := range f.begun.GetHoldings() {
		if slices.Contains(seen, h.GetFiefId()) {
			continue
		}
		seen = append(seen, h.GetFiefId())
		did := f.outcomes[h.GetFiefId()]
		if did == nil {
			did = f.sellAll(h.GetFiefId())
		}
		out.Fiefs = append(out.Fiefs, did)
	}
	return connect.NewResponse(out), nil
}

func (f *fakeSales) CancelSale(_ context.Context, r *connect.Request[viewsv1.CancelSaleRequest]) (*connect.Response[viewsv1.CancelSaleResponse], error) {
	if err := f.admit(r.Header().Get("Authorization"), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if err := f.refusal(); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cancelled = r.Msg.GetOrderId()
	return connect.NewResponse(&viewsv1.CancelSaleResponse{}), nil
}

// sellAll orders the sale of each holding of the fief that was signed with a price, as the core does: a
// fief that no longer has just the units that were signed is left alone, and units on sale aren't sold
// again.
func (f *fakeSales) sellAll(id string) *viewsv1.SoldFief {
	out := &viewsv1.SoldFief{FiefId: id, Outcome: viewsv1.SaleOutcome_SALE_OUTCOME_CHANGED}
	free, signed := map[string]string{}, map[string]string{}
	pricing := map[string]*viewsv1.SaleOrderHolding{}
	for _, h := range f.begun.GetHoldings() {
		if h.GetFiefId() == id {
			signed[h.GetInstrument().GetSymbol()], pricing[h.GetInstrument().GetSymbol()] = h.GetQuantity(), h
		}
	}
	held := f.toSell(id)
	for _, h := range held {
		free[h.GetInstrument().GetSymbol()] = h.GetQuantity()
	}
	if !maps.Equal(free, signed) {
		return out
	}
	out.Outcome = viewsv1.SaleOutcome_SALE_OUTCOME_SOLD
	for _, h := range held {
		as := pricing[h.GetInstrument().GetSymbol()]
		if as.GetPricing() == viewsv1.SalePricing_SALE_PRICING_LEFT {
			out.Unpriced++
			continue
		}
		out.Orders++
		if h.GetCloseUnknown() {
			out.OpenEnded++
		}
		f.order(id, h, cmp.Or(h.GetLowestPrice(), as.GetPrice()))
	}
	return out
}

// toSell returns the fief's holdings with units that aren't on sale.
func (f *fakeSales) toSell(id string) []*viewsv1.SaleHolding {
	var out []*viewsv1.SaleHolding
	for _, s := range f.fiefs {
		for _, h := range s.GetHoldings() {
			if s.GetFiefId() == id && h.GetQuantity() != "0" {
				out = append(out, h)
			}
		}
	}
	return out
}

// order puts all of the holding on sale at limit.
func (f *fakeSales) order(fief string, h *viewsv1.SaleHolding, limit *viewsv1.Money) {
	if f.ordered != nil {
		f.ordered(fief, &viewsv1.FiefOrder{
			Id: "sale-" + h.GetInstrument().GetSymbol(), Side: viewsv1.TradeSide_TRADE_SIDE_SELL, Instrument: h.GetInstrument(), Quantity: h.GetQuantity(),
			FilledQuantity: "0", LimitPrice: limit, Status: viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_WORKING, Owners: true,
		})
	}
	h.OnSaleQuantity, h.Quantity, h.LatestPrice, h.LowestPrice, h.PriceAgeTradingDays = h.GetQuantity(), "0", nil, nil, 0
}

func (*fakeSales) admit(authorization, token string) error {
	if authorization != "Bearer "+pluginToken {
		return codeErr(connect.CodePermissionDenied, nil)
	}
	if _, err := scopeOf(token); err != nil {
		return err
	}
	return owner(token)
}

func (f *fakeSales) refusal() error {
	if f.refuses == viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_UNSPECIFIED {
		return nil
	}
	err := connect.NewError(connect.CodeFailedPrecondition, errNothingDone)
	detail, detailErr := connect.NewErrorDetail(&viewsv1.SaleRefused{Reason: f.refuses})
	if detailErr != nil {
		return detailErr //nolint:wrapcheck // a test's
	}
	err.AddDetail(detail)
	return err //nolint:wrapcheck // the fake is the core here
}

// onSale has the page of the fief list the sale as one of the owner's that is open.
func (f *fakeFiefs) onSale(fief string, sale *viewsv1.FiefOrder) {
	f.mu.Lock()
	defer f.mu.Unlock()
	next := proto.CloneOf(f.waits[fief])
	next.OwnSales = append(next.OwnSales, sale)
	f.waits[fief] = next
}

// browserSetUpSale sets what the browser is offered for sale, and returns the page that sells it: "lost" on
// an account that lost its connection, "many" more holdings than one sale takes, and "open" with a priced
// holding whose market's close nobody can tell. A cancel is of an order that the owner places by hand after "by-hand".
func browserSetUpSale(f *fakeSales, is string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fiefs, f.most, f.refuses = []*viewsv1.SaleFief{saleOfTwo()}, 200, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_UNSPECIFIED
	to := sellFiefHref(suspendedFiefID)
	switch is {
	case "lost":
		f.fiefs[0].Connected = false
	case "open":
		f.fiefs[0].GetHoldings()[0].CloseUnknown = true
	case "by-hand":
		f.refuses = viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_PLACED_BY_HAND
	case "many":
		other := saleOfTwo()
		for len(other.GetHoldings()) < 200 {
			other.Holdings = append(other.Holdings, proto.CloneOf(other.GetHoldings()[0]))
		}
		f.fiefs = append(f.fiefs, other)
		to = sellKilledHref(killOf{Kind: killsAgent, ID: "agent-river"})
	}
	return to
}
