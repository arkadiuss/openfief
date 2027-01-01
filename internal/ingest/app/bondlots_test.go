package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// bondsAccount is the synthetic account the bond lots go into.
const bondsAccount ledger.AccountID = "acc-bonds"

// fakeOwners accepts the session "owner" and refuses any other with err.
type fakeOwners struct {
	err error
	// denied are the accounts the authorizer refuses the owner to change,
	// as one that denies some accounts would (D-163).
	denied []ledger.AccountID
}

func (f fakeOwners) CheckOwner(_ context.Context, _, session string) error {
	if session == "owner" {
		return nil
	}
	return f.err
}

func (f fakeOwners) Changeable(ctx context.Context, origin, session string, accounts []ledger.AccountID) ([]ledger.AccountID, error) {
	if err := f.CheckOwner(ctx, origin, session); err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Clone(accounts), func(a ledger.AccountID) bool { return slices.Contains(f.denied, a) }), nil
}

// fakeAccountBindings binds instances to every account, or fails with err.
type fakeAccountBindings struct {
	instances []string
	err       error
}

func (f fakeAccountBindings) BoundInstances(context.Context, ledger.AccountID) ([]string, error) {
	return f.instances, f.err
}

// fakeRecorder records the batches it is given, or fails with err.
type fakeRecorder struct {
	err       error
	instances []string
	batches   []ingest.Batch
}

func (f *fakeRecorder) RecordBatch(_ context.Context, instance string, b *ingest.Batch) error {
	if f.err != nil {
		return f.err
	}
	f.instances, f.batches = append(f.instances, instance), append(f.batches, *b)
	return nil
}

// edoLot is a synthetic lot of 40 EDO0536 bonds bought on 2026-05-04.
func edoLot(t *testing.T) ingest.BondLot {
	t.Helper()
	series, err := pl.ParseSeries("EDO0536")
	if err != nil {
		t.Fatalf("ParseSeries: %v", err)
	}
	purchased, err := kernel.ParseDate("2026-05-04")
	if err != nil {
		t.Fatalf("ParseDate: %v", err)
	}
	fee, err := kernel.ParseMoney("2.00", pl.Nominal().Currency())
	if err != nil {
		t.Fatalf("ParseMoney: %v", err)
	}
	return ingest.BondLot{
		Terms:    pl.Terms{Series: series, FirstPeriodRate: kernel.NewDecimal(6, -2), Margin: kernel.NewDecimal(2, -2), EarlyRedemptionFee: fee},
		Quantity: kernel.NewQuantity(kernel.NewDecimal(40, 0)), Purchased: purchased,
	}
}

// bondDelivery is what a bond connector delivers for edoLot in account: a
// deposit and a buy, and the series' terms.
func bondDelivery(t *testing.T, account ledger.AccountID) app.Delivery {
	t.Helper()
	l := edoLot(t)
	isin, err := ledger.ParseISIN("PLEDO0536000")
	if err != nil {
		t.Fatalf("ParseISIN: %v", err)
	}
	in := ledger.Instrument{ISIN: isin, Symbol: "EDO0536"}
	header := func(id string) ledger.TransactionHeader {
		return ledger.TransactionHeader{Key: ledger.TransactionKey{Source: "bonds", ExternalID: id}, Account: account, Date: l.Purchased}
	}
	deposit, err1 := ledger.NewDeposit(header("deposit"), l.Cost())
	buy, err2 := ledger.NewBuy(header("buy"), in, l.Quantity, l.Cost(), kernel.Money{})
	if err := errors.Join(err1, err2); err != nil {
		t.Fatalf("building the delivery: %v", err)
	}
	return app.Delivery{
		Institution: "pl-treasury-bonds",
		Mapping:     ingest.Mapping{Transactions: []ledger.Transaction{deposit, buy}},
		BondTerms:   []ingest.BondTerms{{Instrument: in, Terms: l.Terms}},
	}
}

