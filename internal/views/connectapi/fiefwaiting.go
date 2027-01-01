package connectapi

import (
	"context"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// GetFiefWaiting returns what of a fief waits for the owner besides its approval and orders.
func (s *fiefService) GetFiefWaiting(ctx context.Context, req *connect.Request[viewsv1.GetFiefWaitingRequest]) (*connect.Response[viewsv1.GetFiefWaitingResponse], error) {
	got, err := s.fiefs.Waiting(ctx, callerOf(req.Msg), req.Msg.GetFiefId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &viewsv1.GetFiefWaitingResponse{More: got.More, TradingConnection: viewsv1.FiefTradingConnection_FIEF_TRADING_CONNECTION_NONE}
	if got.Connected {
		out.TradingConnection = viewsv1.FiefTradingConnection_FIEF_TRADING_CONNECTION_CONNECTED
	}
	for i := range got.KeptFills {
		out.KeptFills = append(out.KeptFills, pbKeptFill(&got.KeptFills[i]))
	}
	for i := range got.Held {
		out.HeldTransactions = append(out.HeldTransactions, pbHeldTransaction(&got.Held[i]))
	}
	for _, m := range got.Missing {
		out.MissingTransactions = append(out.MissingTransactions, &viewsv1.FiefMissingTransaction{OrderId: m.Order, PlacedOn: m.Placed.String(), QuantityLeft: m.Left.String()})
	}
	for i := range got.Changed {
		out.ChangedTransactions = append(out.ChangedTransactions, pbChangedTransaction(&got.Changed[i]))
	}
	out.UnaccountedOrders, out.UnwatchedOrders, out.OwnSales = pbFiefOrders(got.Unaccounted), pbFiefOrders(got.Unwatched), pbFiefOrders(got.OwnSales)
	out.InboxItems = pbInboxItems(got.Inbox)
	return connect.NewResponse(out), nil
}

func pbChangedTransaction(c *views.FiefChangedTransaction) *viewsv1.FiefChangedTransaction {
	out := &viewsv1.FiefChangedTransaction{Id: c.ID, OrderId: c.Order, Booked: pbFiefTrade(&c.Booked)}
	for i := range c.Now {
		out.Imported = append(out.Imported, pbFiefTrade(&c.Now[i]))
	}
	return out
}

func pbKeptFill(k *views.FiefKeptFill) *viewsv1.FiefKeptFill {
	out := &viewsv1.FiefKeptFill{
		Id: k.ID, OrderId: k.Order, AwaitsRepair: k.AwaitsRepair, OtherAccount: k.OtherAccount,
		Reason: fiefWord[viewsv1.FiefKeptFillReason](viewsv1.FiefKeptFillReason_value, "FIEF_KEPT_FILL_REASON_", k.Reason),
	}
	if s := k.Said; s != nil {
		out.Side = fiefWord[viewsv1.TradeSide](viewsv1.TradeSide_value, "TRADE_SIDE_", s.Side)
		out.Instrument = pbNamed(s.Instrument)
		out.Quantity, out.Price, out.Fee, out.FilledAt = s.Quantity.String(), pbMoney(s.Price), pbMoney(s.Fee), pbStamp(s.At)
	}
	return out
}

func pbHeldTransaction(h *views.FiefHeldTransaction) *viewsv1.FiefHeldTransaction {
	out := &viewsv1.FiefHeldTransaction{
		Id: h.ID, OrderId: h.Order, Reason: fiefWord[viewsv1.FiefHeldReason](viewsv1.FiefHeldReason_value, "FIEF_HELD_REASON_", h.Reason),
	}
	if t := h.Trade; t != nil {
		out.Dated, out.Side, out.Instrument = t.Dated.String(), pbSide(t.Sale), pbTraded(t.Instrument)
		out.Quantity, out.Total, out.Fee = t.Quantity.String(), pbMoney(t.Total), pbMoney(t.Fee)
	}
	return out
}

func pbFiefTrade(t *views.FiefTrade) *viewsv1.FiefImportedTrade {
	return &viewsv1.FiefImportedTrade{
		Dated: t.Dated.String(), Side: pbSide(t.Sale), Instrument: pbTraded(t.Instrument), Quantity: t.Quantity.String(), Total: pbMoney(t.Total), Fee: pbMoney(t.Fee),
	}
}

func pbLatestValue(v *views.FiefLatestValue) *viewsv1.FiefLatestValue {
	if v == nil {
		return nil
	}
	out := &viewsv1.FiefLatestValue{Value: pbMoney(v.Value), Peak: pbMoney(v.Peak), FallPercentOfPeak: v.Fall.String()}
	if !v.Oldest.IsZero() {
		out.OldestPriceOn = v.Oldest.String()
	}
	return out
}

func pbValueUnknown(u *views.FiefValueUnknown) *viewsv1.FiefValueUnknown {
	if u == nil {
		return nil
	}
	return &viewsv1.FiefValueUnknown{
		Reason:     fiefWord[viewsv1.FiefValueUnknownReason](viewsv1.FiefValueUnknownReason_value, "FIEF_VALUE_UNKNOWN_REASON_", u.Why),
		Instrument: pbNamed(u.Instrument),
	}
}

func pbInboxItems(items []views.FiefInboxItem) []*viewsv1.FiefInboxItem {
	if len(items) == 0 {
		return nil
	}
	out := make([]*viewsv1.FiefInboxItem, 0, len(items))
	for _, it := range items {
		out = append(out, &viewsv1.FiefInboxItem{Id: it.ID, Kind: it.Kind, OfAccount: it.OfAccount})
	}
	return out
}

func pbDisputed(prices []views.FiefDisputedPrice) []*viewsv1.FiefDisputedPrice {
	if len(prices) == 0 {
		return nil
	}
	out := make([]*viewsv1.FiefDisputedPrice, 0, len(prices))
	for i := range prices {
		out = append(out, &viewsv1.FiefDisputedPrice{Instrument: pbTraded(prices[i].Instrument), Date: prices[i].Day.String()})
	}
	return out
}

// pbNamed converts an instrument that may be none.
func pbNamed(in ledger.Instrument) *viewsv1.Instrument {
	if in == (ledger.Instrument{}) {
		return nil
	}
	return pbTraded(in)
}
