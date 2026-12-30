package connectapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	ingestv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1/ingestv1connect"
)

// NewSyncs returns the SyncService's path and HTTP handler over the owner's
// sync retries (D-196), with callers in front of every call to admit view
// plugins only, logging to log.
func NewSyncs(r *app.Retries, callers connect.Interceptor, log *slog.Logger) (string, http.Handler) {
	return ingestv1connect.NewSyncServiceHandler(&syncs{uc: r, log: log}, connect.WithInterceptors(callers), connect.WithReadMaxBytes(maxMessageBytes))
}

// syncs implements ingestv1connect.SyncServiceHandler.
type syncs struct {
	uc  *app.Retries
	log *slog.Logger
}

// RetrySync starts one sync of the instance at once for the owner.
func (s *syncs) RetrySync(ctx context.Context, req *connect.Request[ingestv1.RetrySyncRequest]) (*connect.Response[ingestv1.RetrySyncResponse], error) {
	if err := s.uc.RetrySync(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken(), req.Msg.GetInstance()); err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&ingestv1.RetrySyncResponse{}), nil
}

// fail answers err: a refusal with its code and the text its error has for the
// owner, never the error's own text, and anything else as internal. The log
// gets what LogSafe says of it.
func (s *syncs) fail(ctx context.Context, err error) *connect.Error {
	if code, refused := retryCode(err); refused {
		s.log.LogAttrs(ctx, slog.LevelInfo, "sync retry refused", slog.String("code", code.String()), slog.String("error", app.LogSafe(err)))
		return connect.NewError(code, kernel.PublicTextOf(err))
	}
	s.log.LogAttrs(ctx, slog.LevelError, "sync retry failed", slog.String("error", app.LogSafe(err)))
	return connect.NewError(connect.CodeInternal, kernel.TextFailed)
}

// retryCode returns the Connect code of a refusal, or false for a failure
// nobody expected.
func retryCode(err error) (connect.Code, bool) {
	switch {
	case errors.Is(err, app.ErrNoSession):
		return connect.CodeUnauthenticated, true
	case errors.Is(err, kernel.ErrAuthzUnavailable):
		return connect.CodeUnavailable, true
	case errors.Is(err, kernel.ErrAuditUnavailable):
		return connect.CodeUnavailable, true
	case errors.Is(err, app.ErrNotOwner):
		return connect.CodePermissionDenied, true
	case errors.Is(err, app.ErrNoInstance):
		return connect.CodeNotFound, true
	case errors.Is(err, app.ErrSyncRunning):
		return connect.CodeFailedPrecondition, true
	case errors.Is(err, app.ErrRetryTooSoon):
		return connect.CodeResourceExhausted, true
	case errors.Is(err, app.ErrSyncsNotRunning):
		return connect.CodeUnavailable, true
	}
	return 0, false
}