// bondLots returns BondLots over the fakes, with today 2026-10-29 and
// batch IDs b-1, b-2, ...
func bondLots(t *testing.T, caller *fakeCaller, l *fakeLedger, stores *fakeStores, instances []string) *app.BondLots {
	t.Helper()
	today, err := kernel.ParseDate("2026-10-29")
	if err != nil {
		t.Fatalf("ParseDate: %v", err)
	}
	c := connectors(t, caller, l, stores)
	c.Bindings = &fakeBindings{accounts: []ledger.AccountID{bondsAccount}}
	n := 0
	return &app.BondLots{
		Owners: fakeOwners{err: app.ErrNoSession}, Bindings: fakeAccountBindings{instances: instances}, Connectors: c,
		Batches:    &fakeRecorder{},
		Today:      func() kernel.Date { return today },
		NewBatchID: func() ingest.BatchID { n++; return ingest.BatchID(fmt.Sprintf("b-%d", n)) },
	}
}

func TestBondLotsAdd(t *testing.T) {
	t.Parallel()
	caller := &fakeCaller{delivery: bondDelivery(t, bondsAccount)}
	l := &fakeLedger{summary: ingest.ImportSummary{New: 2}}
	stores := &fakeStores{}
	lot := edoLot(t)
	b := bondLots(t, caller, l, stores, []string{"bonds-main"})
	got, err := b.Add(t.Context(), "https://ui.example.com", "owner", bondsAccount, &lot, app.Confirmed{})
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	want := ingest.Batch{
		ID: "b-1", Institution: "pl-treasury-bonds", Source: app.SourceEntry, Mode: ingest.ModeTransactions, Started: march2(t),
		Transactions: 2, Imported: ingest.ImportSummary{New: 2}, Accounts: []ledger.AccountID{bondsAccount},
		PerAccount: []ingest.AccountCounts{{Account: bondsAccount, Transactions: 2}},
	}
	if diff := cmp.Diff(want, got, cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("Add batch (-want +got):\n%s", diff)
	}
	rec, isFake := b.Batches.(*fakeRecorder)
	if !isFake {
		t.Fatalf("Batches is %T, want the fake recorder", b.Batches)
	}
	if diff := cmp.Diff([]ingest.Batch{want}, rec.batches, cmpopts.EquateEmpty()); diff != "" || len(rec.instances) != 1 || rec.instances[0] != "bonds-main" {
		t.Errorf("recorded %v for %v; want the batch once for bonds-main (-want +got):\n%s", rec.batches, rec.instances, diff)
	}
	checkHandedOver(t, caller, l, stores)
}

// checkHandedOver checks that the lot went to bonds-main as batch b-1 and
// was imported (checkImported).
func checkHandedOver(t *testing.T, caller *fakeCaller, l *fakeLedger, stores *fakeStores) {
	t.Helper()
	if caller.instance != "bonds-main" || caller.id != "b-1" || len(caller.lots) != 1 || caller.lots[0].Series().String() != "EDO0536" {
		t.Errorf("handed %v as %s to %s; want the lot as b-1 to the bound instance bonds-main", caller.lots, caller.id, caller.instance)
	}
	// D-118: the lot goes with the account it was entered on.
	if caller.entries.Account != bondsAccount {
		t.Errorf("account sent = %q, want %q", caller.entries.Account, bondsAccount)
	}
	// The account is not seeded with opening lots, so no go-live is sent:
	// the lot is booked on its purchase date (D-98).
	if !caller.entries.GoLive.IsZero() {
		t.Errorf("go-live sent = %s, want none for an account not seeded", caller.entries.GoLive)
	}
	checkImported(t, l, stores)
}

