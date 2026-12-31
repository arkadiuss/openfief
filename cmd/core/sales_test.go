package main

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
	"github.com/arkadiuss/openfief/internal/kernel"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	ledgerpg "github.com/arkadiuss/openfief/internal/ledger/postgres"
	portfoliopg "github.com/arkadiuss/openfief/internal/portfolio/postgres"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/selling"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// deskFixture is the owner's sale over the fixture's ledger, with an owner who has a passkey, and
// fief-1 and fief-2 suspended with 2 units each.
type deskFixture struct {
	*ledgerFixture

	owner *signingOwner
	desk  *saleDesk
	log   *bytes.Buffer
}

func newDeskFixture(t *testing.T) *deskFixture {
	t.Helper()
	f := &deskFixture{ledgerFixture: newLedgerFixture(t), log: &bytes.Buffer{}}
	for _, id := range []fiefs.ID{"fief-1", "fief-2"} {
		f.open(t, id, "2000", fiefs.ModeAutotrade)
		f.buy(t, id, "buy-"+string(id), 2)
		_, err := f.ledger.Suspend(t.Context(), id, fiefs.SuspensionDrawdownLimit)
		noErr(t, "suspending", err)
	}
	cfg := &authConfig{ApprovalKinds: identityapp.ApprovalKinds{}}
	f.owner = ownerOf(t, f.pool, cfg)
	db := joined(f.pool)
	f.desk = &saleDesk{
		signer: f.owner.auth, owners: &ownerSessions{auth: f.owner.auth, origins: cfg.Origins, noSession: selling.ErrNoSession, notOwner: selling.ErrNotOwner},
		books: f.ledger, modes: f.fiefs, fiefs: fiefspg.New(db), orders: executionpg.New(db),
		names: &fiefPages{fiefs: fiefspg.New(db), accounts: ledgerapp.New(ledgerpg.New(db)), sleeves: portfoliopg.New(db)},
		log:   slog.New(slog.NewTextHandler(f.log, &slog.HandlerOptions{Level: slog.LevelDebug})),
	}
	return f
}

func (o *signingOwner) sells() selling.Caller {
	return selling.Caller{Origin: localUI, SessionToken: o.session}
}

// shows returns the sale of everything the preview shows of the fiefs, at below percent.
func (f *deskFixture) shows(t *testing.T, below kernel.Decimal, of ...string) *views.SaleOrder {
	t.Helper()
	seen, err := f.desk.Preview(t.Context(), &views.SaleOf{Fiefs: of}, &below)
	noErr(t, "the preview", err)
	out := &views.SaleOrder{BelowPercent: seen.BelowPercent}
	for i := range seen.Fiefs {
		for _, h := range seen.Fiefs[i].Holdings {
			if h.Units.Sign() == 0 {
				continue
			}
			out.Holdings = append(out.Holdings, views.SaleOrderHolding{Fief: seen.Fiefs[i].ID, Instrument: h.Instrument, Units: h.Units, Pricing: views.SaleAtPercent})
		}
	}
	return out
}

// signs has the owner sign the sale with their passkey.
func (f *deskFixture) signs(t *testing.T, order *views.SaleOrder) (ceremony string, credential []byte) { //nolint:nonamedreturns // they say which is which
	t.Helper()
	c, err := f.desk.Begin(t.Context(), f.owner.sells(), order)
	noErr(t, "beginning a sale", err)
	credential, err = f.owner.dev.Get(c.Options, localUI)
	noErr(t, "signing", err)
	return c.ID, credential
}

