package connectapi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	ingestv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1/ingestv1connect"
)

const (
	// maxMessageBytes caps one request message of every ingest service,
	// before the caller is checked (D-184), and so one message of an upload
	// stream: a header or one chunk. The built-in UI sends 64 KiB chunks;
	// the whole file is capped by the use case as it is read.
	maxMessageBytes = 1 << 20
	// maxProblems is how many ingest problems an answer lists; the rest are
	// only counted.
	maxProblems = 100
)

// Errors of a malformed upload stream.
var (
	// errNoHeader reports a stream whose first message is not a header.
	errNoHeader error = &kernel.RefusalError{
		Text:   "the upload must start with its header",
		Public: "The upload arrived without its details, so nothing was imported. Choose the file and upload it again.",
	}
	// errSecondHeader reports a header after the first message.
	errSecondHeader error = &kernel.RefusalError{
		Text:   "the upload has a second header",
		Public: "The upload arrived garbled, so nothing was imported. Choose the file and upload it again.",
	}
	// errReceive reports a stream that broke off.
	errReceive error = &kernel.RefusalError{
		Text:   "the upload broke off",
		Public: "The upload broke off before the whole file arrived, so nothing was imported. Upload it again.",
	}
	// errOpeningCash reports an opening cash balance that isn't an exact
	// amount with its currency.
	errOpeningCash error = &kernel.RefusalError{
		Text:   "the opening cash must be an exact amount with its currency",
		Public: "The opening cash isn't an amount with its currency, so nothing was imported. Enter it such as 1234.56 and PLN, or leave it empty.",
	}
)

// NewStatements returns the StatementService's path and HTTP handler over
// uploads, with callers in front of every call to admit view plugins only,
// logging to log. One message may carry at most 1 MiB.
func NewStatements(uploads *app.Uploads, callers connect.Interceptor, log *slog.Logger) (string, http.Handler) {
	return ingestv1connect.NewStatementServiceHandler(&statements{uploads: uploads, log: log},
		connect.WithInterceptors(callers), connect.WithReadMaxBytes(maxMessageBytes))
}

// statements implements ingestv1connect.StatementServiceHandler.
type statements struct {
	uploads *app.Uploads
	log     *slog.Logger
}

// UploadStatement reads the header, then hands the rest of the stream to
// the use case as the file, which reads it only once the owner and the
// account's connector are checked.
func (s *statements) UploadStatement(ctx context.Context, stream *connect.ClientStream[ingestv1.UploadStatementRequest]) (*connect.Response[ingestv1.UploadStatementResponse], error) {
	if !stream.Receive() {
		if err := stream.Err(); err != nil {
			return nil, s.fail(ctx, fmt.Errorf("%w: %w", errReceive, err))
		}
		return nil, s.fail(ctx, errNoHeader)
	}
	h := stream.Msg().GetHeader()
	if h == nil {
		return nil, s.fail(ctx, errNoHeader)
	}
	file := app.NamedFile{Name: h.GetFileName(), Contents: &chunkReader{stream: stream}}
	if h.GetOpeningCash() != "" || h.GetOpeningCashCurrency() != "" {
		cash, err := openingCashFrom(h)
		if err != nil {
			return nil, s.fail(ctx, err)
		}
		file.OpeningCash = &cash
	}
	b, err := s.uploads.Upload(ctx, h.GetOrigin(), h.GetSessionToken(), ledger.AccountID(h.GetAccountId()), modeFrom(h.GetMode()), file)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(uploadResponse(&b)), nil
}

