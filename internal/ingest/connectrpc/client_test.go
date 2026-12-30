package connectrpc_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/ingest/connectrpc"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1/connectorv1connect"
)

var (
	errNoToken   = errors.New("token request failed")
	errNoAddress = errors.New("no such instance")
)

// fakeTokens issues "synthetic-core-<instance>", or fails for "broken".
type fakeTokens struct{}

func (fakeTokens) TokenFor(_ context.Context, instance string) (string, error) {
	if instance == "broken" {
		return "", errNoToken
	}
	return "synthetic-core-" + instance, nil
}

// fakeConnector records what the core sent and delivers one deposit for the
// batch it was asked for; wrongBatch makes it answer for another batch.
type fakeConnector struct {
	connectorv1connect.UnimplementedConnectorServiceHandler

	mu         sync.Mutex
	wrongBatch bool
	auths      []string
	modes      []connectorv1.Mode
	watermark  string
	scope      []string
	header     *connectorv1.FileHeader
	file       []byte
	chunks     int
}

func (f *fakeConnector) Sync(_ context.Context, req *connect.Request[connectorv1.SyncRequest]) (*connect.Response[connectorv1.SyncResponse], error) {
	f.record(req.Header().Get("Authorization"), req.Msg.GetMode())
	f.mu.Lock()
	f.watermark = req.Msg.GetWatermark()
	for _, in := range req.Msg.GetInstruments() {
		f.scope = append(f.scope, in.GetIsin()+"/"+in.GetSymbol())
	}
	f.scope = append(f.scope, req.Msg.GetIndices()...)
	f.mu.Unlock()
	return connect.NewResponse(&connectorv1.SyncResponse{Delivery: f.delivery(req.Msg.GetBatchId()), Watermark: "w-2", More: true}), nil
}

func (f *fakeConnector) ImportFile(_ context.Context, stream *connect.ClientStream[connectorv1.ImportFileRequest]) (*connect.Response[connectorv1.ImportFileResponse], error) {
	var header *connectorv1.FileHeader
	var file []byte
	chunks := 0
	for stream.Receive() {
		if h := stream.Msg().GetHeader(); h != nil {
			header = h
			continue
		}
		chunks++
		file = append(file, stream.Msg().GetChunk()...)
	}
	if err := stream.Err(); err != nil {
		return nil, fmt.Errorf("fake connector: %w", err)
	}
	f.record(stream.RequestHeader().Get("Authorization"), header.GetMode())
	f.mu.Lock()
	f.header, f.file, f.chunks = header, file, chunks
	f.mu.Unlock()
	return connect.NewResponse(&connectorv1.ImportFileResponse{Delivery: f.delivery(header.GetBatchId())}), nil
}

func (f *fakeConnector) record(auth string, mode connectorv1.Mode) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.auths = append(f.auths, auth)
	f.modes = append(f.modes, mode)
}

func (f *fakeConnector) delivery(id string) *connectorv1.Delivery {
	if f.wrongBatch {
		id = "b-other"
	}
	cash := &connectorv1.Book{Kind: connectorv1.BookKind_BOOK_KIND_CASH, Currency: "PLN"}
	equity := &connectorv1.Book{Kind: connectorv1.BookKind_BOOK_KIND_EQUITY, Currency: "PLN"}
	return &connectorv1.Delivery{
		BatchId: id, Institution: "xtb",
		Transactions: []*connectorv1.Transaction{{
			Key:       &connectorv1.TransactionKey{Source: "acc-1", ExternalId: "D1"},
			AccountId: "acc-1", Kind: connectorv1.TransactionKind_TRANSACTION_KIND_DEPOSIT, Date: "2026-03-02",
			Postings: []*connectorv1.Posting{
				{Book: cash, Amount: &connectorv1.Money{Amount: "1000.00", Currency: "PLN"}},
				{Book: equity, Amount: &connectorv1.Money{Amount: "-1000.00", Currency: "PLN"}},
			},
		}},
	}
}

// failingConnector refuses every call.
type failingConnector struct {
	connectorv1connect.UnimplementedConnectorServiceHandler
}