// checkImported checks that the lot's transactions were imported once,
// unseeded, with keys scoped to the instance, and that EDO0536's terms were
// stored.
func checkImported(t *testing.T, l *fakeLedger, stores *fakeStores) {
	t.Helper()
	if l.seeds != 0 || l.calls != 1 || l.openingLots != 1 {
		t.Errorf("ledger seeds = %d, calls = %d, opening-lot imports = %d; want one import that takes opening lots one at a time and no seeding", l.seeds, l.calls, l.openingLots)
	}
	for i := range l.txs {
		if l.txs[i].Key.Source != "plugin:bonds-main:bonds" {
			t.Errorf("imported key %s; want its source scoped to the instance (D-48)", l.txs[i].Key)
		}
	}
	if len(stores.terms) != 1 || stores.terms[0].Instrument.Symbol != "EDO0536" {
		t.Errorf("stored terms %v; want EDO0536's", stores.terms)
	}
}

// refusal is one way BondLots.Add refuses a lot: the session, the lot, the
// instances bound to the account, and what the connector does.
type refusal struct {
	name      string
	session   string
	owners    error
	lot       func(l *ingest.BondLot)
	instances []string
	bindErr   error
	delivered ledger.AccountID
	callErr   error
	wantErr   error
}

// ok is a refusal's starting point: everything as in a successful Add.
func ok(name string) *refusal {
	return &refusal{name: name, session: "owner", lot: func(*ingest.BondLot) {}, instances: []string{"bonds-main"}, delivered: bondsAccount}
}

func TestBondLotsAddRefuses(t *testing.T) {
	t.Parallel()
	tests := []*refusal{
		with(ok("no session"), func(r *refusal) { r.session, r.owners, r.wantErr = "nope", app.ErrNoSession, app.ErrNoSession }),
		with(ok("a read-scoped session"), func(r *refusal) { r.session, r.owners, r.wantErr = "reader", app.ErrNotOwner, app.ErrNotOwner }),
		with(ok("a lot bought after today"), func(r *refusal) {
			r.lot = func(l *ingest.BondLot) {
				l.Terms.Series.MaturityMonth, l.Terms.Series.MaturityYear = 11, 2036
				l.Purchased = l.Purchased.AddDays(184) // 2026-11-04
			}
			r.wantErr = ingest.ErrInvalidBondLot
		}),
		with(ok("a lot under the wrong series"), func(r *refusal) {
			r.lot, r.wantErr = func(l *ingest.BondLot) { l.Purchased = l.Purchased.AddDays(40) }, ingest.ErrInvalidBondLot
		}),
		with(ok("no connector bound to the account"), func(r *refusal) { r.instances, r.wantErr = nil, app.ErrNoConnector }),
		with(ok("two connectors bound to the account"), func(r *refusal) {
			r.instances, r.wantErr = []string{"bonds-a", "bonds-b"}, app.ErrNoConnector
		}),
		with(ok("bindings that can't be read"), func(r *refusal) { r.bindErr, r.wantErr = errStore, errStore }),
		with(ok("the connector refuses the lot"), func(r *refusal) {
			r.callErr, r.wantErr = fmt.Errorf("%w: synthetic", app.ErrEntryRefused), app.ErrEntryRefused
		}),
		with(ok("the connector takes no bond lots"), func(r *refusal) {
			r.callErr, r.wantErr = fmt.Errorf("%w: synthetic", app.ErrNoEntries), app.ErrNoEntries
		}),
		with(ok("a delivery into another account"), func(r *refusal) { r.delivered, r.wantErr = "acc-other", ingest.ErrAccountNotBound }),
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			caller := &fakeCaller{delivery: bondDelivery(t, tt.delivered), err: tt.callErr}
			l, stores := &fakeLedger{}, &fakeStores{}
			b := bondLots(t, caller, l, stores, tt.instances)
			b.Bindings = fakeAccountBindings{instances: tt.instances, err: tt.bindErr}
			b.Owners = fakeOwners{err: tt.owners}
			lot := edoLot(t)
			tt.lot(&lot)
			if _, err := b.Add(t.Context(), "https://ui.example.com", tt.session, bondsAccount, &lot, app.Confirmed{}); !errors.Is(err, tt.wantErr) {
				t.Errorf("Add error = %v, want %v", err, tt.wantErr)
			}
			if l.calls != 0 || stores.calls != 0 {
				t.Errorf("a refused lot reached the ledger %d times and the stores %d times; want neither", l.calls, stores.calls)
			}
		})
	}
}

