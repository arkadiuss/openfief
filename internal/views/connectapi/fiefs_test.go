package connectapi_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefview"
	"github.com/arkadiuss/openfief/internal/views/connectapi"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// errStoreRow is what a store's error may quote.
var errStoreRow = errors.New("row 12345.67 of the store")

// fiefPorts are the FiefService's ports: a fixed list of fiefs, and the error every
// call returns when it is set.
type fiefPorts struct {
	fiefs   []views.Fief
	waiting views.FiefWaiting
	err     error
}

func (*fiefPorts) CheckOwner(_ context.Context, _, token string) error {
	if token == "" {
		return fiefview.ErrNoSession
	}
	return nil
}

func (p *fiefPorts) Any(context.Context) (bool, error) { return len(p.fiefs) > 0, p.err }

func (p *fiefPorts) List(context.Context, string, int) ([]views.Fief, error) { return p.fiefs, p.err }

func (p *fiefPorts) Fief(context.Context, string) (views.Fief, error) {
	if p.err != nil {
		return views.Fief{}, p.err
	}
	return p.fiefs[0], nil
}

func (p *fiefPorts) History(context.Context, string, *views.FiefHistoryCursor, int) ([]fiefview.Entry, error) {
	return []fiefview.Entry{{FiefHistoryEntry: views.FiefHistoryEntry{Upgrade: &views.FiefAgentUpgrade{From: "agent:1", To: "agent:2"}}}}, p.err
}

func (p *fiefPorts) Orders(context.Context, string, bool, string, int) ([]views.FiefOrder, error) {
	return []views.FiefOrder{{ID: "o", Status: "awaiting_approval", Unreadable: true}}, p.err
}

func (p *fiefPorts) Waiting(context.Context, string) (views.FiefWaiting, error) {
	return p.waiting, p.err
}

func fiefClient(t *testing.T, p *fiefPorts, log *bytes.Buffer) viewsv1connect.FiefServiceClient { //nolint:ireturn // the generated client is an interface
	t.Helper()
	through := connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc { return next })
	mux := http.NewServeMux()
	mux.Handle(connectapi.NewFiefs(fiefview.New(p, p, p), through, slog.New(slog.NewTextHandler(log, nil))))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return viewsv1connect.NewFiefServiceClient(srv.Client(), srv.URL)
}

func TestAFiefThatCantBeShownHidesNoOther(t *testing.T) {
	t.Parallel()
	eur := func(a string) views.FiefUsage {
		m := money(t, a, "EUR")
		return views.FiefUsage{Reserved: m, Cost: m, ExitReserve: m, Shortfall: m, Total: m, Left: m}
	}
	good := views.Fief{ID: "good", State: "active", Mode: "approve_each", Gains: "sweep", Lease: money(t, "100", "EUR"), Usage: eur("10")}
	mixed := views.Fief{ID: "mixed", State: "suspended", Agent: "agent", Lease: money(t, "100", "USD"), Usage: eur("10")}
	lost := views.Fief{ID: "lost", State: "closed", Unreadable: true}
	var log bytes.Buffer
	c := fiefClient(t, &fiefPorts{fiefs: []views.Fief{mixed, lost, good}}, &log)
	got, err := c.ListFiefs(t.Context(), connect.NewRequest(&viewsv1.ListFiefsRequest{SessionToken: "owner"}))
	if err != nil {
		t.Fatal(err)
	}
	fiefs := got.Msg.GetFiefs()
	if len(fiefs) != 3 {
		t.Fatalf("%d fiefs", len(fiefs))
	}
	for _, f := range fiefs[:2] {
		want := &viewsv1.Fief{Id: f.GetId(), State: f.GetState(), Unreadable: true} // and nothing else
		if diff := cmp.Diff(want, f, protocmp.Transform()); diff != "" || f.GetState() == viewsv1.FiefState_FIEF_STATE_UNSPECIFIED {
			t.Errorf("%s (-want +got):\n%s", f.GetId(), diff)
		}
	}
	checkGoodFief(t, fiefs[2])
	if !strings.Contains(log.String(), "a fief's usage can't be shown") {
		t.Errorf("log: %s", log.String())
	}
}

func checkGoodFief(t *testing.T, f *viewsv1.Fief) {
	t.Helper()
	if f.GetUnreadable() || f.GetUsage().GetCostPercentOfLease() != "10" || f.GetMode() != viewsv1.FiefMode_FIEF_MODE_APPROVE_EACH || f.GetValue() != nil {
		t.Errorf("the good one: %v", f)
	}
}