// TestTheOwnersSignatureSells has the owner sign the sale of two fiefs at 5% below the latest price of
// 100, of which one changes before the signature is handed in (D-266, D-271): that one isn't sold and
// the other is, at the price the percentage gives then. The evidence kept with the sale verifies
// again, it sells once, and no line logged has any part of it.
func TestTheOwnersSignatureSells(t *testing.T) {
	t.Parallel()
	f, ctx := newDeskFixture(t), t.Context()
	order := f.shows(t, kernel.NewDecimal(5, 0), "fief-1", "fief-2")
	id, cred := f.signs(t, order)
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM execution.owner_sale"); n != 0 {
		t.Fatalf("%d sales before the signature is handed in", n)
	}
	_, err := f.ledger.SellAll(ctx, "fief-2", f.signedSale(t, "fief-2"))
	noErr(t, "another sale of the second fief", err)

	got, err := f.desk.Sell(ctx, f.owner.sells(), id, cred)
	noErr(t, "selling", err)
	want := views.SaleResult{BelowPercent: kernel.NewDecimal(5, 0), Fiefs: []views.SoldFief{
		{ID: "fief-1", Outcome: views.SaleSold, Orders: 1}, {ID: "fief-2", Outcome: views.SaleChanged},
	}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("the sale did (-want +got):\n%s", diff)
	}
	intent := one[execution.IntentID](t, f.ledgerFixture, "SELECT intent_id FROM execution.owner_sale WHERE fief_id = 'fief-1'")
	placed, err := executionpg.New(joined(f.pool)).Intent(ctx, intent)
	noErr(t, "the sale's intent", err)
	quote, err := f.sources.Market(ctx, f.in)
	noErr(t, "the quote", err)
	limit, err := fiefs.SalePrice(quote.Quote, kernel.NewDecimal(5, 0))
	noErr(t, "its price", err)
	if !placed.Intent.Limit.Equal(limit) {
		t.Errorf("it sells at %s, want %s", placed.Intent.Limit, limit)
	}
	kept := wantSaleEvidence(t, f, intent)
	if _, err := f.desk.Sell(ctx, f.owner.sells(), id, cred); !errors.Is(err, selling.ErrCeremonyOver) {
		t.Errorf("the same signature again: %v, want %v", err, selling.ErrCeremonyOver)
	}
	wantNoneOf(t, f.log.String(), &kept.Signature)

	// What it sold is offered no more.
	if left := f.shows(t, kernel.NewDecimal(5, 0), "fief-1"); len(left.Holdings) != 0 {
		t.Errorf("%d holdings are still offered", len(left.Holdings))
	}
}

// TestASecondPressSellsNoUnitTwice has the owner sign the same page again after its sale is ordered, as
// from a tab that still shows it: nothing more is ordered, and the page then says that every unit is on
// sale and none is left to sell.
func TestASecondPressSellsNoUnitTwice(t *testing.T) {
	t.Parallel()
	f := newDeskFixture(t)
	page := f.shows(t, kernel.NewDecimal(3, 0), "fief-1")
	const units = "SELECT sum(units)::text FROM execution.owner_sale JOIN execution.intent USING (intent_id)"
	for _, want := range []views.SaleOutcome{views.SaleSold, views.SaleChanged} {
		id, cred := f.signs(t, page)
		got, err := f.desk.Sell(t.Context(), f.owner.sells(), id, cred)
		noErr(t, "selling", err)
		if len(got.Fiefs) != 1 || got.Fiefs[0].Outcome != want {
			t.Errorf("the sale did %v, want %s", got.Fiefs, want)
		}
		if sold := one[string](t, f.ledgerFixture, units); sold != page.Holdings[0].Units.String() {
			t.Errorf("%s units are on sale, want %s", sold, page.Holdings[0].Units)
		}
	}
	seen, err := f.desk.Preview(t.Context(), &views.SaleOf{Fiefs: []string{"fief-1"}}, nil)
	noErr(t, "the preview", err)
	if h := seen.Fiefs[0].Holdings; len(h) != 1 || h[0].Units.Sign() != 0 || !h[0].OnSale.Equal(page.Holdings[0].Units) {
		t.Errorf("the page says %+v, want every unit on sale and none to sell", h)
	}
}

// wantSaleEvidence verifies the signature kept with the sale of the intent, and returns it: it holds for
// that sale, and not for one at another percentage.
func wantSaleEvidence(t *testing.T, f *deskFixture, id execution.IntentID) *executionapp.SignedSale {
	t.Helper()
	kept, err := executionpg.New(joined(f.pool)).SignedSale(t.Context(), id)
	noErr(t, "reading the signature", err)
	origin, err := identity.ParseOrigin(kept.Signature.Origin)
	noErr(t, "its origin", err)
	s := &kept.Signature
	again := identity.SaleOrder{Session: identity.SessionID(s.Session), Origin: origin, ExpiresAt: s.ExpiresAt, BelowPercent: kept.BelowPercent.String()}
	for i := range kept.Holdings {
		h := &kept.Holdings[i]
		again.Holdings = append(again.Holdings, identity.SaleOrderHolding{
			Fief: string(h.Fief), ISIN: h.Instrument.ISIN.String(), Symbol: h.Instrument.Symbol, Units: h.Units.String(), Pricing: string(h.Pricing),
		})
	}
	evidence := identity.ApprovalSignature{
		Origin: origin, Nonce: s.Nonce, CredentialID: s.CredentialID, PublicKey: s.PublicKey,
		AuthenticatorData: s.AuthenticatorData, ClientDataJSON: s.ClientDataJSON, Signature: s.Assertion,
	}
	noErr(t, "verifying the kept signature", webauthn.VerifySale(&again, &evidence))
	again.BelowPercent = "50"
	if err := webauthn.VerifySale(&again, &evidence); err == nil {
		t.Error("the signature verifies for another percentage")
	}
	return &kept
}