// with returns r changed by change.
func with(r *refusal, change func(r *refusal)) *refusal {
	change(r)
	return r
}

// fakeTransactions are an account's current transactions.
// syncDuringDelete is a connector that, while a bond lot deletion calls it,
// tries a sync's claim on its instance, as a sync starting then would.
type syncDuringDelete struct {
	*fakeCaller

	claims   *memStore
	claimErr error
}

func (s *syncDuringDelete) ImportBondLots(ctx context.Context, instance string, id ingest.BatchID, e *ingest.BondLotEntries) (app.Delivery, error) {
	_, s.claimErr = s.claims.ClaimSync(ctx, instance, t0().Add(time.Minute), t0().Add(time.Hour))
	return s.fakeCaller.ImportBondLots(ctx, instance, id, e)
}

// TestBondLotsDeleteHoldsTheSyncClaim checks that a bond lot deletion holds
// its instance's sync claim while it runs and releases it after, and that
// it is refused while a sync holds it, so no sync that read the lot books
// its coupons after the deletion (D-154).
func TestBondLotsDeleteHoldsTheSyncClaim(t *testing.T) {
	t.Parallel()
	inner := &fakeCaller{delivery: bondDelivery(t, bondsAccount)}
	claims := newMemStore()
	caller := &syncDuringDelete{fakeCaller: inner, claims: claims}
	b := bondLots(t, inner, &fakeLedger{summary: ingest.ImportSummary{NewVersions: 2}}, &fakeStores{}, []string{"bonds-main"})
	b.Connectors.Caller = caller
	b.Claims, b.Now = claims, t0
	lot := edoLot(t)

	if _, err := claims.ClaimSync(t.Context(), "bonds-main", t0(), t0().Add(time.Minute)); err != nil {
		t.Fatalf("a sync's claim: %v", err)
	}
	if _, err := b.Delete(t.Context(), "https://ui.example.com", "owner", bondsAccount, lot.Key()); !errors.Is(err, app.ErrLotSyncing) {
		t.Errorf("Delete while a sync runs = %v, want ErrLotSyncing", err)
	}
	if inner.instance != "" {
		t.Errorf("Delete while a sync runs called %s", inner.instance)
	}
	if err := claims.ReleaseSync(t.Context(), "bonds-main", t0().Add(time.Minute)); err != nil {
		t.Fatalf("ReleaseSync: %v", err)
	}

	if _, err := b.Delete(t.Context(), "https://ui.example.com", "owner", bondsAccount, lot.Key()); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !errors.Is(caller.claimErr, app.ErrSyncRunning) {
		t.Errorf("a sync claiming the instance during the deletion got %v, want ErrSyncRunning", caller.claimErr)
	}
	if _, err := claims.ClaimSync(t.Context(), "bonds-main", t0().Add(time.Minute), t0().Add(time.Hour)); err != nil {
		t.Errorf("a sync's claim after the deletion: %v, want the claim released", err)
	}
}

type fakeTransactions []ledger.Transaction

func (f fakeTransactions) CurrentTransactions(context.Context, ledger.AccountID) ([]ledger.Transaction, error) {
	return f, nil
}

