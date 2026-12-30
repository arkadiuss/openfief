package connectapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/ledger/app"
	ledgerv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ledger/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/ledger/v1/ledgerv1connect"
)

// errMalformed reports a request whose date, currency or amount doesn't
// parse.
var errMalformed error = &kernel.RefusalError{
	Text:   "malformed cash checkpoint",
	Public: "The balance isn't complete, so nothing was saved. Enter a date, an amount and a currency.",
}

// NewCashCheckpoints returns the CashCheckpointService's path and HTTP
// handler over checkpoints (D-158, D-79), with callers in front of every
// call to admit view plugins only, logging to log.
func NewCashCheckpoints(checkpoints *app.CashCheckpoints, callers connect.Interceptor, log *slog.Logger) (string, http.Handler) {
	return ledgerv1connect.NewCashCheckpointServiceHandler(&checkpointService{checkpoints: checkpoints, log: log},
		connect.WithInterceptors(callers))
}

// checkpointService implements ledgerv1connect.CashCheckpointServiceHandler.
type checkpointService struct {
	checkpoints *app.CashCheckpoints
	log         *slog.Logger
}

// RecordCashCheckpoint records the cash an institution showed.
func (s *checkpointService) RecordCashCheckpoint(ctx context.Context, req *connect.Request[ledgerv1.RecordCashCheckpointRequest]) (*connect.Response[ledgerv1.RecordCashCheckpointResponse], error) {
	m := req.Msg
	on, c, err := dateAndCurrency(m.GetDate(), m.GetCurrency())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	cash, err := kernel.ParseMoney(m.GetAmount(), c)
	if err != nil {
		return nil, s.fail(ctx, fmt.Errorf("%w: amount %q: %w", errMalformed, m.GetAmount(), err))
	}
	check, err := s.checkpoints.Record(ctx, m.GetOrigin(), m.GetSessionToken(), ledger.AccountID(m.GetAccountId()), on, cash)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	a := &check.Assertion
	return connect.NewResponse(&ledgerv1.RecordCashCheckpointResponse{Checkpoint: &ledgerv1.CashCheckpoint{
		AccountId: string(a.Account), Date: a.Date.String(), Currency: a.Book.Currency.String(),
		Shown: a.Balance.String(), Derived: check.Derived.String(), Matched: !check.Flagged(),
	}}), nil
}

// BookCashDifference books the difference to a checkpoint.
func (s *checkpointService) BookCashDifference(ctx context.Context, req *connect.Request[ledgerv1.BookCashDifferenceRequest]) (*connect.Response[ledgerv1.BookCashDifferenceResponse], error) {
	m := req.Msg
	on, c, err := dateAndCurrency(m.GetDate(), m.GetCurrency())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	as := ledger.AsDepositOrWithdrawal
	if m.GetCashIncome() {
		as = ledger.AsCashIncome
	}
	t, err := s.checkpoints.BookDifference(ctx, m.GetOrigin(), m.GetSessionToken(), ledger.AccountID(m.GetAccountId()), on, c, as)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	cash := bookedAmount(&t)
	return connect.NewResponse(&ledgerv1.BookCashDifferenceResponse{
		Key:  &ledgerv1.TransactionKey{Source: t.Key.Source, ExternalId: t.Key.ExternalID},
		Kind: t.Kind.String(), Amount: cash.Amount().String(), Currency: cash.Currency().String(),
	}), nil
}

// bookedAmount returns the amount of a booked difference t: deposited or
// withdrawn, positive, or the cash income, negative for a fee, as its cash
// posting moves it.
func bookedAmount(t *ledger.Transaction) kernel.Money {
	var cash kernel.Money
	for _, p := range t.Postings {
		if p.Book.Kind == ledger.BookCash {
			cash = p.Amount
		}
	}
	if t.Kind == ledger.KindWithdrawal {
		return cash.Neg()
	}
	return cash
}

// dateAndCurrency parses a request's date and currency.
func dateAndCurrency(date, currency string) (kernel.Date, kernel.Currency, error) {
	on, err := kernel.ParseDate(date)
	if err != nil {
		return kernel.Date{}, kernel.Currency{}, fmt.Errorf("%w: date %q: %w", errMalformed, date, err)
	}
	c, err := kernel.ParseCurrency(currency)
	if err != nil {
		return kernel.Date{}, kernel.Currency{}, fmt.Errorf("%w: currency %q: %w", errMalformed, currency, err)
	}
	return on, c, nil
}

// fail answers err: a refusal with its code and the text its error has for the
// owner, never the error's own text, and anything else as internal. The log
// gets what LogSafe says of it.
func (s *checkpointService) fail(ctx context.Context, err error) *connect.Error {
	if code, refused := checkpointCode(err); refused {
		s.log.LogAttrs(ctx, slog.LevelInfo, "cash checkpoint call refused", slog.String("code", code.String()), slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
		return connect.NewError(code, kernel.PublicTextOf(err))
	}
	s.log.LogAttrs(ctx, slog.LevelError, "cash checkpoint call failed", slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
	return connect.NewError(connect.CodeInternal, kernel.TextFailed)
}

// checkpointCode returns the Connect code of a refusal, or false for a failure
// nobody expected.
func checkpointCode(err error) (connect.Code, bool) {
	switch {
	case errors.Is(err, app.ErrNoSession):
		return connect.CodeUnauthenticated, true
	case errors.Is(err, kernel.ErrAuthzUnavailable):
		return connect.CodeUnavailable, true
	case errors.Is(err, kernel.ErrAuditUnavailable):
		return connect.CodeUnavailable, true
	case errors.Is(err, app.ErrNotOwner):
		return connect.CodePermissionDenied, true
	case errors.Is(err, errMalformed), errors.Is(err, ledger.ErrInvalidAssertion):
		return connect.CodeInvalidArgument, true
	case errors.Is(err, app.ErrUnknownAccount), errors.Is(err, app.ErrUnknownCheckpoint):
		return connect.CodeNotFound, true
	case errors.Is(err, ledger.ErrNoCashDifference):
		return connect.CodeFailedPrecondition, true
	}
	return 0, false
}