// TestWhatTheOwnerIsShownOfASale previews a sale by its fief, by an order of it and by the scope of a
// kill, and of what the owner can't sell.
func TestWhatTheOwnerIsShownOfASale(t *testing.T) {
	t.Parallel()
	f, ctx := newDeskFixture(t), t.Context()
	f.open(t, "fief-3", "1000", fiefs.ModeAutotrade)
	agent := string(f.get(t, "fief-1").Agent)
	for name, tt := range map[string]struct {
		of   views.SaleOf
		want []string
	}{
		"a fief":    {views.SaleOf{Fiefs: []string{"fief-1"}}, []string{"fief-1 true 1"}},
		"an order":  {views.SaleOf{Order: "buy-fief-2"}, []string{"fief-2 true 1"}},
		"an active": {views.SaleOf{Fiefs: []string{"fief-3"}}, []string{"fief-3 false 0"}},
		"a kill's":  {views.SaleOf{Scope: &views.KillScope{Kind: views.KillAgent, ID: agent}}, []string{"fief-1 true 1", "fief-2 true 1"}},
	} {
		seen, err := f.desk.Preview(ctx, &tt.of, nil)
		noErr(t, name, err)
		got := make([]string, 0, len(seen.Fiefs))
		for i := range seen.Fiefs {
			got = append(got, saleLine(&seen.Fiefs[i]))
		}
		if diff := cmp.Diff(tt.want, got); diff != "" || !seen.BelowPercent.Equal(kernel.NewDecimal(3, 0)) || !seen.Trading {
			t.Errorf("%s at %s%%, trading %t (-want +got):\n%s", name, seen.BelowPercent, seen.Trading, diff)
		}
	}
	for name, of := range map[string]views.SaleOf{"a fief there isn't": {Fiefs: []string{"fief-9"}}, "an order there isn't": {Order: "buy-9"}} {
		if _, err := f.desk.Preview(ctx, &of, nil); !errors.Is(err, selling.ErrUnknown) {
			t.Errorf("%s: %v, want %v", name, err, selling.ErrUnknown)
		}
	}
	for _, percent := range []int64{0, 100} {
		below := kernel.NewDecimal(percent, 0)
		if _, err := f.desk.Preview(ctx, &views.SaleOf{Fiefs: []string{"fief-1"}}, &below); !errors.Is(err, selling.ErrInvalidPercent) {
			t.Errorf("%d%% below: %v, want %v", percent, err, selling.ErrInvalidPercent)
		}
	}
}

func saleLine(f *views.SaleFief) string {
	priced := 0
	for i := range f.Holdings {
		if f.Holdings[i].Latest != nil && f.Holdings[i].Lowest != nil {
			priced++
		}
	}
	return f.ID + " " + map[bool]string{true: "true", false: "false"}[f.Sellable] + " " + string(rune('0'+priced))
}

// TestASaleWhileTradingIsOff sells nothing and says so.
func TestASaleWhileTradingIsOff(t *testing.T) {
	t.Parallel()
	f, ctx := newDeskFixture(t), t.Context()
	order := f.shows(t, kernel.NewDecimal(3, 0), "fief-1")
	f.desk.books, f.desk.gateway = nil, nil
	seen, err := f.desk.Preview(ctx, &views.SaleOf{Fiefs: []string{"fief-1"}}, nil)
	noErr(t, "the preview", err)
	if seen.Trading || len(seen.Fiefs) != 1 || len(seen.Fiefs[0].Holdings) != 0 {
		t.Errorf("the preview is %+v, want a fief with nothing to sell and no trading", seen)
	}
	_, begun := f.desk.Begin(ctx, f.owner.sells(), order)
	_, sold := f.desk.Sell(ctx, f.owner.sells(), "ceremony", nil)
	for name, err := range map[string]error{"beginning": begun, "selling": sold, "cancelling": f.desk.Cancel(ctx, f.owner.sells(), "buy-fief-1")} {
		if !errors.Is(err, selling.ErrTradingOff) {
			t.Errorf("%s: %v, want %v", name, err, selling.ErrTradingOff)
		}
	}
}