func TestBondLotsDelete(t *testing.T) {
	t.Parallel()
	caller := &fakeCaller{delivery: bondDelivery(t, bondsAccount)}
	l := &fakeLedger{summary: ingest.ImportSummary{NewVersions: 2}}
	b := bondLots(t, caller, l, &fakeStores{}, []string{"bonds-main"})
	lot := edoLot(t)
	coupon := ledger.Transaction{
		Key:     ledger.TransactionKey{Source: "plugin:bonds-main:treasury-bonds:" + string(bondsAccount), ExternalID: "lot:EDO0536:2026-05-04:redemption"},
		Account: bondsAccount, Date: lot.Purchased, Kind: ledger.KindRedemption,
	}
	other := coupon
	other.Key.Source = "manual"
	b.Booked = fakeTransactions{coupon, other}
	got, err := b.Delete(t.Context(), "https://ui.example.com", "owner", bondsAccount, lot.Key())
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if got.ID != "b-1" || got.Source != app.SourceEntry || got.Imported.NewVersions != 2 {
		t.Errorf("Delete batch = %+v, want b-1 from the owner's entry with the new versions", got)
	}
	// D-98: an account not seeded with opening lots has no go-live to send. D-154: what the instance booked there
	// goes with the deleted lot, keyed as the connector keyed it.
	want := ingest.BondLotEntries{
		Account: bondsAccount, Deleted: []ingest.BondLotKey{lot.Key()},
		Booked: []ledger.TransactionHeader{{
			Key:     ledger.TransactionKey{Source: "treasury-bonds:" + string(bondsAccount), ExternalID: "lot:EDO0536:2026-05-04:redemption"},
			Account: bondsAccount, Date: lot.Purchased,
		}},
	}
	if diff := cmp.Diff(want, caller.entries, cmpopts.EquateEmpty()); diff != "" || caller.instance != "bonds-main" {
		t.Errorf("handed to %s (-want +got):\n%s", caller.instance, diff)
	}
	if l.openingLots != 1 {
		t.Errorf("opening-lot imports = %d, want the deletion imported once", l.openingLots)
	}

	if _, err := b.Delete(t.Context(), "https://ui.example.com", "nobody", bondsAccount, lot.Key()); !errors.Is(err, app.ErrNoSession) {
		t.Errorf("Delete without a session: %v, want ErrNoSession", err)
	}
	if _, err := b.Delete(t.Context(), "https://ui.example.com", "owner", bondsAccount, ingest.BondLotKey{Series: lot.Series()}); !errors.Is(err, ingest.ErrInvalidBondLot) {
		t.Errorf("Delete without a date: %v, want ErrInvalidBondLot", err)
	}
}

// twoLots is a list of two synthetic lots, the first edoLot's.
const twoLots = "EDO0536 40 2026-05-04\nEDO0636 10 2026-06-01"

// TestBondLotsAddLines checks that a list goes to the connector as one batch
// (D-315), recorded once, and that nothing goes with any line wrong.
func TestBondLotsAddLines(t *testing.T) {
	t.Parallel()
	const origin = "https://ui.example.com"
	caller := &fakeCaller{delivery: bondDelivery(t, bondsAccount)}
	b := bondLots(t, caller, &fakeLedger{summary: ingest.ImportSummary{New: 2}}, &fakeStores{}, []string{"bonds-main"})
	if _, _, err := b.AddLines(t.Context(), origin, "owner", bondsAccount, twoLots+"\nEDO0536 1", nil); !errors.Is(err, ingest.ErrBondLotLines) || caller.id != "" {
		t.Errorf("a list with a wrong line = %v, handed over as %q; want ErrBondLotLines and nothing handed over", err, caller.id)
	}
	batch, lines, err := b.AddLines(t.Context(), origin, "owner", bondsAccount, twoLots+" exchange", nil)
	if err != nil || batch.ID != "b-1" || len(lines) != 2 {
		t.Fatalf("AddLines = %+v, %v, %v; want both lots as b-1", batch, lines, err)
	}
	second := caller.lots[1]
	if diff := cmp.Diff([]ingest.BondLot{lines[0].Lot, lines[1].Lot}, caller.lots) + cmp.Diff([]any{"EDO0636", ingest.PurchaseExchange}, []any{second.Series().String(), second.Purchase}); diff != "" {
		t.Errorf("handed over (-want +got):\n%s", diff)
	}
	if n := len(recorder(t, b).batches); n != 1 {
		t.Errorf("recorded %d batches, want one", n)
	}
}

