package ui

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sync"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	ingestv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1/ingestv1connect"
)

var (
	errSeriesMismatch = errors.New("invalid bond lot: EDO0636 bought on 2026-05-04 matures on 2036-05-04")
	errBondsDown      = errors.New("the connector can't be reached")
	errNoLots         = errors.New("the list is empty")
	errEntered        = errors.New("the account already has a lot of this series and day")
	errNeverEntered   = errors.New("no transaction to delete: EDO0636 bought on 2026-01-02")
)

// fakeBondLots is an in-memory BondLotService. Like the core, it wants the
// plugin's token and an owner-scoped session; it refuses series EDO0636 as
// a mismatched series and answers series COI0530 as if the connector were
// down.
type fakeBondLots struct {
	ingestv1connect.UnimplementedBondLotServiceHandler

	mu      sync.Mutex
	bearers []string
	added   []*ingestv1.AddBondLotRequest
	deleted []*ingestv1.DeleteBondLotRequest
	// lines answers ReadBondLots, many are the AddBondLots requests, and
	// entered makes the account have a lot of the same series and day as every
	// one added, which that would replace unless it is confirmed (enteredLot).
	lines   []*ingestv1.BondLotLine
	many    []*ingestv1.AddBondLotsRequest
	entered bool
	// leftOut and terms go with lines.
	leftOut []*ingestv1.LeftOutLine
	terms   []string
	// replaces is what ReadBondLots names as replaced.
	replaces []string
}

// enteredLot names a lot of 40 bonds of series bought on day that the account
// has, as the core does.
func enteredLot(series, day string) string { return "lot " + series + " " + day + " 40" }

// refuseEntered is the core's refusal of a lot that would replace name.
func refuseEntered(name string) *connect.Error {
	out := connect.NewError(connect.CodeAlreadyExists, errEntered)
	detail, err := connect.NewErrorDetail(&ingestv1.BondLotReplaces{Replaces: []string{name}})
	if err != nil {
		return connect.NewError(connect.CodeInternal, err)
	}
	out.AddDetail(detail)
	return out
}

// ReadBondLots answers the fake's lines, and for an empty text as the core does.
func (f *fakeBondLots) ReadBondLots(_ context.Context, r *connect.Request[ingestv1.ReadBondLotsRequest]) (*connect.Response[ingestv1.ReadBondLotsResponse], error) {
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if r.Msg.GetText() == "" {
		return nil, codeErr(connect.CodeInvalidArgument, errNoLots)
	}
	got := &ingestv1.ReadBondLotsResponse{}
	f.locked(func() { got.Lines, got.LeftOut, got.ReplacedTerms = f.lines, f.leftOut, f.terms })
	f.locked(func() { got.Replaces = f.replaces })
	return connect.NewResponse(got), nil
}

// AddBondLots answers the fake's lines, unless they would replace
// one without the owner's confirmation, or the text is "down", as if the
// connector were.
func (f *fakeBondLots) AddBondLots(_ context.Context, r *connect.Request[ingestv1.AddBondLotsRequest]) (*connect.Response[ingestv1.AddBondLotsResponse], error) {
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if r.Msg.GetText() == "down" {
		return nil, codeErr(connect.CodeUnavailable, errBondsDown)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.entered && (!r.Msg.GetReplace() || !slices.Equal(r.Msg.GetReplaces(), f.replaces)) {
		return nil, codeErr(connect.CodeAlreadyExists, errEntered)
	}
	f.many = append(f.many, r.Msg)
	out := &ingestv1.AddBondLotsResponse{BatchId: "b-3"}
	out.Lines = f.lines
	return connect.NewResponse(out), nil
}

// DeleteBondLot records the deletion; it refuses series EDO0636 as a lot
// never entered and answers series COI0530 as if the connector were down.
func (f *fakeBondLots) DeleteBondLot(_ context.Context, r *connect.Request[ingestv1.DeleteBondLotRequest]) (*connect.Response[ingestv1.DeleteBondLotResponse], error) {
	f.locked(func() { f.bearers = append(f.bearers, r.Header().Get("Authorization")) })
	if r.Header().Get("Authorization") != "Bearer "+pluginToken {
		return nil, codeErr(connect.CodePermissionDenied, nil)
	}
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	switch r.Msg.GetSeries() {
	case "EDO0636":
		return nil, codeErr(connect.CodeInvalidArgument, errNeverEntered)
	case "COI0530":
		return nil, codeErr(connect.CodeUnavailable, errBondsDown)
	}
	f.locked(func() { f.deleted = append(f.deleted, r.Msg) })
	return connect.NewResponse(&ingestv1.DeleteBondLotResponse{BatchId: "b-2", NewVersions: 1}), nil
}

func (f *fakeBondLots) AddBondLot(_ context.Context, r *connect.Request[ingestv1.AddBondLotRequest]) (*connect.Response[ingestv1.AddBondLotResponse], error) {
	f.locked(func() { f.bearers = append(f.bearers, r.Header().Get("Authorization")) })
	if r.Header().Get("Authorization") != "Bearer "+pluginToken {
		return nil, codeErr(connect.CodePermissionDenied, nil)
	}
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	switch r.Msg.GetLot().GetSeries() {
	case "EDO0636":
		return nil, codeErr(connect.CodeInvalidArgument, errSeriesMismatch)
	case "COI0530":
		return nil, codeErr(connect.CodeUnavailable, errBondsDown)
	}
	var entered bool
	f.locked(func() { entered = f.entered })
	if name := enteredLot(r.Msg.GetLot().GetSeries(), r.Msg.GetLot().GetPurchaseDate()); entered && !slices.Contains(r.Msg.GetReplaces(), name) {
		return nil, refuseEntered(name)
	}
	f.locked(func() { f.added = append(f.added, r.Msg) })
	switch {
	case entered:
		return connect.NewResponse(&ingestv1.AddBondLotResponse{BatchId: "b-1", NewVersions: 2}), nil
	case r.Msg.GetLot().GetSeries() == "TOS0729": // the account has the same lot
		return connect.NewResponse(&ingestv1.AddBondLotResponse{BatchId: "b-1", Unchanged: 2}), nil
	}
	return connect.NewResponse(&ingestv1.AddBondLotResponse{BatchId: "b-1", New: 2}), nil
}

// booked returns the AddBondLots requests.
func (f *fakeBondLots) booked() []*ingestv1.AddBondLotsRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.many)
}