// TestTheOwnerCancelsTheirSale cancels an open sale and refuses an agent's order, one there isn't and a
// session that isn't the owner's.
func TestTheOwnerCancelsTheirSale(t *testing.T) {
	t.Parallel()
	f, ctx := newGatewayFixture(t), t.Context()
	f.halted(t)
	f.saleOpen(t)
	cfg := &authConfig{ApprovalKinds: identityapp.ApprovalKinds{}}
	owner := ownerOf(t, f.pool, cfg)
	desk := &saleDesk{
		owners: &ownerSessions{auth: owner.auth, origins: cfg.Origins, noSession: selling.ErrNoSession, notOwner: selling.ErrNotOwner},
		orders: executionpg.New(joined(f.pool)), gateway: f.gateway, log: quiet(),
	}
	sale := string(f.saleID(t))
	for _, tt := range []struct {
		name, order string
		by          selling.Caller
		want        error
	}{
		{"without a session", sale, selling.Caller{Origin: localUI}, selling.ErrNoSession},
		{"an agent's order", "buy-2", owner.sells(), selling.ErrNotASale},
		{"an order there isn't", "sale-9", owner.sells(), selling.ErrUnknown},
		{"the sale", sale, owner.sells(), nil},
	} {
		if err := desk.Cancel(ctx, tt.by, tt.order); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, err, tt.want)
		}
	}
	f.run(t)
	f.wantSaleEnded(t, f.saleID(t), 0, "released cancelled 0")
}

// TestWhatBecomesOfAFiefsSale says what each error of the ledger leaves the owner with. One that nobody
// knows the end of is never told as nothing sold.
func TestWhatBecomesOfAFiefsSale(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		err  error
		want views.SaleOutcome
	}{
		{nil, views.SaleSold},
		{fiefs.ErrSaleChanged, views.SaleChanged},
		{executionapp.ErrUnavailable, views.SaleUnavailable},
		{executionapp.ErrSaleNotServed, views.SaleNoConnection},
		{fiefs.ErrNotActive, views.SaleRefused},
		{fiefsapp.ErrUnknownFief, views.SaleRefused},
		{errSourceDown, views.SaleFailed},
	} {
		if got := saleOutcome(tt.err); got != tt.want {
			t.Errorf("%v leaves %s, want %s", tt.err, got, tt.want)
		}
	}
}

// TestWhyASaleIsNotCancelled says of each of the gateway's errors that ends the cancel what is so, and
// that the core goes on with it just for the others.
func TestWhyASaleIsNotCancelled(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ err, want error }{
		{executionapp.ErrNotOwnersSale, selling.ErrNotASale},
		{executionapp.ErrUnknownIntent, selling.ErrUnknown},
		{executionapp.ErrNoConnection, selling.ErrPlacedByHand},
		{executionapp.ErrHeldForOwner, selling.ErrTransactionHeld},
		{&execution.TransitionError{Event: execution.EventCancel}, selling.ErrSaleMovedOn},
		{executionapp.ErrAccountMissing, nil},
		{executionapp.ErrOrderNotListed, nil},
		{errSourceDown, nil},
	} {
		if got := cancelRefused(fmt.Errorf("cancelling an order: %w", tt.err)); !errors.Is(got, tt.want) {
			t.Errorf("%v is told as %v, want %v", tt.err, got, tt.want)
		}
	}
}

// TestASaleOnAnAccountThatLostItsConnection isn't sold by the core, and the preview says that nothing of it
// is sold here. A core that serves the orders the owner places by hand says that they do.
func TestASaleOnAnAccountThatLostItsConnection(t *testing.T) {
	t.Parallel()
	f, ctx := newDeskFixture(t), t.Context()
	order := f.shows(t, kernel.NewDecimal(3, 0), "fief-1")
	f.sources.accounts[0].Connection = fiefs.ConnectionNone
	seen, err := f.desk.Preview(ctx, &views.SaleOf{Fiefs: []string{"fief-1"}}, nil)
	noErr(t, "the preview", err)
	if seen.Fiefs[0].Connected || !seen.Fiefs[0].ByHand {
		t.Errorf("the preview says %+v, want no connection and orders placed by hand", seen.Fiefs[0])
	}
	bare := f.withoutManualOrders()
	f.desk.modes, f.desk.books = bare, executionapp.New(f.store, executionpg.New(joined(f.pool)), f.sources, bare, f.sources, f.outbox)
	seen, err = f.desk.Preview(ctx, &views.SaleOf{Fiefs: []string{"fief-1"}}, nil)
	noErr(t, "the preview", err)
	if seen.Fiefs[0].Connected || seen.Fiefs[0].ByHand {
		t.Errorf("the preview says %+v, want no way to sell", seen.Fiefs[0])
	}
	id, cred := f.signs(t, order)
	got, err := f.desk.Sell(ctx, f.owner.sells(), id, cred)
	noErr(t, "selling", err)
	if want := []views.SoldFief{{ID: "fief-1", Outcome: views.SaleNoConnection}}; !cmp.Equal(want, got.Fiefs) {
		t.Errorf("the sale did %+v, want %+v", got.Fiefs, want)
	}
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM execution.owner_sale"); n != 0 {
		t.Errorf("%d sales are stored", n)
	}

	// The connection doesn't come back by trying again, as what else fails may, so the answer names it.
	for _, down := range []string{"fees", "audit"} {
		f.sources.down = down
		if _, err := f.desk.books.SellAll(ctx, "fief-1", f.signedSale(t, "fief-1")); saleOutcome(err) != views.SaleNoConnection {
			t.Errorf("without a connection and with the %s down the sale did %q (%v), want %q", down, saleOutcome(err), err, views.SaleNoConnection)
		}
	}
}