// TestBondLotsReplaceOnlyConfirmed checks that a list and a single lot that
// would replace an entered one are refused until the owner confirms it, that
// reading the list says so, and that the same lot again needs no confirmation.
func TestBondLotsReplaceOnlyConfirmed(t *testing.T) {
	t.Parallel()
	const origin = "https://ui.example.com"
	delivery := bondDelivery(t, bondsAccount)
	other := edoLot(t)
	other.Quantity = kernel.NewQuantity(kernel.NewDecimal(10, 0))
	same := edoLot(t)
	tests := []struct {
		name  string
		text  string
		lot   *ingest.BondLot
		names []string
	}{
		{"another number of bonds", "EDO0636 10 2026-06-01\nEDO0536 10 2026-05-04", &other, []string{"lot EDO0536 2026-05-04 40 4000 PLN"}},
		{"the same lot", twoLots, &same, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			replaces := tt.names != nil
			caller := &fakeCaller{delivery: delivery}
			b := bondLots(t, caller, &fakeLedger{}, &fakeStores{}, []string{"bonds-main"})
			b.Booked = fakeTransactions(delivery.Mapping.Transactions)
			checkHeldLine(t, b, tt.text, replaces)
			if caller.id != "" {
				t.Fatalf("reading a list handed it over as %q", caller.id)
			}
			// The account's lot had other bonds when the owner was asked.
			before := []string{"lot EDO0536 2026-05-04 39 3900 PLN"}
			_, _, errLines := b.AddLines(t.Context(), origin, "owner", bondsAccount, tt.text, before)
			_, errLot := b.Add(t.Context(), origin, "owner", bondsAccount, tt.lot, app.Confirmed{Replaces: before})
			if errors.Is(errLines, ingest.ErrBondLotEntered) != replaces || errors.Is(errLot, ingest.ErrBondLotEntered) != replaces || (caller.id == "") != replaces {
				t.Errorf("without the confirmation: %v and %v, handed over as %q", errLines, errLot, caller.id)
			}
			names := asked(t, b, tt.text)
			if diff := cmp.Diff(tt.names, names); diff != "" {
				t.Errorf("reading the list names as replaced (-want +got):\n%s", diff)
			}
			_, _, errLines = b.AddLines(t.Context(), origin, "owner", bondsAccount, tt.text, names)
			_, errLot = b.Add(t.Context(), origin, "owner", bondsAccount, tt.lot, app.Confirmed{Replaces: names})
			if err := errors.Join(errLines, errLot); err != nil {
				t.Errorf("with the confirmation: %v", err)
			}
		})
	}
}

// fakeTerms are the bond series' terms the core has.
type fakeTerms map[ledger.ISIN]pl.Terms

func (f fakeTerms) AllBondTerms(context.Context) (map[ledger.ISIN]pl.Terms, error) { return f, nil }

// replacedMargin says what the terms ownTermsLots delivers replace.
const replacedMargin = "You entered the terms of EDO0536 yourself. Adding a lot of it replaces them with the published ones: the margin 2% becomes 1%."

// ownTermsLots returns BondLots whose owner entered the terms of edoLot's
// series, and what its connector delivers for edoLot: the published ones, with
// another margin.
func ownTermsLots(t *testing.T) (*app.BondLots, app.Delivery) {
	t.Helper()
	delivery := bondDelivery(t, bondsAccount)
	yours := delivery.BondTerms[0]
	published := yours
	published.Terms.Attribution, published.Terms.FeeSource = &pl.Attribution{}, pl.FeeFromTable
	published.Terms.Margin = kernel.NewDecimal(1, -2)
	delivery.BondTerms = []ingest.BondTerms{published}
	b := bondLots(t, &fakeCaller{delivery: delivery}, &fakeLedger{}, &fakeStores{}, []string{"bonds-main"})
	b.Terms = fakeTerms{yours.Instrument.ISIN: yours.Terms}
	return b, delivery
}