// TestAFiefsAgentAndItsUpgrade checks that the read API gives what the fief's agent runs, since
// when, and from what to what it was upgraded.
func TestAFiefsAgentAndItsUpgrade(t *testing.T) {
	t.Parallel()
	since, m := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC), money(t, "100", "PLN")
	c := fiefClient(t, &fiefPorts{fiefs: []views.Fief{{
		ID: "f", State: "active", Lease: m, Usage: views.FiefUsage{Reserved: m, Cost: m, ExitReserve: m, Shortfall: m, Total: m, Left: m},
		AgentImage: "agent:2", AgentImageSince: since, AgentInstalled: new(bool),
	}}}, &bytes.Buffer{})
	f, err := c.GetFief(t.Context(), connect.NewRequest(&viewsv1.GetFiefRequest{SessionToken: "owner", FiefId: "f"}))
	if err != nil || f.Msg.GetFief().GetAgentImage() != "agent:2" || !f.Msg.GetFief().GetAgentImageSince().AsTime().Equal(since) || f.Msg.GetFief().AgentInstalled == nil || f.Msg.GetFief().GetAgentInstalled() || f.Msg.GetFief().OpenOrders != nil {
		t.Errorf("the fief: %v, %v", f, err)
	}
	h, err := c.ListFiefHistory(t.Context(), connect.NewRequest(&viewsv1.ListFiefHistoryRequest{SessionToken: "owner", FiefId: "f"}))
	if err != nil {
		t.Fatal(err)
	}
	want := []*viewsv1.FiefHistoryEntry{{What: &viewsv1.FiefHistoryEntry_AgentUpgrade{AgentUpgrade: &viewsv1.FiefAgentUpgrade{FromImage: "agent:1", ToImage: "agent:2"}}}}
	if diff := cmp.Diff(want, h.Msg.GetEntries(), protocmp.Transform()); diff != "" {
		t.Errorf("the history (-want +got):\n%s", diff)
	}
}

// TestAReservationSaysWhoseOrderItIs tells the owner's own sale from an order of the fief's agent.
func TestAReservationSaysWhoseOrderItIs(t *testing.T) {
	t.Parallel()
	m := money(t, "100", "PLN")
	c := fiefClient(t, &fiefPorts{fiefs: []views.Fief{{
		ID: "f", State: "suspended", Lease: m, Usage: views.FiefUsage{Reserved: m, Cost: m, ExitReserve: m, Shortfall: m, Total: m, Left: m},
		Reservations: []views.FiefReservation{{ID: "sell-1", Sale: true, Limit: m, Held: m}, {ID: "sale-1", Sale: true, Owners: true, Limit: m, Held: m}},
	}}}, &bytes.Buffer{})
	got, err := c.GetFief(t.Context(), connect.NewRequest(&viewsv1.GetFiefRequest{SessionToken: "owner", FiefId: "f"}))
	if err != nil {
		t.Fatal(err)
	}
	if r := got.Msg.GetFief().GetReservations(); len(r) != 2 || r[0].GetOwners() || !r[1].GetOwners() {
		t.Errorf("the reservations are %v, want just the second to be the owner's", r)
	}
}

func TestWhatAFiefCallThatFailsSays(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		err  error
		code connect.Code
	}{
		{fmt.Errorf("%w: %w", fiefview.ErrUnknownFief, errStoreRow), connect.CodeNotFound},
		{fmt.Errorf("%w: %w", views.ErrInvalidCursor, errStoreRow), connect.CodeInvalidArgument},
		{errStoreRow, connect.CodeInternal},
	} {
		var log bytes.Buffer
		c := fiefClient(t, &fiefPorts{err: tt.err}, &log)
		_, err := c.GetFief(t.Context(), connect.NewRequest(&viewsv1.GetFiefRequest{SessionToken: "owner", FiefId: "x"}))
		if connect.CodeOf(err) != tt.code || strings.Contains(err.Error(), "12345") {
			t.Errorf("%v: %v", tt.err, err)
		}
		if strings.Contains(log.String(), "12345") {
			t.Errorf("the log quotes an amount: %s", log.String())
		}
	}
	c := fiefClient(t, &fiefPorts{}, &bytes.Buffer{})
	if _, err := c.HasFiefs(t.Context(), connect.NewRequest(&viewsv1.HasFiefsRequest{})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Errorf("no session: %v", err)
	}
	orders, err := c.ListFiefOrders(t.Context(), connect.NewRequest(&viewsv1.ListFiefOrdersRequest{SessionToken: "owner", FiefId: "x"}))
	if err != nil || len(orders.Msg.GetOrders()) != 1 || !orders.Msg.GetOrders()[0].GetUnreadable() || orders.Msg.GetOrders()[0].GetLimitPrice() != nil {
		t.Errorf("an order that can't be read: %v, %v", orders, err)
	}
}
