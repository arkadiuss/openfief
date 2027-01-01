package main

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/connectrpc"
	"github.com/arkadiuss/openfief/internal/ingest/delivery"
	"github.com/arkadiuss/openfief/internal/ingest/treasurybonds"
	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1/connectorv1connect"
	ingestv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1/ingestv1connect"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// bondsConnector maps bond lots as the pl-treasury-bonds plugin does, into the
// demo's bond account, as of coreNow's date.
type bondsConnector struct {
	connectorv1connect.UnimplementedConnectorServiceHandler
}

func (bondsConnector) ImportBondLots(_ context.Context, req *connect.Request[connectorv1.ImportBondLotsRequest]) (*connect.Response[connectorv1.ImportBondLotsResponse], error) {
	entries, err := delivery.BondLotEntries(req.Msg)
	if err != nil {
		return nil, refused(err)
	}
	today, err := kernel.ParseDate("2026-10-28")
	if err != nil {
		return nil, refused(err)
	}
	for i := range entries.Lots {
		publishedTerms(&entries.Lots[i])
	}
	m, terms, err := treasurybonds.Mapper{}.Map(&entries, nil, today)
	if err != nil {
		return nil, refused(err)
	}
	d, err := delivery.FromMapping(req.Msg.GetBatchId(), string(treasurybonds.Institution), &m)
	if err != nil {
		return nil, refused(err)
	}
	d.BondTerms = delivery.BondTerms(terms)
	return connect.NewResponse(&connectorv1.ImportBondLotsResponse{Delivery: d}), nil
}

// publishedTerms fills in the terms the owner left to the connector on a lot of
// EDO0536, as if the ministry's data listed 5.60% then a 2.00% margin; every
// other series it doesn't list.
func publishedTerms(l *ingest.BondLot) {
	if l.Series().String() != "EDO0536" || !l.PublishedRates {
		return
	}
	l.Terms.FirstPeriodRate, l.Terms.Margin, l.PublishedRates = kernel.NewDecimal(56, -3), kernel.NewDecimal(2, -2), false
	l.Terms.EarlyRedemptionFee, l.Terms.FeeSource, l.ReviewedFee = kernel.NewMoney(kernel.NewDecimal(3, 0), pl.Nominal().Currency()), pl.FeeFromTable, false
	l.Terms.Attribution = &pl.Attribution{
		Publisher: "Ministerstwo Finansów", Dataset: "synthetic", License: "CC BY 4.0", URL: "https://example.com/data",
		Made: l.Purchased, Fetched: time.Date(2026, 10, 1, 8, 0, 0, 0, time.UTC), Processing: "synthetic",
	}
}

// refused is the connector's INVALID_ARGUMENT answer to err.
func refused(err error) *connect.Error { return connect.NewError(connect.CodeInvalidArgument, err) }

// staticTokens issues coreToken for every instance.
type staticTokens struct{}

func (staticTokens) TokenFor(context.Context, string) (string, error) { return coreToken, nil }

// bondLotAPI is a generated BondLotService client.
type bondLotAPI struct {
	ingestv1connect.BondLotServiceClient
}

// bondLotClient returns a BondLotService client of srv that presents token
// as the view plugin's.
func bondLotClient(srv *httptest.Server) bondLotAPI {
	bearer := connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			req.Header().Set("Authorization", "Bearer "+uiCaller)
			return next(ctx, req)
		}
	})
	return bondLotAPI{ingestv1connect.NewBondLotServiceClient(srv.Client(), srv.URL, connect.WithInterceptors(bearer))}
}

// edoRequest asks to add a synthetic lot of 40 EDO0536 bonds bought on
// 2026-05-04, at 6.80% then a 2.00% margin, with a 2.00 PLN fee, to account.
func edoRequest(session, account string) *connect.Request[ingestv1.AddBondLotRequest] {
	return connect.NewRequest(&ingestv1.AddBondLotRequest{
		Origin: localUI, SessionToken: session, AccountId: account,
		Lot: &ingestv1.BondLot{
			Series: "EDO0536", Quantity: "40", PurchaseDate: "2026-05-04",
			FirstPeriodRatePercent: "6.80", MarginPercent: "2.00", EarlyRedemptionFeePln: "2.00",
		},
	})
}