// TestBondLotsReplaceTermsOnlyConfirmed checks that a lot that leaves its terms
// to the connector is refused, alone and on a list, when the published ones
// differ from those the owner entered, until the owner confirms it, and that
// reading the list says so.
func TestBondLotsReplaceTermsOnlyConfirmed(t *testing.T) {
	t.Parallel()
	const origin = "https://ui.example.com"
	b, _ := ownTermsLots(t)
	list, err := b.ReadLines(t.Context(), origin, "owner", bondsAccount, twoLots)
	if err != nil || len(list.Terms) != 1 || string(list.Terms[0].Text()) != replacedMargin {
		t.Fatalf("ReadLines = %+v, %v; want %q", list, err, replacedMargin)
	}
	lot := edoLot(t)
	lot.PublishedRates, lot.ReviewedFee = true, true
	recorded := func() int { return len(recorder(t, b).batches) }
	_, _, errLines := b.AddLines(t.Context(), origin, "owner", bondsAccount, twoLots, []string{"lot EDO0536 2026-05-04 40 4000 PLN"})
	_, errLot := b.Add(t.Context(), origin, "owner", bondsAccount, &lot, app.Confirmed{})
	if !errors.Is(errLines, ingest.ErrBondTermsEntered) || !errors.Is(errLot, ingest.ErrBondTermsEntered) || recorded() != 0 {
		t.Errorf("without the confirmation: %v and %v, %d batches", errLines, errLot, recorded())
	}
	if want, got := replacedMargin+" Nothing was added yet. Confirm it, or enter your terms with the lot.", string(kernel.PublicTextOf(errLot)); got != want {
		t.Errorf("the refusal reads %q, want %q", got, want)
	}

	_, _, errLines = b.AddLines(t.Context(), origin, "owner", bondsAccount, twoLots, list.Replaces)
	_, errLot = b.Add(t.Context(), origin, "owner", bondsAccount, &lot, app.Confirmed{Replaces: list.Replaces})
	if err := errors.Join(errLines, errLot); err != nil || recorded() != 2 {
		t.Errorf("with the confirmation: %v, %d batches", err, recorded())
	}
}

// TestBondLotReplacesLotAndTerms checks that a lot that changes an entered one
// and the terms the owner entered is refused with both named.
func TestBondLotReplacesLotAndTerms(t *testing.T) {
	t.Parallel()
	b, delivery := ownTermsLots(t)
	b.Booked = fakeTransactions(delivery.Mapping.Transactions)
	lot := edoLot(t)
	lot.Quantity, lot.PublishedRates, lot.ReviewedFee = kernel.NewQuantity(kernel.NewDecimal(1, 0)), true, true
	_, err := b.Add(t.Context(), "https://ui.example.com", "owner", bondsAccount, &lot, app.Confirmed{Replaces: []string{"lot EDO0536 2026-05-04 40 4000 PLN"}})
	text := string(kernel.PublicTextOf(err))
	if !errors.Is(err, ingest.ErrBondLotEntered) || !errors.Is(err, ingest.ErrBondTermsEntered) ||
		!strings.Contains(text, "The account already has a lot of EDO0536") || !strings.Contains(text, replacedMargin) {
		t.Errorf("Add = %v, reads %q; want both named", err, text)
	}
	refused, ok := errors.AsType[*ingest.ReplacesError](err)
	if !ok || len(refused.Replaces) != 2 {
		t.Fatalf("Add = %v; want the lot and the terms named as replaced", err)
	}
	if _, err = b.Add(t.Context(), "https://ui.example.com", "owner", bondsAccount, &lot, app.Confirmed{Replaces: refused.Replaces}); err != nil {
		t.Errorf("Add with both confirmed: %v", err)
	}
}

