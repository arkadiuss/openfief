package connectapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/selling"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// NewSales returns the SaleService's path and HTTP handler over sales, with callers
// in front of every call as in NewKills. No line it logs has any part of a signature.
func NewSales(sales *selling.Sales, callers connect.Interceptor, log *slog.Logger) (string, http.Handler) {
	return viewsv1connect.NewSaleServiceHandler(&saleService{sales: sales, log: log},
		connect.WithInterceptors(callers), connect.WithReadMaxBytes(MaxRequestBytes))
}

// saleService implements viewsv1connect.SaleServiceHandler.
type saleService struct {
	sales *selling.Sales
	log   *slog.Logger
}

func sellerOf(m ownersRequest) selling.Caller {
	return selling.Caller{Origin: m.GetOrigin(), SessionToken: m.GetSessionToken()}
}

// PreviewSale says what a sale would sell now.
func (s *saleService) PreviewSale(ctx context.Context, req *connect.Request[viewsv1.PreviewSaleRequest]) (*connect.Response[viewsv1.PreviewSaleResponse], error) {
	of := views.SaleOf{Fiefs: req.Msg.GetFiefIds(), Order: req.Msg.GetOrderId()}
	if req.Msg.GetScope() != nil {
		scope := killScope(req.Msg.GetScope())
		of.Scope = &scope
	}
	var below *kernel.Decimal
	if text := req.Msg.GetBelowPercent(); text != "" {
		d, err := kernel.ParseDecimal(text)
		if err != nil {
			return nil, s.fail(ctx, selling.ErrInvalidPercent)
		}
		below = &d
	}
	got, err := s.sales.Preview(ctx, sellerOf(req.Msg), &of, below)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &viewsv1.PreviewSaleResponse{BelowPercent: got.BelowPercent.String(), Trading: got.Trading, MaxHoldings: pbCount(views.MaxSaleHoldings)}
	for i := range got.Fiefs {
		out.Fiefs = append(out.Fiefs, pbSaleFief(&got.Fiefs[i]))
	}
	return connect.NewResponse(out), nil
}

func pbSaleFief(f *views.SaleFief) *viewsv1.SaleFief {
	out := &viewsv1.SaleFief{
		FiefId: f.ID, AgentId: f.Agent, SleeveName: f.SleeveName, AccountName: f.AccountName, State: pbState(f.State),
		Currency: f.Currency.String(), Connected: f.Connected, ByHand: f.ByHand, Sellable: f.Sellable,
	}
	for i := range f.Holdings {
		h := &f.Holdings[i]
		out.Holdings = append(out.Holdings, &viewsv1.SaleHolding{
			Instrument: pbTraded(h.Instrument), Quantity: h.Units.String(), LatestPrice: pbOptional(h.Latest), LowestPrice: pbOptional(h.Lowest),
			PriceAgeTradingDays: pbCount(h.AgeTradingDays), OnSaleQuantity: h.OnSale.String(),
			CloseUnknown: h.CloseUnknown,
		})
	}
	return out
}

// BeginSale asks for the owner's signature.
func (s *saleService) BeginSale(ctx context.Context, req *connect.Request[viewsv1.BeginSaleRequest]) (*connect.Response[viewsv1.BeginSaleResponse], error) {
	order, err := saleOrder(req.Msg)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	got, err := s.sales.Begin(ctx, sellerOf(req.Msg), order)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.BeginSaleResponse{CeremonyId: got.ID, OptionsJson: string(got.Options), ExpiresAt: pbStamp(got.ExpiresAt)}), nil
}

// saleOrder returns the sale m names, or an error wrapping views.ErrInvalidSale or
// selling.ErrInvalidPercent.
func saleOrder(m *viewsv1.BeginSaleRequest) (*views.SaleOrder, error) {
	below, err := kernel.ParseDecimal(m.GetBelowPercent())
	if err != nil {
		return nil, selling.ErrInvalidPercent
	}
	out := &views.SaleOrder{BelowPercent: below}
	for _, h := range m.GetHoldings() {
		isin, badISIN := ledger.ParseISIN(h.GetInstrument().GetIsin())
		units, badUnits := kernel.ParseDecimal(h.GetQuantity())
		if badISIN != nil || badUnits != nil {
			return nil, views.ErrInvalidSale
		}
		row := views.SaleOrderHolding{
			Fief: h.GetFiefId(), Instrument: ledger.Instrument{ISIN: isin, Symbol: h.GetInstrument().GetSymbol()},
			Units: kernel.NewQuantity(units), Pricing: salePricing(h.GetPricing()),
		}
		if h.GetPrice() != nil {
			currency, badCurrency := kernel.ParseCurrency(h.GetPrice().GetCurrency())
			if badCurrency != nil {
				return nil, views.ErrInvalidSale
			}
			price, badPrice := kernel.ParseMoney(h.GetPrice().GetAmount(), currency)
			if badPrice != nil {
				return nil, views.ErrInvalidSale
			}
			row.Price = &price
		}
		out.Holdings = append(out.Holdings, row)
	}
	return out, nil
}