// ListStatementAccounts returns the accounts the owner can upload
// statements for, with the mode of each one's next upload (D-109).
func (s *statements) ListStatementAccounts(ctx context.Context, req *connect.Request[ingestv1.ListStatementAccountsRequest]) (*connect.Response[ingestv1.ListStatementAccountsResponse], error) {
	accounts, err := s.uploads.FileAccounts(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &ingestv1.ListStatementAccountsResponse{Accounts: make([]*ingestv1.StatementAccount, 0, len(accounts))}
	for _, a := range accounts {
		out.Accounts = append(out.Accounts, &ingestv1.StatementAccount{AccountId: string(a.Account), Instance: a.Instance, Mode: modeTo(a.Mode)})
	}
	return connect.NewResponse(out), nil
}

// fail answers err: a refusal with its code and the text its error has for the
// owner, never the error's own text, and anything else as internal. The log
// gets what LogSafe says of it.
func (s *statements) fail(ctx context.Context, err error) *connect.Error {
	if code, refused := uploadCode(err); refused {
		s.log.LogAttrs(ctx, slog.LevelInfo, "statement upload refused", slog.String("code", code.String()), slog.String("error", app.LogSafe(err)))
		return connect.NewError(code, kernel.PublicTextOf(err))
	}
	s.log.LogAttrs(ctx, slog.LevelError, "statement upload failed", slog.String("error", app.LogSafe(err)))
	return connect.NewError(connect.CodeInternal, kernel.TextFailed)
}

// uploadCode returns the Connect code of a refusal, or false for a failure
// nobody expected.
func uploadCode(err error) (connect.Code, bool) {
	if kernel.Unavailable(err) != nil {
		return connect.CodeUnavailable, true
	}
	switch {
	case errors.Is(err, app.ErrNoSession):
		return connect.CodeUnauthenticated, true
	case errors.Is(err, app.ErrNotOwner):
		return connect.CodePermissionDenied, true
	case errors.Is(err, ledgerapp.ErrUnknownAccount):
		return connect.CodeNotFound, true
	case errors.Is(err, errReceive):
		return receiveCode(err), true
	case errors.Is(err, app.ErrFileTooLarge):
		return connect.CodeResourceExhausted, true
	case errors.Is(err, errNoHeader), errors.Is(err, app.ErrInvalidUpload), errors.Is(err, errSecondHeader), errors.Is(err, app.ErrEntryRefused),
		errors.Is(err, app.ErrSeedingOutsideOpening), errors.Is(err, errOpeningCash), errors.Is(err, ingest.ErrOpeningCashOutsideOpening),
		errors.Is(err, app.ErrInvalidDelivery), errors.Is(err, ledger.ErrInvalidTransaction):
		return connect.CodeInvalidArgument, true
	case errors.Is(err, app.ErrNoConnector), errors.Is(err, app.ErrNoEntries), errors.Is(err, ingest.ErrAccountNotBound),
		errors.Is(err, ledger.ErrAlreadySeeded), errors.Is(err, ingest.ErrStartedFromHistory), errors.Is(err, ingest.ErrOpeningCashEntered),
		errors.Is(err, ingest.ErrUndeclaredInstitution):
		return connect.CodeFailedPrecondition, true
	case errors.Is(err, app.ErrConnectorUnavailable):
		return connect.CodeUnavailable, true
	}
	return 0, false
}

// receiveCode is the code of a stream that broke off: the stream's own,
// such as resource_exhausted for a message over the limit or canceled for a
// caller that went away, else unknown.
func receiveCode(err error) connect.Code {
	if ce, ok := errors.AsType[*connect.Error](err); ok {
		return ce.Code()
	}
	return connect.CodeUnknown
}

// chunkReader reads the file's bytes from the chunks after the header. A
// second header, or a stream that broke off, fails the read.
type chunkReader struct {
	stream *connect.ClientStream[ingestv1.UploadStatementRequest]
	buf    []byte
}

// Read returns the next bytes of the current chunk, receiving the next one
// when it is used up, and io.EOF after the last.
func (c *chunkReader) Read(p []byte) (int, error) {
	for len(c.buf) == 0 {
		if !c.stream.Receive() {
			if err := c.stream.Err(); err != nil {
				return 0, fmt.Errorf("%w: %w", errReceive, err)
			}
			return 0, io.EOF
		}
		if c.stream.Msg().GetHeader() != nil {
			return 0, errSecondHeader
		}
		c.buf = c.stream.Msg().GetChunk()
	}
	n := copy(p, c.buf)
	c.buf = c.buf[n:]
	return n, nil
}

// openingCashFrom reads the opening cash a header carries (D-136), which
// must be an exact amount and its currency.
func openingCashFrom(h *ingestv1.StatementHeader) (kernel.Money, error) {
	c, err := kernel.ParseCurrency(h.GetOpeningCashCurrency())
	if err != nil {
		return kernel.Money{}, errOpeningCash
	}
	cash, err := kernel.ParseMoney(h.GetOpeningCash(), c)
	if err != nil {
		return kernel.Money{}, errOpeningCash
	}
	return cash, nil
}

// modeFrom reads a request's mode; an unspecified or unknown one is the
// zero ingest.Mode, which lets the core choose (D-109).
func modeFrom(m ingestv1.Mode) ingest.Mode {
	switch m {
	case ingestv1.Mode_MODE_OPENING:
		return ingest.ModeOpening
	case ingestv1.Mode_MODE_TRANSACTIONS:
		return ingest.ModeTransactions
	case ingestv1.Mode_MODE_UNSPECIFIED:
	}
	return 0
}

// modeTo is a mode's message enum; the zero mode is unspecified.
func modeTo(m ingest.Mode) ingestv1.Mode {
	switch m {
	case ingest.ModeOpening:
		return ingestv1.Mode_MODE_OPENING
	case ingest.ModeTransactions:
		return ingestv1.Mode_MODE_TRANSACTIONS
	}
	return ingestv1.Mode_MODE_UNSPECIFIED
}

// uploadResponse is the answer for batch b: its mode, counts, accounts,
// unmapped broker accounts and first maxProblems ingest problems.
func uploadResponse(b *ingest.Batch) *ingestv1.UploadStatementResponse {
	shown := b.Problems[:min(len(b.Problems), maxProblems)]
	problems := make([]*ingestv1.Problem, len(shown))
	for i, p := range shown {
		problems[i] = &ingestv1.Problem{Kind: problemKindTo(p.Kind), Ref: p.Ref, Reason: p.Reason}
	}
	out := &ingestv1.UploadStatementResponse{
		BatchId: string(b.ID), Institution: string(b.Institution),
		Transactions: count(b.Transactions), Assertions: count(b.Assertions),
		New: count(b.Imported.New), NewVersions: count(b.Imported.NewVersions), Unchanged: count(b.Imported.Unchanged),
		FailedAssertions: count(b.Imported.FailedAssertions),
		Problems:         problems, ProblemsTotal: count(len(b.Problems)),
		Mode: modeTo(b.Mode), AccountIds: make([]string, 0, len(b.Accounts)),
		UnmappedBrokerAccounts: make([]string, 0, len(b.Unmapped)),
	}
	for _, a := range b.Accounts {
		out.AccountIds = append(out.AccountIds, string(a))
	}
	for _, u := range b.Unmapped {
		out.UnmappedBrokerAccounts = append(out.UnmappedBrokerAccounts, string(u))
	}
	return out
}

// problemKindTo is a problem kind's message enum; an invalid kind is
// unspecified.
func problemKindTo(k ingest.ProblemKind) ingestv1.ProblemKind {
	switch k {
	case ingest.ProblemUnsupported:
		return ingestv1.ProblemKind_PROBLEM_KIND_UNSUPPORTED
	case ingest.ProblemSkipped:
		return ingestv1.ProblemKind_PROBLEM_KIND_SKIPPED
	}
	return ingestv1.ProblemKind_PROBLEM_KIND_UNSPECIFIED
}