// bondsDiscovery is the cluster as discovery sees it: bonds-main runs,
// books for the treasury bond registry (D-182) and may deliver bond
// series terms (D-179).
type bondsDiscovery struct{}

func (bondsDiscovery) ConnectorInstances(context.Context) ([]string, error) {
	return []string{"bonds-main"}, nil
}

func (bondsDiscovery) Declarations(_ context.Context, instance string) (ingest.Declarations, error) {
	return ingest.Declarations{Institutions: []ingest.InstitutionID{ingest.TreasuryBonds}, BondTerms: instance == "bonds-main"}, nil
}

func TestBondLotService(t *testing.T) {
	t.Parallel()
	dsn := emptyDatabase(t)
	out := enrollCmd(t, dsn)
	code := enrollCode(t, out)
	c, srv, pool := startCoreForUI(t, dsn, func(*serveConfig) {})
	ac := authClient(srv.URL, srv.Client(), uiCaller)
	session := passkeyLogin(t, ac, passkeyEnroll(t, ac, code))
	saveDemoRegistry(t, dsn)
	if _, err := connectorCmd(t, dsn, nil, "bind", "--instance=bonds-main", "--account="+string(demo.BondsAccount)); err != nil {
		t.Fatalf("connector bind: %v", err)
	}
	lots := bondLotClient(srv)
	if _, err := lots.AddBondLot(t.Context(), edoRequest(session, string(demo.BondsAccount))); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("AddBondLot before the core found any connector = %v, want Unavailable", err)
	}
	port := serveConnector(t, bondsConnector{})
	c.deps.entries.setDiscovery(bondsDiscovery{})
	c.deps.entries.set(connectrpc.NewClient(connectrpc.H2CClient(), func(string) (string, error) {
		return fmt.Sprintf("http://127.0.0.1:%d", port), nil
	}, staticTokens{}))
	c.deps.entries.setDiscovery(bondsDiscovery{})

	// The lot is booked on its real purchase date as a deposit of its cost
	// and a buy (D-98).
	got, err := lots.AddBondLot(t.Context(), edoRequest(session, string(demo.BondsAccount)))
	if err != nil || got.Msg.GetNew() != 2 {
		t.Fatalf("AddBondLot = %v, %v; want a new deposit and buy", got, err)
	}
	again, err := lots.AddBondLot(t.Context(), edoRequest(session, string(demo.BondsAccount)))
	if err != nil || again.Msg.GetUnchanged() != 2 || again.Msg.GetNew() != 0 {
		t.Errorf("entering the lot again = %v, %v; want it unchanged (D-18, D-98)", again, err)
	}
	checkBondLotRefusals(t, lots, session)
	checkBondLotList(t, lots, session)
	checkBondValued(t, srv, session)
	checkBondLotDeleted(t, lots, session)
	// Each lot entered and each deletion made is an entry of the owner's (D-211); the entry before the core
	// found a connector, and the refused calls, left none.
	entered, deleted := identity.ActionBondLotAdded, identity.ActionBondLotDeleted
	// The list booked twice and the lot it replaced are three more.
	wantEntriesOf(t, pool, []identity.AuditAction{entered, deleted}, entered, entered, entered, entered, entered, deleted, deleted)
}