// salePricing returns the way p names. One this core doesn't know is none, which no sale takes.
func salePricing(p viewsv1.SalePricing) views.SalePricing {
	switch p {
	case viewsv1.SalePricing_SALE_PRICING_PERCENT:
		return views.SaleAtPercent
	case viewsv1.SalePricing_SALE_PRICING_PRICE:
		return views.SaleAtPrice
	case viewsv1.SalePricing_SALE_PRICING_LEFT:
		return views.SaleLeft
	case viewsv1.SalePricing_SALE_PRICING_UNSPECIFIED:
	}
	return ""
}

// Sell sells what the signature is of.
func (s *saleService) Sell(ctx context.Context, req *connect.Request[viewsv1.SellRequest]) (*connect.Response[viewsv1.SellResponse], error) {
	got, err := s.sales.Sell(ctx, sellerOf(req.Msg), req.Msg.GetCeremonyId(), []byte(req.Msg.GetCredentialJson()))
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &viewsv1.SellResponse{BelowPercent: got.BelowPercent.String()}
	for _, f := range got.Fiefs {
		out.Fiefs = append(out.Fiefs, &viewsv1.SoldFief{
			FiefId: f.ID, Outcome: fiefWord[viewsv1.SaleOutcome](viewsv1.SaleOutcome_value, "SALE_OUTCOME_", string(f.Outcome)),
			Orders: pbCount(f.Orders), Unpriced: pbCount(f.Unpriced), OpenEnded: pbCount(f.OpenEnded),
		})
	}
	return connect.NewResponse(out), nil
}

// CancelSale cancels an order of the owner's own sale.
func (s *saleService) CancelSale(ctx context.Context, req *connect.Request[viewsv1.CancelSaleRequest]) (*connect.Response[viewsv1.CancelSaleResponse], error) {
	if err := s.sales.Cancel(ctx, sellerOf(req.Msg), req.Msg.GetOrderId()); err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.CancelSaleResponse{}), nil
}

// fail maps err to its Connect error. What a caller sees quotes nothing of err.
func (s *saleService) fail(ctx context.Context, err error) *connect.Error {
	for _, c := range []struct {
		class error
		code  connect.Code
	}{
		{selling.ErrNoSession, connect.CodeUnauthenticated},
		{selling.ErrNotOwner, connect.CodePermissionDenied},
		{selling.ErrUnknown, connect.CodeNotFound},
		{selling.ErrInvalidPercent, connect.CodeInvalidArgument},
		{views.ErrInvalidSale, connect.CodeInvalidArgument},
		{views.ErrInvalidKillScope, connect.CodeInvalidArgument},
	} {
		if errors.Is(err, c.class) {
			return connect.NewError(c.code, kernel.PublicTextOf(err))
		}
	}
	for _, r := range saleRefusals() {
		if errors.Is(err, r.class) {
			return s.refused(ctx, r)
		}
	}
	s.log.LogAttrs(ctx, slog.LevelError, "sale call failed", slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
	return connect.NewError(connect.CodeInternal, kernel.TextFailed)
}

// saleRefusal is an error of the use cases and the reason a caller is given for it.
type saleRefusal struct {
	class  error
	reason viewsv1.SaleRefusalReason
}

func saleRefusals() []saleRefusal {
	return []saleRefusal{
		{selling.ErrNoPasskey, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_NO_PASSKEY},
		{selling.ErrNotSigned, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_NOT_SIGNED},
		{selling.ErrCeremonyOver, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_CEREMONY_OVER},
		{selling.ErrTradingOff, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_TRADING_OFF},
		{selling.ErrNotASale, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_NOT_A_SALE},
		{selling.ErrCancelUnconfirmed, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_CANCEL_UNCONFIRMED},
		{views.ErrSaleTooLarge, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_TOO_MANY_HOLDINGS},
		{selling.ErrPlacedByHand, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_PLACED_BY_HAND},
		{selling.ErrTransactionHeld, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_TRANSACTION_HELD},
		{selling.ErrSaleMovedOn, viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_SALE_MOVED_ON},
	}
}

// refused returns the error of r with its reason as a detail.
func (s *saleService) refused(ctx context.Context, r saleRefusal) *connect.Error {
	s.log.LogAttrs(ctx, slog.LevelInfo, "sale call refused", slog.String("reason", r.reason.String()))
	out := connect.NewError(connect.CodeFailedPrecondition, kernel.PublicTextOf(r.class))
	detail, err := connect.NewErrorDetail(&viewsv1.SaleRefused{Reason: r.reason})
	if err != nil {
		s.log.LogAttrs(ctx, slog.LevelError, "adding an error detail failed", slog.String("error", kernel.LogSafe(err)))
		return out
	}
	out.AddDetail(detail)
	return out
}