// newClient serves conn over HTTP/2 without TLS and returns a core client
// that reaches every instance but "nowhere" there.
func newClient(t *testing.T, conn connectorv1connect.ConnectorServiceHandler) *connectrpc.Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(connectorv1connect.NewConnectorServiceHandler(conn))
	srv := httptest.NewUnstartedServer(mux)
	var p http.Protocols
	p.SetHTTP1(true)
	p.SetUnencryptedHTTP2(true)
	srv.Config.Protocols = &p
	srv.Start()
	t.Cleanup(srv.Close)
	baseURL := func(instance string) (string, error) {
		if instance == "nowhere" {
			return "", errNoAddress
		}
		return srv.URL, nil
	}
	return connectrpc.NewClient(connectrpc.H2CClient(), baseURL, fakeTokens{})
}

func TestClientSync(t *testing.T) {
	t.Parallel()
	conn := &fakeConnector{}
	c := newClient(t, conn)
	scope := ingest.MarketDataScope{Instruments: []ledger.Instrument{scopedInstrument(t)}, Indices: []string{"FAKE20"}}
	got, err := c.Sync(t.Context(), "xtb-main", &app.SyncCall{ID: "b-1", Mode: ingest.ModeOpening, Watermark: "w-1", Scope: scope})
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if got.Institution != "xtb" || got.Watermark != "w-2" || len(got.Mapping.Transactions) != 1 {
		t.Errorf("Sync = %+v, want one xtb transaction and watermark w-2", got)
	}
	if k := got.Mapping.Transactions[0].Key; k != (ledger.TransactionKey{Source: "acc-1", ExternalID: "D1"}) {
		t.Errorf("key = %v; the client must not scope keys, the use case does", k)
	}
	if conn.auths[0] != "Bearer synthetic-core-xtb-main" || conn.modes[0] != connectorv1.Mode_MODE_OPENING || conn.watermark != "w-1" {
		t.Errorf("connector got auth %q, mode %v, watermark %q", conn.auths[0], conn.modes[0], conn.watermark)
	}
	if want := []string{"PLTEST000010/TST", "FAKE20"}; !slices.Equal(conn.scope, want) {
		t.Errorf("connector was asked to price %q, want %q", conn.scope, want)
	}
}

// TestClientSyncSaysMore checks that a connector's word that it has more to
// deliver reaches the core.
func TestClientSyncSaysMore(t *testing.T) {
	t.Parallel()
	got, err := newClient(t, &fakeConnector{}).Sync(t.Context(), "xtb-main", &app.SyncCall{ID: "b-1", Mode: ingest.ModeOpening})
	if err != nil || !got.More {
		t.Errorf("Sync = %+v, %v; want more to deliver", got, err)
	}
}

func TestClientImportFile(t *testing.T) {
	t.Parallel()
	conn := &fakeConnector{}
	c := newClient(t, conn)
	contents := bytes.Repeat([]byte("synthetic,row\n"), connectrpc.ChunkSize/7)
	file := app.NamedFile{Name: "statement.csv", MediaType: "text/csv", Contents: bytes.NewReader(contents)}
	got, err := c.ImportFile(t.Context(), "xtb-main", "b-2", ingest.ModeTransactions, file)
	if err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	if got.Institution != "xtb" || len(got.Mapping.Transactions) != 1 {
		t.Errorf("ImportFile = %+v, want one xtb transaction", got)
	}
	h := conn.header
	gotHeader := []string{h.GetBatchId(), h.GetFileName(), h.GetMediaType(), h.GetMode().String()}
	if want := []string{"b-2", "statement.csv", "text/csv", "MODE_TRANSACTIONS"}; !slices.Equal(gotHeader, want) {
		t.Errorf("header = %q, want %q", gotHeader, want)
	}
	if !bytes.Equal(conn.file, contents) || conn.chunks < 2 {
		t.Errorf("connector got %d bytes in %d chunks, want %d bytes in several", len(conn.file), conn.chunks, len(contents))
	}
	if conn.auths[0] != "Bearer synthetic-core-xtb-main" {
		t.Errorf("connector got auth %q", conn.auths[0])
	}
}