// checkBondLotList books a list of two lots at once, again as a form sent
// twice does, and then with other bonds in the first, which takes the owner's
// confirmation (D-315), as does a lot whose published terms replace those the
// owner entered for its series (D-97). A list with a wrong line books nothing.
func checkBondLotList(t *testing.T, lots bondLotAPI, session string) {
	t.Helper()
	const (
		list  = "OTS1226 5 2026-09-01\nOTS0127 6 2026-10-05"
		other = "OTS1226 9 2026-09-01"
	)
	for _, step := range []struct {
		name, text                  string
		replace, shown              bool
		refused                     connect.Code
		added, versioned, unchanged int32
	}{
		{name: "a wrong line", text: list + "\nEDO0536 x 2026-05-04", refused: connect.CodeInvalidArgument},
		{name: "a new deposit and buy of both lots", text: list, added: 4},
		{name: "the same list again", text: list, unchanged: 4},
		{name: "another number of bonds", text: other, refused: connect.CodeAlreadyExists},
		{name: "the published terms in place of the owner's", text: "EDO0536 1 2036-05-05", refused: connect.CodeAlreadyExists},
		{name: "a replacement the owner wasn't shown", text: other, replace: true, refused: connect.CodeAlreadyExists},
		{name: "a confirmed replacement", text: other, replace: true, shown: true, versioned: 2},
	} {
		req := &ingestv1.AddBondLotsRequest{Origin: localUI, SessionToken: session, AccountId: string(demo.BondsAccount), Text: step.text, Replace: step.replace}
		if step.shown {
			read, err := lots.ReadBondLots(t.Context(), connect.NewRequest(&ingestv1.ReadBondLotsRequest{
				Origin: localUI, SessionToken: session, AccountId: string(demo.BondsAccount), Text: step.text,
			}))
			if err != nil {
				t.Fatalf("%s: reading the list: %v", step.name, err)
			}
			req.Replaces = read.Msg.GetReplaces()
		}
		got, err := lots.AddBondLots(t.Context(), connect.NewRequest(req))
		if err != nil {
			if step.refused == 0 || connect.CodeOf(err) != step.refused {
				t.Fatalf("%s: %v, want code %v", step.name, err, step.refused)
			}
			continue
		}
		want := []any{connect.Code(0), step.added, step.versioned, step.unchanged}
		if diff := cmp.Diff(want, []any{step.refused, got.Msg.GetNew(), got.Msg.GetNewVersions(), got.Msg.GetUnchanged()}); diff != "" {
			t.Errorf("%s: code, new, new versions and unchanged (-want +got):\n%s", step.name, diff)
		}
	}
}

// TestTwoLotsOfOneDayAtOnce enters two lots of one series and day at the same
// time, each before the other is booked: one is booked, and the other is refused
// with it named, never booked over it unasked (D-315).
func TestTwoLotsOfOneDayAtOnce(t *testing.T) {
	t.Parallel()
	r := newBondRace(t)
	gate := newGate()
	r.conn.gmu.Lock()
	r.conn.delete = gate
	r.conn.gmu.Unlock()
	purchased, err := kernel.ParseDate("2026-05-04")
	if err != nil {
		t.Fatalf("ParseDate: %v", err)
	}
	const entries = 2
	errs := make(chan error, entries)
	for n := range entries {
		lot := ingest.BondLot{Terms: edoTerms(t), Quantity: kernel.NewQuantity(kernel.NewDecimal(int64(n)+1, 0)), Purchased: purchased, Purchase: ingest.PurchaseCash}
		go func() { errs <- addBondLot(t.Context(), r.dsn, r.port, &lot) }()
	}
	for range entries {
		<-gate.started // both were checked, and neither is booked
	}
	close(gate.release)
	first, second := <-errs, <-errs
	if first != nil {
		first, second = second, first
	}
	refused, ok := errors.AsType[*ingest.ReplacesError](second)
	if first != nil || !ok || len(refused.Replaces) != 1 {
		t.Errorf("entering both = %v and %v; want one booked and the other refused with it named", first, second)
	}
	// The account's other lot, and the deposit and the buy of the one booked.
	if keys := currentKeys(t, r.dsn); len(keys) != 3 {
		t.Errorf("current transactions %v, want three", keys)
	}
}

// edoTerms are synthetic terms of EDO0536 the owner entered.
func edoTerms(t *testing.T) pl.Terms {
	t.Helper()
	s, err := pl.ParseSeries("EDO0536")
	if err != nil {
		t.Fatalf("ParseSeries: %v", err)
	}
	return pl.Terms{
		Series: s, FirstPeriodRate: kernel.NewDecimal(68, -3), Margin: kernel.NewDecimal(2, -2),
		EarlyRedemptionFee: kernel.NewMoney(kernel.NewDecimal(2, 0), pl.Nominal().Currency()), FeeSource: pl.FeeEntered,
	}
}

