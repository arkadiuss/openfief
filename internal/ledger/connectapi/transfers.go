// Package connectapi serves the ledger context's TransferService
// (proto/openfief/ledger/v1/transfers.proto) and CashCheckpointService
// (cash_checkpoints.proto) to view plugins over Connect: the built-in UI
// hands the owner's decision on a suggested transfer (D-105), and the cash
// an institution showed with the differences the owner books (D-158), to
// the core through them (D-79). Callers are admitted by the interceptor
// the caller passes, cmd/core's view-plugin check; the owner's session
// travels in the request and the use case checks its scope. Errors map to
// Connect codes: no valid session is unauthenticated, a session that is not
// the owner's is permission_denied, a pair that can't be a transfer is
// invalid_argument, an unknown leg not_found, a leg of another confirmed
// transfer failed_precondition, anything else internal with nothing of the
// error.
package connectapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/ledger/app"
	ledgerv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ledger/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/ledger/v1/ledgerv1connect"
)

// maxRequestBytes caps one request message before the caller is checked
// (D-184): the owner services take a few fields, never a file.
const maxRequestBytes = 1 << 20

// NewTransfers returns the TransferService's path and HTTP handler over
// transfers, with callers in front of every call to admit view plugins
// only, logging to log.
func NewTransfers(transfers *app.Transfers, callers connect.Interceptor, log *slog.Logger) (string, http.Handler) {
	return ledgerv1connect.NewTransferServiceHandler(&transferService{transfers: transfers, log: log},
		connect.WithInterceptors(callers), connect.WithReadMaxBytes(maxRequestBytes))
}

// transferService implements ledgerv1connect.TransferServiceHandler.
type transferService struct {
	transfers *app.Transfers
	log       *slog.Logger
}

// ConfirmTransfer records the owner's confirmation of a pair.
func (s *transferService) ConfirmTransfer(ctx context.Context, req *connect.Request[ledgerv1.ConfirmTransferRequest]) (*connect.Response[ledgerv1.ConfirmTransferResponse], error) {
	m := req.Msg
	l, err := s.transfers.Decide(ctx, m.GetOrigin(), m.GetSessionToken(), pairFrom(m.GetWithdrawal(), m.GetDeposit()), ledger.TransferConfirmed)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&ledgerv1.ConfirmTransferResponse{Link: pbLink(&l)}), nil
}

// RejectTransfer records the owner's rejection of a pair.
func (s *transferService) RejectTransfer(ctx context.Context, req *connect.Request[ledgerv1.RejectTransferRequest]) (*connect.Response[ledgerv1.RejectTransferResponse], error) {
	m := req.Msg
	l, err := s.transfers.Decide(ctx, m.GetOrigin(), m.GetSessionToken(), pairFrom(m.GetWithdrawal(), m.GetDeposit()), ledger.TransferRejected)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&ledgerv1.RejectTransferResponse{Link: pbLink(&l)}), nil
}

// fail answers err: a refusal with its code and the text its error has for the
// owner, never the error's own text, and anything else as internal. The log
// gets what LogSafe says of it.
func (s *transferService) fail(ctx context.Context, err error) *connect.Error {
	if code, refused := transferCode(err); refused {
		s.log.LogAttrs(ctx, slog.LevelInfo, "transfer call refused", slog.String("code", code.String()), slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
		return connect.NewError(code, kernel.PublicTextOf(err))
	}
	s.log.LogAttrs(ctx, slog.LevelError, "transfer call failed", slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
	return connect.NewError(connect.CodeInternal, kernel.TextFailed)
}

// transferCode returns the Connect code of a refusal, or false for a failure
// nobody expected.
func transferCode(err error) (connect.Code, bool) {
	switch {
	case errors.Is(err, app.ErrNoSession):
		return connect.CodeUnauthenticated, true
	case errors.Is(err, kernel.ErrAuthzUnavailable):
		return connect.CodeUnavailable, true
	case errors.Is(err, kernel.ErrAuditUnavailable):
		return connect.CodeUnavailable, true
	case errors.Is(err, app.ErrNotOwner):
		return connect.CodePermissionDenied, true
	case errors.Is(err, ledger.ErrInvalidTransfer):
		return connect.CodeInvalidArgument, true
	case errors.Is(err, app.ErrUnknownTransaction):
		return connect.CodeNotFound, true
	case errors.Is(err, ledger.ErrTransferTaken):
		return connect.CodeFailedPrecondition, true
	}
	return 0, false
}

// pairFrom reads a pair from its legs' keys.
func pairFrom(w, d *ledgerv1.TransactionKey) ledger.TransferPair {
	return ledger.TransferPair{
		Withdrawal: ledger.TransactionKey{Source: w.GetSource(), ExternalID: w.GetExternalId()},
		Deposit:    ledger.TransactionKey{Source: d.GetSource(), ExternalID: d.GetExternalId()},
	}
}

// pbLink converts a transfer link.
func pbLink(l *ledger.TransferLink) *ledgerv1.TransferLink {
	decision := ledgerv1.TransferDecision_TRANSFER_DECISION_UNSPECIFIED
	switch l.Decision {
	case ledger.TransferConfirmed:
		decision = ledgerv1.TransferDecision_TRANSFER_DECISION_CONFIRMED
	case ledger.TransferRejected:
		decision = ledgerv1.TransferDecision_TRANSFER_DECISION_REJECTED
	}
	return &ledgerv1.TransferLink{
		Withdrawal: &ledgerv1.TransactionKey{Source: l.Pair.Withdrawal.Source, ExternalId: l.Pair.Withdrawal.ExternalID},
		Deposit:    &ledgerv1.TransactionKey{Source: l.Pair.Deposit.Source, ExternalId: l.Pair.Deposit.ExternalID},
		Decision:   decision,
		Version:    int64(l.Version),
	}
}