// TestASaleMadeIsFoundWithoutAConnection returns the sales a signature made already, though the account
// lost its connection since.
func TestASaleMadeIsFoundWithoutAConnection(t *testing.T) {
	t.Parallel()
	f, ctx := newDeskFixture(t), t.Context()
	bare := f.withoutManualOrders()
	books := executionapp.New(f.store, executionpg.New(joined(f.pool)), f.sources, bare, f.sources, f.outbox)
	signed := f.signedSale(t, "fief-1")
	first, err := books.SellAll(ctx, "fief-1", signed)
	noErr(t, "selling", err)
	f.sources.accounts[0].Connection = fiefs.ConnectionNone
	again, err := books.SellAll(ctx, "fief-1", signed)
	noErr(t, "selling again", err)
	if len(first.Intents) != 1 || !again.Repeated || len(again.Intents) != 1 || again.Intents[0].ID != first.Intents[0].ID {
		t.Errorf("the same signature made %+v and then %+v, want the first sale again", first.Intents, again)
	}
}

// TestASaleWhoseCloseNobodyCanTell has no end, and both the preview and the result say so.
func TestASaleWhoseCloseNobodyCanTell(t *testing.T) {
	t.Parallel()
	f, ctx := newDeskFixture(t), t.Context()
	unknown := func() bool {
		seen, err := f.desk.Preview(ctx, &views.SaleOf{Fiefs: []string{"fief-1"}}, nil)
		noErr(t, "the preview", err)
		return seen.Fiefs[0].Holdings[0].CloseUnknown
	}
	if unknown() {
		t.Error("the preview doesn't know a close the calendar tells")
	}
	f.sources.down = "calendar"
	if !unknown() {
		t.Error("the preview doesn't say that nobody can tell the close")
	}
	id, cred := f.signs(t, f.shows(t, kernel.NewDecimal(3, 0), "fief-1"))
	got, err := f.desk.Sell(ctx, f.owner.sells(), id, cred)
	noErr(t, "selling", err)
	if want := []views.SoldFief{{ID: "fief-1", Outcome: views.SaleSold, Orders: 1, OpenEnded: 1}}; !cmp.Equal(want, got.Fiefs) {
		t.Errorf("the sale did %+v, want %+v", got.Fiefs, want)
	}
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM execution.owner_sale JOIN execution.intent USING (intent_id) WHERE expires_at IS NULL"); n != 1 {
		t.Errorf("%d stored sales have no end, want 1", n)
	}
	if unknown() {
		t.Error("the preview speaks of the close of units that are on sale")
	}
}

// TestTheSaleServiceIsOnThePluginPort asks a running core for a sale without a plugin's token: refused
// on the plugin port, and unknown to every other one.
func TestTheSaleServiceIsOnThePluginPort(t *testing.T) {
	t.Parallel()
	_, ports, _ := startCorePorts(t, emptyDatabase(t), nil, func(*serveConfig) {})
	for name, srv := range map[string]struct {
		client viewsv1connect.SaleServiceClient
		served bool
	}{
		"plugin":  {viewsv1connect.NewSaleServiceClient(ports.plugin.Client(), ports.plugin.URL), true},
		"browser": {viewsv1connect.NewSaleServiceClient(ports.browser.Client(), ports.browser.URL), false},
	} {
		_, err := srv.client.PreviewSale(t.Context(), connect.NewRequest(&viewsv1.PreviewSaleRequest{}))
		if served := connect.CodeOf(err) == connect.CodePermissionDenied; served != srv.served {
			t.Errorf("the %s port: %v", name, err)
		}
	}
}
