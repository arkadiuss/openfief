package connectapi

import (
	"context"
	"errors"
	"log/slog"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app"
)

// errBadParameter reports a request field the API does not accept, such as
// a malformed date or an unspecified enum.
var errBadParameter = errors.New("invalid parameter")

// What clients see of an error: fixed texts, because an error's own text can
// quote account IDs, amounts or what was asked for.
var (
	errNoSuchAccount  = kernel.PublicText("no such account")
	errNoInstrument   = kernel.PublicText("no such instrument")
	errNoInstance     = kernel.PublicText("no such connector instance")
	errModelOff       = kernel.PublicText("no model portfolio")
	errNoPlugins      = kernel.PublicText("the installed plugins can't be read now")
	errBadRange       = kernel.PublicText("the date range ends before it starts or is too long")
	errBadPageToken   = kernel.PublicText("the page token is not one this API returned")
	errBadPageSize    = kernel.PublicText("the page size is out of range")
	errBadDimension   = kernel.PublicText("the allocation dimension is not known")
	errBadField       = kernel.PublicText("a request field is missing or malformed")
	errFailed         = kernel.PublicText("the request failed; its request ID names it in the server log")
	errTokenRequired  = kernel.PublicText("a bearer token is required")
	errTokenNotValid  = kernel.PublicText("the bearer token is not valid")
	errAuthzDown      = kernel.PublicText("authorization is unavailable")
	errNoTaxRate      = kernel.PublicText("an FX rate the yearly tax needs is not stored yet")
	errPeriodUnvalued = kernel.PublicText("the portfolio is not valued for the whole period")
)

// invalidMessage returns what a client sees of an error that means the
// request asked for something invalid, or "" for any other error.
func invalidMessage(err error) kernel.PublicText {
	switch {
	case errors.Is(err, views.ErrInvalidRange):
		return errBadRange
	case errors.Is(err, views.ErrInvalidCursor):
		return errBadPageToken
	case errors.Is(err, views.ErrInvalidPageSize):
		return errBadPageSize
	case errors.Is(err, views.ErrUnknownDimension):
		return errBadDimension
	case errors.Is(err, errBadParameter):
		return errBadField
	}
	return ""
}

// toConnectError returns the Connect error err stands for: not found for an
// unknown account, instrument or connector instance, invalid argument for
// an invalid request, unavailable while the installed plugins can't be
// read or the authorization model can't answer (fail closed, D-164),
// failed precondition while a yearly tax lacks an FX rate (D-127) or the
// portfolio is not valued for a whole period (GetPeriodChange), and
// internal, logged under the request ID only, for anything else. Vanguard
// maps these codes to HTTP statuses for REST (404, 400, 503, 500).
func toConnectError(ctx context.Context, log *slog.Logger, err error) *connect.Error {
	if qe := quoteError(err); qe != nil {
		return qe
	}
	if nf := notFoundError(err); nf != nil {
		return nf
	}
	if errors.Is(err, kernel.ErrAuthzUnavailable) {
		return connect.NewError(connect.CodeUnavailable, errAuthzDown)
	}
	if errors.Is(err, app.ErrPluginsUnknown) {
		return connect.NewError(connect.CodeUnavailable, errNoPlugins)
	}
	if errors.Is(err, views.ErrTaxConversion) {
		return connect.NewError(connect.CodeFailedPrecondition, errNoTaxRate)
	}
	if errors.Is(err, views.ErrPeriodUnvalued) {
		return connect.NewError(connect.CodeFailedPrecondition, errPeriodUnvalued)
	}
	if msg := invalidMessage(err); msg != "" {
		return connect.NewError(connect.CodeInvalidArgument, msg)
	}
	logFailure(ctx, log, "answering")
	return internalError(ctx)
}

// notFoundError returns the not found error err stands for: an unknown
// account, instrument or connector instance, or a model portfolio that is off;
// nil for any other.
func notFoundError(err error) *connect.Error {
	switch {
	case errors.Is(err, app.ErrUnknownAccount):
		return connect.NewError(connect.CodeNotFound, errNoSuchAccount)
	case errors.Is(err, app.ErrUnknownInstrument):
		return connect.NewError(connect.CodeNotFound, errNoInstrument)
	case errors.Is(err, app.ErrUnknownInstance):
		return connect.NewError(connect.CodeNotFound, errNoInstance)
	case errors.Is(err, app.ErrModelOff):
		return connect.NewError(connect.CodeNotFound, errModelOff)
	}
	return nil
}

// internalError is what a client sees of an internal failure: the request ID
// to find it in the log, and nothing of the error itself.
func internalError(ctx context.Context) *connect.Error {
	e := connect.NewError(connect.CodeInternal, errFailed.With(requestID(ctx)))
	e.Meta().Set("X-Request-ID", requestID(ctx))
	return e
}
