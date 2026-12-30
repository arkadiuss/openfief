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

// NewInstruments returns the InstrumentService's path and HTTP handler over
// names (D-197, D-79), with callers in front of every call to admit view
// plugins only, logging to log.
func NewInstruments(names *app.Names, callers connect.Interceptor, log *slog.Logger) (string, http.Handler) {
	return ledgerv1connect.NewInstrumentServiceHandler(&instrumentService{names: names, log: log},
		connect.WithInterceptors(callers), connect.WithReadMaxBytes(maxRequestBytes))
}

// instrumentService implements ledgerv1connect.InstrumentServiceHandler.
type instrumentService struct {
	names *app.Names
	log   *slog.Logger
}

// RenameInstrument records the owner's display name of an instrument.
func (s *instrumentService) RenameInstrument(ctx context.Context, req *connect.Request[ledgerv1.RenameInstrumentRequest]) (*connect.Response[ledgerv1.RenameInstrumentResponse], error) {
	m := req.Msg
	isin, err := ledger.ParseISIN(m.GetIsin())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	name, err := s.names.Rename(ctx, m.GetOrigin(), m.GetSessionToken(), isin, m.GetName())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&ledgerv1.RenameInstrumentResponse{Name: name}), nil
}

// fail answers err: a refusal with its code and the text its error has for the
// owner, never the error's own text, and anything else as internal. The log
// gets what LogSafe says of it.
func (s *instrumentService) fail(ctx context.Context, err error) *connect.Error {
	if code, refused := instrumentCode(err); refused {
		s.log.LogAttrs(ctx, slog.LevelInfo, "instrument call refused", slog.String("code", code.String()), slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
		return connect.NewError(code, kernel.PublicTextOf(err))
	}
	s.log.LogAttrs(ctx, slog.LevelError, "instrument call failed", slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
	return connect.NewError(connect.CodeInternal, kernel.TextFailed)
}

// instrumentCode returns the Connect code of a refusal, or false for a failure
// nobody expected.
func instrumentCode(err error) (connect.Code, bool) {
	switch {
	case errors.Is(err, app.ErrNoSession):
		return connect.CodeUnauthenticated, true
	case errors.Is(err, kernel.ErrAuthzUnavailable):
		return connect.CodeUnavailable, true
	case errors.Is(err, kernel.ErrAuditUnavailable):
		return connect.CodeUnavailable, true
	case errors.Is(err, app.ErrNotOwner):
		return connect.CodePermissionDenied, true
	case errors.Is(err, ledger.ErrInvalidISIN):
		return connect.CodeInvalidArgument, true
	case errors.Is(err, ledger.ErrInvalidInstrumentName):
		return connect.CodeInvalidArgument, true
	}
	return 0, false
}
