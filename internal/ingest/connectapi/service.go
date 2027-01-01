// Package connectapi serves the ingest context's BondLotService
// (proto/openfief/ingest/v1/bond_lots.proto) and StatementService
// (statements.proto) to view plugins over Connect: the built-in UI hands
// each treasury bond lot the owner enters, and streams each statement file
// the owner uploads, to the core through them (D-7, D-9, D-49). Callers are
// admitted by the interceptor the caller passes, cmd/core's view-plugin
// check; the owner's session travels in the request and the use case
// checks its scope. Errors map to Connect codes: no valid session is
// unauthenticated, a session that is not the owner's permission_denied, a
// lot that breaks a rule or a file the connector refuses invalid_argument
// with the reason, a file over the limit resource_exhausted, an account
// without its one connector failed_precondition, a connector that can't be
// reached unavailable, anything else internal with nothing of the error.
package connectapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	ingestv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1/ingestv1connect"
)

// percent is the factor that turns a percentage into a fraction: 6.80%
// is 0.068.
func percent() kernel.Decimal { return kernel.NewDecimal(1, -2) }

// New returns the BondLotService's path and HTTP handler over lots, with
// callers in front of every call to admit view plugins only, logging to
// log.
func New(lots *app.BondLots, callers connect.Interceptor, log *slog.Logger) (string, http.Handler) {
	return ingestv1connect.NewBondLotServiceHandler(&service{lots: lots, log: log}, connect.WithInterceptors(callers), connect.WithReadMaxBytes(maxMessageBytes))
}

// service implements ingestv1connect.BondLotServiceHandler.
type service struct {
	lots *app.BondLots
	log  *slog.Logger
}

// AddBondLot hands one lot the owner entered to the account's connector.
func (s *service) AddBondLot(ctx context.Context, req *connect.Request[ingestv1.AddBondLotRequest]) (*connect.Response[ingestv1.AddBondLotResponse], error) {
	lot, err := lotFrom(req.Msg.GetLot())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	b, err := s.lots.Add(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken(), ledger.AccountID(req.Msg.GetAccountId()), &lot, app.Confirmed{
		Everything: !req.Msg.GetKeepEntered(), Replaces: req.Msg.GetReplaces(),
	})
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&ingestv1.AddBondLotResponse{
		BatchId: string(b.ID), New: count(b.Imported.New), NewVersions: count(b.Imported.NewVersions), Unchanged: count(b.Imported.Unchanged),
	}), nil
}

// DeleteBondLot reads the lot's series and purchase date and has app.BondLots
// delete it (D-100).
func (s *service) DeleteBondLot(ctx context.Context, req *connect.Request[ingestv1.DeleteBondLotRequest]) (*connect.Response[ingestv1.DeleteBondLotResponse], error) {
	key, err := keyFrom(req.Msg.GetSeries(), req.Msg.GetPurchaseDate())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	b, err := s.lots.Delete(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken(), ledger.AccountID(req.Msg.GetAccountId()), key)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&ingestv1.DeleteBondLotResponse{
		BatchId: string(b.ID), NewVersions: count(b.Imported.NewVersions), Unchanged: count(b.Imported.Unchanged),
	}), nil
}

// ReadBondLots reads a list of lots and says what each line would book.
func (s *service) ReadBondLots(ctx context.Context, req *connect.Request[ingestv1.ReadBondLotsRequest]) (*connect.Response[ingestv1.ReadBondLotsResponse], error) {
	list, err := s.lots.ReadLines(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken(), ledger.AccountID(req.Msg.GetAccountId()), req.Msg.GetText())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &ingestv1.ReadBondLotsResponse{Lines: lineMessages(list.Lines), Replaces: list.Replaces}
	for _, l := range list.LeftOut {
		out.LeftOut = append(out.LeftOut, &ingestv1.LeftOutLine{Number: count(l.Number), Text: l.Text})
	}
	for i := range list.Terms {
		out.ReplacedTerms = append(out.ReplacedTerms, string(list.Terms[i].Text()))
	}
	return connect.NewResponse(out), nil
}

// AddBondLots books every lot of a list, or none.
func (s *service) AddBondLots(ctx context.Context, req *connect.Request[ingestv1.AddBondLotsRequest]) (*connect.Response[ingestv1.AddBondLotsResponse], error) {
	var confirmed []string
	if req.Msg.GetReplace() {
		confirmed = req.Msg.GetReplaces()
	}
	b, lines, err := s.lots.AddLines(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken(), ledger.AccountID(req.Msg.GetAccountId()), req.Msg.GetText(), confirmed)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&ingestv1.AddBondLotsResponse{
		BatchId: string(b.ID), New: count(b.Imported.New), NewVersions: count(b.Imported.NewVersions), Unchanged: count(b.Imported.Unchanged),
		Lines: lineMessages(lines),
	}), nil
}