// locked runs fn with the fake's lock held.
func (f *fakeBondLots) locked(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn()
}

// bondHarness is the harness with the fake account at the treasury bond
// registry.
func bondHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.read.locked(func() { h.read.institution = bondInstitution })
	return h
}

// lotForm is a posted lot of 40 bonds of series, bought for cash on
// 2026-05-04, at 6.80% then a 2.00% margin, with a 2.00 PLN fee, typed with
// spaces and in lower case.
func lotForm(series string) *http.Request {
	return purchasedForm(series, "cash")
}

// purchasedForm is lotForm bought as purchase says.
func purchasedForm(series, purchase string) *http.Request {
	return form("/accounts/"+accountID+"/bond-lots",
		"series=+"+series+"+&quantity=40&purchase_date=2026-05-04&purchase="+purchase+"&first_rate=6.80&margin=2.00&fee=2.00")
}

// TestAccountBondLotForm checks that only the owner sees the "Add bond
// lot" form, and only on a bond account's page, with the series' terms
// optional and the published data's source named (D-97), with the
// series' ISIN coming from it and an assumed fee asked about (D-214).
func TestAccountBondLotForm(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	rec := h.serve(t, withSession(request(http.MethodGet, "/accounts/"+accountID+"?tab=lots", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, `<h2 id="bond-lot-title">Add bond lot</h2>`, `action="/accounts/`+accountID+`/bond-lots?tab=lots#bond-lot-title"`,
		`name="series"`, `name="purchase_date"`, `name="purchase"`, `<option value="exchange"`, `name="first_rate"`, `name="fee"`, "Open lots",
		`action="/accounts/`+accountID+`/bond-lots/delete?tab=lots"`, `aria-label="Delete the SYN lot bought on 2026-01-02"`,
		"source: Ministerstwo Finansów, CC BY 4.0, processed by OpenFief", "reviewed table of the issue letters",
		"as does the series' ISIN", "the latest fee is assumed and the Inbox asks you to confirm it")
	wantNoBody(t, rec, `name="first_rate" value="" required`, `name="margin" value="" required`, `name="fee" value="" required`)
	rec = h.serve(t, withSession(request(http.MethodGet, "/accounts/"+accountID+"?tab=lots", ""), readSession))
	wantStatus(t, rec, http.StatusOK)
	wantNoBody(t, rec, "Add bond lot", "bond-lots/delete")
	other := newHarness(t)
	rec = other.serve(t, withSession(request(http.MethodGet, "/accounts/"+accountID+"?tab=lots", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantNoBody(t, rec, "Add bond lot", "bond-lots/delete")
}

// TestAddBondLot checks that a posted lot goes to the core with the
// plugin's token and the owner's session, and that the core's refusal and
// an unreachable connector show the page again with the reason and the
// lot as posted.
func TestAddBondLot(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	rec := h.serve(t, withSession(lotForm("edo0536"), ownerSession))
	wantGoesTo(t, rec, "/accounts/"+accountID+"?added=EDO0536_2026-05-04&next=1&tab=lots#bond-lot-title")
	var added []*ingestv1.AddBondLotRequest
	h.bondLots.locked(func() { added = append(added, h.bondLots.added...) })
	want := []*ingestv1.AddBondLotRequest{{
		Origin: "https://ui.example.com", SessionToken: ownerSession, AccountId: accountID, KeepEntered: true,
		Lot: &ingestv1.BondLot{
			Series: "EDO0536", Quantity: "40", PurchaseDate: "2026-05-04",
			FirstPeriodRatePercent: "6.80", MarginPercent: "2.00", EarlyRedemptionFeePln: "2.00",
			Purchase: ingestv1.BondPurchase_BOND_PURCHASE_CASH,
		},
	}}
	if diff := cmp.Diff(want, added, protocmp.Transform()); diff != "" {
		t.Errorf("lots handed to the core (-want +got):\n%s", diff)
	}
	if bearers := seen(h.bondLots, func() []string { return h.bondLots.bearers }); len(bearers) == 0 || bearers[0] != "Bearer "+pluginToken {
		t.Errorf("BondLotService callers = %v, want the plugin's token", bearers)
	}

	rec = h.serve(t, withSession(purchasedForm("EDO0636", "exchange"), ownerSession))
	wantStatus(t, rec, http.StatusBadRequest)
	wantBody(t, rec, "matures on 2036-05-04", `value="EDO0636"`, `value="2026-05-04"`, `<option value="exchange" selected>`)
	rec = h.serve(t, withSession(lotForm("COI0530"), ownerSession))
	wantStatus(t, rec, http.StatusServiceUnavailable)
	wantBody(t, rec, "its connector can&#39;t be reached now", `value="COI0530"`)
}

// TestAddBondLotRefusals checks that a read session can't add a lot and
// that a malformed form never reaches the core.
func TestAddBondLotRefusals(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	rec := h.serve(t, withSession(lotForm("EDO0536"), readSession))
	wantStatus(t, rec, http.StatusForbidden)
	rec = h.serve(t, withSession(form("/accounts/"+accountID+"/bond-lots", "series=EDO0536&quantity=40"), ownerSession))
	wantStatus(t, rec, http.StatusBadRequest)
	wantBody(t, rec, "The bond lot form is malformed.")
	rec = h.serve(t, withSession(purchasedForm("EDO0536", "gift"), ownerSession))
	wantStatus(t, rec, http.StatusBadRequest)
	wantBody(t, rec, "The bond lot form is malformed.")
	if bearers := seen(h.bondLots, func() []string { return h.bondLots.bearers }); len(bearers) != 0 {
		t.Errorf("refused forms reached the core %d times", len(bearers))
	}
}

// TestAddBondLotByExchange checks that a lot bought by exchange reaches the
// core as one (D-100).
func TestAddBondLotByExchange(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	rec := h.serve(t, withSession(purchasedForm("EDO0536", "exchange"), ownerSession))
	wantStatus(t, rec, http.StatusSeeOther)
	var added []*ingestv1.AddBondLotRequest
	h.bondLots.locked(func() { added = append(added, h.bondLots.added...) })
	if len(added) != 1 || added[0].GetLot().GetPurchase() != ingestv1.BondPurchase_BOND_PURCHASE_EXCHANGE {
		t.Errorf("lots handed to the core = %v, want one bought by exchange", added)
	}
}

// deleteForm is a posted delete button of the lot of series bought on
// 2026-01-02.
func deleteForm(series string) *http.Request {
	return form("/accounts/"+accountID+"/bond-lots/delete", "series="+series+"&purchase_date=2026-01-02")
}

// TestDeleteBondLot checks that the owner's delete button hands the lot's
// series and purchase date to the core (D-100), and that a refusal and an
// unreachable connector show the page again with the reason, while a read
// session and a malformed form never reach the core.
func TestDeleteBondLot(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	rec := h.serve(t, withSession(deleteForm("edo0536"), ownerSession))
	wantStatus(t, rec, http.StatusSeeOther)
	if loc := rec.Header().Get("Location"); loc != "/accounts/"+accountID+"?tab=lots#lots-title" {
		t.Errorf("Location = %q, want the account's open lots", loc)
	}
	var deleted []*ingestv1.DeleteBondLotRequest
	h.bondLots.locked(func() { deleted = append(deleted, h.bondLots.deleted...) })
	want := []*ingestv1.DeleteBondLotRequest{{
		Origin: "https://ui.example.com", SessionToken: ownerSession, AccountId: accountID, Series: "EDO0536", PurchaseDate: "2026-01-02",
	}}
	if diff := cmp.Diff(want, deleted, protocmp.Transform()); diff != "" {
		t.Errorf("deletions handed to the core (-want +got):\n%s", diff)
	}
	rec = h.serve(t, withSession(deleteForm("EDO0636"), ownerSession))
	wantStatus(t, rec, http.StatusBadRequest)
	wantBody(t, rec, "no transaction to delete")
	rec = h.serve(t, withSession(deleteForm("COI0530"), ownerSession))
	wantStatus(t, rec, http.StatusServiceUnavailable)
	wantBody(t, rec, "its connector can&#39;t be reached now")

	before := len(seen(h.bondLots, func() []string { return h.bondLots.bearers }))
	rec = h.serve(t, withSession(deleteForm("EDO0536"), readSession))
	wantStatus(t, rec, http.StatusForbidden)
	rec = h.serve(t, withSession(form("/accounts/"+accountID+"/bond-lots/delete", "series=EDO0536"), ownerSession))
	wantStatus(t, rec, http.StatusBadRequest)
	if after := len(seen(h.bondLots, func() []string { return h.bondLots.bearers })); after != before {
		t.Errorf("refused deletions reached the core %d times", after-before)
	}
}