// TestClientImportFileOpeningCash checks that the cash balance the owner
// entered with an opening upload reaches the connector in the header
// (D-136), and that none entered sends none.
func TestClientImportFileOpeningCash(t *testing.T) {
	t.Parallel()
	pln, err := kernel.ParseCurrency("PLN")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		cash kernel.Money
		want *connectorv1.Money
	}{
		{name: "entered", cash: kernel.NewMoney(kernel.NewDecimal(250050, -2), pln), want: &connectorv1.Money{Amount: "2500.5", Currency: "PLN"}},
		{name: "entered as zero", cash: kernel.NewMoney(kernel.NewDecimal(0, 0), pln), want: &connectorv1.Money{Amount: "0", Currency: "PLN"}},
		{name: "none entered"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			conn := &fakeConnector{}
			c := newClient(t, conn)
			file := app.NamedFile{Name: "PLN_0000000_2025-11-01_2026-06-30.xlsx", Contents: bytes.NewReader([]byte("synthetic"))}
			if tt.want != nil {
				file.OpeningCash = &tt.cash
			}
			if _, err := c.ImportFile(t.Context(), "xtb-main", "b-3", ingest.ModeOpening, file); err != nil {
				t.Fatalf("ImportFile: %v", err)
			}
			if diff := cmp.Diff(tt.want, conn.header.GetOpeningCash(), protocmp.Transform()); diff != "" {
				t.Errorf("opening_cash (-want +got):\n%s", diff)
			}
		})
	}
}

func TestClientFailures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		conn     connectorv1connect.ConnectorServiceHandler
		instance string
		mode     ingest.Mode
		wantErr  error
		wantCode connect.Code
	}{
		{name: "no address", conn: &fakeConnector{}, instance: "nowhere", mode: ingest.ModeOpening, wantErr: errNoAddress},
		{name: "no token", conn: &fakeConnector{}, instance: "broken", mode: ingest.ModeOpening, wantErr: errNoToken},
		{name: "no mode", conn: &fakeConnector{}, instance: "xtb-main", wantErr: ingest.ErrInvalidBatch},
		{name: "another batch delivered", conn: &fakeConnector{wrongBatch: true}, instance: "xtb-main", mode: ingest.ModeOpening, wantErr: connectrpc.ErrInvalidMessage},
		{name: "connector refuses", conn: failingConnector{}, instance: "xtb-main", mode: ingest.ModeOpening, wantCode: connect.CodeUnimplemented},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := newClient(t, tt.conn)
			_, syncErr := c.Sync(t.Context(), tt.instance, &app.SyncCall{ID: "b-1", Mode: tt.mode})
			file := app.NamedFile{Name: "f.csv", Contents: strings.NewReader("synthetic")}
			_, importErr := c.ImportFile(t.Context(), tt.instance, "b-1", tt.mode, file)
			for _, err := range []error{syncErr, importErr} {
				if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
					t.Errorf("error = %v, want %v", err, tt.wantErr)
				}
				if tt.wantCode != 0 && connect.CodeOf(err) != tt.wantCode {
					t.Errorf("code = %v, want %v", connect.CodeOf(err), tt.wantCode)
				}
			}
		})
	}
}

// scopedInstrument is a synthetic instrument a sync asks to price.
func scopedInstrument(t *testing.T) ledger.Instrument {
	t.Helper()
	isin, err := ledger.ParseISIN("PLTEST000010")
	if err != nil {
		t.Fatalf("ParseISIN: %v", err)
	}
	return ledger.Instrument{ISIN: isin, Symbol: "TST"}
}

// zeros reads as an endless run of zero bytes without holding them.
type zeros struct{}

func (zeros) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

// TestClientRefusesOversizedAnswer: a connector whose answer is longer than
// MaxDeliveryBytes fails the call with RESOURCE_EXHAUSTED before the answer
// is decoded (D-184). The answer is streamed, never held by the test.
func TestClientRefusesOversizedAnswer(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/proto")
		w.WriteHeader(http.StatusOK)
		if _, err := io.CopyN(w, zeros{}, connectrpc.MaxDeliveryBytes+1<<20); err != nil {
			return // the client stopped reading
		}
	}))
	t.Cleanup(srv.Close)
	c := connectrpc.NewClient(srv.Client(), func(string) (string, error) { return srv.URL, nil }, fakeTokens{})
	_, err := c.Sync(t.Context(), "xtb-main", &app.SyncCall{ID: "b-1", Mode: ingest.ModeTransactions})
	if got := connect.CodeOf(err); got != connect.CodeResourceExhausted {
		t.Fatalf("Sync of an oversized answer: code %v (%v), want %v", got, err, connect.CodeResourceExhausted)
	}
}