// lineMessages turns a list's lines into messages.
func lineMessages(lines []app.ReadLine) []*ingestv1.BondLotLine {
	out := make([]*ingestv1.BondLotLine, len(lines))
	for i := range lines {
		l := &lines[i]
		out[i] = &ingestv1.BondLotLine{Number: count(l.Number), Text: l.Text, Problem: string(l.Problem), Changes: l.Changes, Skipped: string(l.Skipped), Ordered: l.Ordered}
		if l.Read() {
			out[i].Lot = lotMessage(&l.Lot)
		}
		if !l.Matures.IsZero() {
			out[i].MaturityDate = l.Matures.String()
		}
		if l.Books() {
			out[i].CostPln = l.Lot.Cost().Amount().String()
		}
		if l.Entered != nil {
			out[i].EnteredQuantity = l.Entered.Quantity.Decimal().String()
		}
	}
	return out
}

// lotMessage is a list's lot as a message: its series' terms are the
// connector's to fill in.
func lotMessage(l *ingest.BondLot) *ingestv1.BondLot {
	purchase := ingestv1.BondPurchase_BOND_PURCHASE_CASH
	if l.Purchase == ingest.PurchaseExchange {
		purchase = ingestv1.BondPurchase_BOND_PURCHASE_EXCHANGE
	}
	return &ingestv1.BondLot{Series: l.Series().String(), Quantity: l.Quantity.Decimal().String(), PurchaseDate: l.Purchased.String(), Purchase: purchase}
}

// keyFrom reads a deleted lot's series code and purchase date.
func keyFrom(series, purchaseDate string) (ingest.BondLotKey, error) {
	s, err := pl.ParseSeries(series)
	if err != nil {
		return ingest.BondLotKey{}, fmt.Errorf("%w: series: %w", ingest.ErrInvalidBondLot, err)
	}
	d, err := kernel.ParseDate(purchaseDate)
	if err != nil {
		return ingest.BondLotKey{}, fmt.Errorf("reading the lot: %w", ingest.BadLotField("purchase date", "a date such as 2026-01-31", err))
	}
	return ingest.BondLotKey{Series: s, Purchased: d}, nil
}

// count returns a batch's count as the message's int32; a count beyond
// int32 is capped, which one lot's batch never reaches.
func count(n int) int32 {
	if n > math.MaxInt32 {
		return math.MaxInt32
	}
	if n < 0 {
		return 0
	}
	return int32(n)
}

// fail answers err: a refusal with its code and the text its error has for the
// owner, never the error's own text, and anything else as internal. The log
// gets what LogSafe says of it.
func (s *service) fail(ctx context.Context, err error) *connect.Error {
	if code, refused := bondLotCode(err); refused {
		s.log.LogAttrs(ctx, slog.LevelInfo, "bond lot call refused", slog.String("code", code.String()), slog.String("error", app.LogSafe(err)))
		out := connect.NewError(code, kernel.PublicTextOf(err))
		if replaces, ok := errors.AsType[*ingest.ReplacesError](err); ok {
			s.addReplaces(ctx, out, replaces)
		}
		return out
	}
	s.log.LogAttrs(ctx, slog.LevelError, "bond lot call failed", slog.String("error", app.LogSafe(err)))
	return connect.NewError(connect.CodeInternal, kernel.TextFailed)
}

// addReplaces has out name what the refused lots would replace, for the owner to
// confirm.
func (s *service) addReplaces(ctx context.Context, out *connect.Error, e *ingest.ReplacesError) {
	detail, err := connect.NewErrorDetail(&ingestv1.BondLotReplaces{Replaces: e.Replaces})
	if err != nil {
		s.log.LogAttrs(ctx, slog.LevelError, "adding an error detail failed", slog.String("error", kernel.LogSafe(err)))
		return
	}
	out.AddDetail(detail)
}