// checkBondLotDeleted deletes the lot as a correction (D-100): a new version
// of its deposit and its buy, then nothing when deleted again; a lot never
// entered is refused.
func checkBondLotDeleted(t *testing.T, lots bondLotAPI, session string) {
	t.Helper()
	del := func(date string) (*connect.Response[ingestv1.DeleteBondLotResponse], error) {
		return lots.DeleteBondLot(t.Context(), connect.NewRequest(&ingestv1.DeleteBondLotRequest{
			Origin: localUI, SessionToken: session, AccountId: string(demo.BondsAccount), Series: "EDO0536", PurchaseDate: date,
		}))
	}
	got, err := del("2026-05-04")
	if err != nil || got.Msg.GetNewVersions() != 2 {
		t.Errorf("DeleteBondLot = %v, %v; want the deposit and the buy superseded", got, err)
	}
	if got, err = del("2026-05-04"); err != nil || got.Msg.GetUnchanged() != 2 {
		t.Errorf("deleting again = %v, %v; want it unchanged", got, err)
	}
	if _, err = del("2026-05-05"); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("deleting a lot never entered: %v, want InvalidArgument", err)
	}
}

// enrollCode returns the code of the enrollment link enroll-link printed.
func enrollCode(t *testing.T, out string) string {
	t.Helper()
	var link string
	if _, err := fmt.Sscanln(out, &link); err != nil {
		t.Fatalf("enroll-link printed %q: %v", out, err)
	}
	const prefix = localUI + "/enroll#code="
	if len(link) <= len(prefix) || link[:len(prefix)] != prefix {
		t.Fatalf("enroll-link printed %q", out)
	}
	return link[len(prefix):]
}

// checkBondLotRefusals checks that the core refuses a lot from a caller that
// is not a view plugin, from an unknown session, and for an account no
// connector is bound to.
func checkBondLotRefusals(t *testing.T, lots bondLotAPI, session string) {
	t.Helper()
	ctx := t.Context()
	if _, err := lots.AddBondLot(ctx, edoRequest("ofsess_nope_nope", string(demo.BondsAccount))); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Errorf("an unknown session: %v, want Unauthenticated", err)
	}
	if _, err := lots.AddBondLot(ctx, edoRequest(session, string(demo.IBKRAccount))); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("an account without a bond connector: %v, want FailedPrecondition", err)
	}
}

// checkBondValued waits until the demo bond account is valued through
// 2026-10-28 and checks the lot's stored values there in a taxable account
// (D-77): one bond is worth 100 × (1 + 0.068 × 177 / 365) = 103.30 PLN, so
// 4132.00 gross for the lot; net of Belka tax on its 132.00 of interest
// (25.08) at maturity 4106.92; redeemed today the 2.00 PLN fee per bond,
// 80.00, and Belka tax on 52.00 (9.88) leave 4042.12.
func checkBondValued(t *testing.T, srv *httptest.Server, session string) {
	t.Helper()
	path := "/v1/accounts/" + string(demo.BondsAccount) + "/valuations?from=2026-10-28&to=2026-10-28"
	deadline := time.Now().Add(2 * time.Minute)
	for {
		var got viewsv1.ListAccountValuationsResponse
		getJSON(t, srv, path, session, &got)
		for _, v := range got.GetValuations() {
			if v.GetInstrument().GetSymbol() != "EDO0536" || v.GetValue() == nil {
				continue
			}
			got := []string{v.GetBasis().String(), v.GetValue().GetAmount(), v.GetNetReporting().GetAmount(), v.GetLiquidationReporting().GetAmount()}
			want := []string{"VALUATION_BASIS_GROSS_ACCRUED", "4132", "4106.92", "4042.12"}
			if !slices.Equal(got, want) {
				t.Errorf("the lot's valuation = %v, want gross, net and liquidation %v", got, want)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the bond lot was not valued by %s: %v", deadline, got.GetValuations())
		}
		time.Sleep(50 * time.Millisecond)
	}
}