// asked returns what reading text names as replaced.
func asked(t *testing.T, b *app.BondLots, text string) []string {
	t.Helper()
	list, err := b.ReadLines(t.Context(), "https://ui.example.com", "owner", bondsAccount, text)
	if err != nil {
		t.Fatalf("ReadLines: %v", err)
	}
	return list.Replaces
}

var errNoLock = errors.New("the database is down")

// lateEntry is another entry of lots that ends while this one waits for the
// lock: from then on the account has booked.
type lateEntry struct {
	b      *app.BondLots
	booked fakeTransactions
	err    error
}

func (l *lateEntry) LockLotEntries(context.Context) error {
	l.b.Booked = l.booked
	return l.err
}

// TestBondLotsReplaceNothingEnteredMeanwhile checks that a lot entered after the
// owner saw the list, or while the connector was asked, isn't replaced unasked:
// what is replaced is decided under the lock, and nothing is booked.
func TestBondLotsReplaceNothingEnteredMeanwhile(t *testing.T) {
	t.Parallel()
	const origin, text = "https://ui.example.com", "EDO0536 10 2026-05-04"
	delivery := bondDelivery(t, bondsAccount)
	b := bondLots(t, &fakeCaller{delivery: delivery}, &fakeLedger{}, &fakeStores{}, []string{"bonds-main"})
	b.Booked = fakeTransactions(nil)
	late := &lateEntry{b: b, booked: delivery.Mapping.Transactions}
	b.Entries = late
	confirmed := asked(t, b, text)
	_, _, errLines := b.AddLines(t.Context(), origin, "owner", bondsAccount, text, confirmed)
	b.Booked = fakeTransactions(nil)
	lot := edoLot(t)
	lot.Quantity = kernel.NewQuantity(kernel.NewDecimal(10, 0))
	_, errLot := b.Add(t.Context(), origin, "owner", bondsAccount, &lot, app.Confirmed{})
	if n := len(recorder(t, b).batches); !errors.Is(errLines, ingest.ErrBondLotEntered) || !errors.Is(errLot, ingest.ErrBondLotEntered) || n != 0 {
		t.Errorf("a lot entered meanwhile: %v and %v, %d batches; want both refused", errLines, errLot, n)
	}
	late.err = errNoLock
	if _, err := b.Add(t.Context(), origin, "owner", bondsAccount, &lot, app.Confirmed{Everything: true}); !errors.Is(err, late.err) || len(recorder(t, b).batches) != 0 {
		t.Errorf("without the lock: %v, want nothing booked", err)
	}
}

// recorder returns the batch history of b.
func recorder(t *testing.T, b *app.BondLots) *fakeRecorder {
	t.Helper()
	rec, ok := b.Batches.(*fakeRecorder)
	if !ok {
		t.Fatalf("Batches is %T", b.Batches)
	}
	return rec
}

// checkHeldLine checks that reading text names the entered EDO0536 lot at its
// line alone, and says whether booking the line replaces it.
func checkHeldLine(t *testing.T, b *app.BondLots, text string, replaces bool) {
	t.Helper()
	list, err := b.ReadLines(t.Context(), "https://ui.example.com", "owner", bondsAccount, text)
	if err != nil {
		t.Fatalf("ReadLines: %v", err)
	}
	lines := list.Lines
	for i := range lines {
		held := lines[i].Lot.Series().String() == "EDO0536"
		if (lines[i].Entered != nil) != held || lines[i].Changes != (held && replaces) {
			t.Errorf("line %d: entered %v, replaces %t", lines[i].Number, lines[i].Entered, lines[i].Changes)
		}
	}
}