// bondLotCode returns the Connect code of a refusal, or false for a failure
// nobody expected.
func bondLotCode(err error) (connect.Code, bool) {
	if kernel.Unavailable(err) != nil {
		return connect.CodeUnavailable, true
	}
	switch {
	case errors.Is(err, app.ErrNoSession):
		return connect.CodeUnauthenticated, true
	case errors.Is(err, app.ErrNotOwner):
		return connect.CodePermissionDenied, true
	case errors.Is(err, ingest.ErrInvalidBondLot), errors.Is(err, ingest.ErrBondLotLines), errors.Is(err, app.ErrEntryRefused), errors.Is(err, ledger.ErrNothingToDelete):
		return connect.CodeInvalidArgument, true
	case errors.Is(err, ledger.ErrBookedBeforeGoLive), errors.Is(err, ledger.ErrGoLiveMismatch):
		return connect.CodeFailedPrecondition, true
	case errors.Is(err, app.ErrNoConnector), errors.Is(err, app.ErrNoEntries), errors.Is(err, ingest.ErrAccountNotBound),
		errors.Is(err, ingest.ErrUndeclaredInstitution), errors.Is(err, app.ErrLotSyncing):
		return connect.CodeFailedPrecondition, true
	case errors.Is(err, ingest.ErrBondLotEntered), errors.Is(err, ingest.ErrBondTermsEntered):
		return connect.CodeAlreadyExists, true
	case errors.Is(err, ledgerapp.ErrUnknownAccount):
		return connect.CodeNotFound, true
	case errors.Is(err, app.ErrConnectorUnavailable):
		return connect.CodeUnavailable, true
	}
	return 0, false
}

// lotFrom reads a lot message: rates in percent become fractions, the fee
// is in PLN. Empty rates, both of them, or an empty fee leave them to the
// connector (D-97). A field that doesn't parse, or only one rate, is an
// error wrapping ingest.ErrInvalidBondLot; the rules are checked by the use
// case.
func lotFrom(pb *ingestv1.BondLot) (ingest.BondLot, error) {
	lot, err := ingest.ParseBondLot(pb.GetSeries(), pb.GetQuantity(), pb.GetPurchaseDate())
	if err != nil {
		return ingest.BondLot{}, fmt.Errorf("reading the lot: %w", err)
	}
	if lot.Purchase, err = purchaseFrom(pb.GetPurchase()); err != nil {
		return ingest.BondLot{}, err
	}
	if err := enteredTerms(pb, &lot); err != nil {
		return ingest.BondLot{}, err
	}
	return lot, nil
}

// enteredTerms reads the terms the owner entered with pb into lot, rates in
// percent as fractions; empty ones are left to the connector.
func enteredTerms(pb *ingestv1.BondLot, lot *ingest.BondLot) error {
	switch first, margin := pb.GetFirstPeriodRatePercent(), pb.GetMarginPercent(); {
	case first == "" && margin == "":
		lot.PublishedRates = true
	case first == "" || margin == "":
		return fmt.Errorf("%w: enter both the first-period rate and the margin, or neither", kernel.Refuse(ingest.ErrInvalidBondLot,
			"Only one of the two rates is filled in, so the lot wasn't added. Enter both the first-period rate and the margin, or leave both empty."))
	default:
		f, err := kernel.ParseDecimal(first)
		if err != nil {
			return fmt.Errorf("reading the terms: %w", ingest.BadLotField("first-period rate", "a percentage such as 6.80, without the % sign", err))
		}
		m, err := kernel.ParseDecimal(margin)
		if err != nil {
			return fmt.Errorf("reading the terms: %w", ingest.BadLotField("margin", "a percentage such as 2.00, without the % sign", err))
		}
		lot.Terms.FirstPeriodRate, lot.Terms.Margin = f.Mul(percent()), m.Mul(percent())
	}
	if pb.GetEarlyRedemptionFeePln() == "" {
		lot.ReviewedFee = true
		return nil
	}
	fee, err := kernel.ParseMoney(pb.GetEarlyRedemptionFeePln(), pl.Nominal().Currency())
	if err != nil {
		return fmt.Errorf("reading the terms: %w", ingest.BadLotField("early-redemption fee", "an amount in PLN such as 2.00", err))
	}
	lot.Terms.EarlyRedemptionFee = fee
	return nil
}

// purchaseFrom reads how a lot was bought; unspecified is a cash purchase.
func purchaseFrom(p ingestv1.BondPurchase) (ingest.BondPurchase, error) {
	switch p {
	case ingestv1.BondPurchase_BOND_PURCHASE_UNSPECIFIED, ingestv1.BondPurchase_BOND_PURCHASE_CASH:
		return ingest.PurchaseCash, nil
	case ingestv1.BondPurchase_BOND_PURCHASE_EXCHANGE:
		return ingest.PurchaseExchange, nil
	}
	return 0, fmt.Errorf("%w: purchase %d", ingest.ErrInvalidBondLot, p)
}
