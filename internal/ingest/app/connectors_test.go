package app_test

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
)

var (
	errCaller = errors.New("connector unreachable")
	errStore  = errors.New("store failed")
)

// fakeCaller delivers its delivery or fails, and records what it was asked.
type fakeCaller struct {
	delivery  app.Delivery
	err       error
	instance  string
	id        ingest.BatchID
	mode      ingest.Mode
	watermark string
	scope     ingest.MarketDataScope
	held      []ingest.HeldAccount
	terms     []ingest.BondTerms
	// provisional is what the last sync named as provisional (D-214).
	provisional []ledger.Instrument
	file        string
	media       string
	cash        *kernel.Money
	lots        []ingest.BondLot
	entries     ingest.BondLotEntries
}

func (f *fakeCaller) Sync(_ context.Context, instance string, call *app.SyncCall) (app.Delivery, error) {
	f.instance, f.id, f.mode, f.watermark, f.scope = instance, call.ID, call.Mode, call.Watermark, call.Scope
	f.held, f.terms, f.provisional = call.Held, call.BondTerms, call.Provisional
	return f.delivery, f.err
}

func (f *fakeCaller) ImportFile(_ context.Context, instance string, id ingest.BatchID, mode ingest.Mode, file app.NamedFile) (app.Delivery, error) {
	f.instance, f.id, f.mode = instance, id, mode
	b, err := io.ReadAll(file.Contents)
	if err != nil {
		return app.Delivery{}, errors.Join(errCaller, err)
	}
	f.file, f.media, f.cash = file.Name+":"+string(b), file.MediaType, file.OpeningCash
	return f.delivery, f.err
}

func (f *fakeCaller) ImportBondLots(_ context.Context, instance string, id ingest.BatchID, e *ingest.BondLotEntries) (app.Delivery, error) {
	f.instance, f.id, f.lots, f.entries = instance, id, e.Lots, *e
	return f.delivery, f.err
}

// fakeStores records what each valuation input store was given.
type fakeStores struct {
	err   error
	calls int
	// unchanged makes the price, FX rate, index and bond terms stores answer that nothing
	// they were given differed from what they held.
	unchanged bool
	// counts sets, by kind ("prices", "fx_rates", "index_readings",
	// "index_levels", "bond_terms"), how many of the values given the store
	// answers were new or different, in place of unchanged's all or none.
	counts   map[string]int
	prices   []valuation.Price
	rates    []valuation.FXRate
	readings []ingest.IndexReading
	levels   []valuation.IndexLevel
	terms    []ingest.BondTerms
	checks   []valuation.CrossCheckPrice
	sources  []valuation.Source
}

// StoreSources records the sources without counting a call, so the other
// tests count only the stores of values.
func (f *fakeStores) StoreSources(_ context.Context, _ ingest.BatchID, sources []valuation.Source) error {
	f.sources = sources
	return f.err
}

func (f *fakeStores) StoreCrossCheckPrices(_ context.Context, _ ingest.BatchID, prices []valuation.CrossCheckPrice) error {
	f.calls++
	f.checks = prices
	return f.err
}

func (f *fakeStores) StoreBondTerms(_ context.Context, _ ingest.BatchID, terms []ingest.BondTerms) (int, error) {
	f.calls++
	f.terms = terms
	return f.counted("bond_terms", len(terms)), f.err
}

func (f *fakeStores) StorePrices(_ context.Context, _ ingest.BatchID, prices []valuation.Price) (int, error) {
	f.calls++
	f.prices = prices
	return f.counted("prices", len(prices)), f.err
}

func (f *fakeStores) StoreFXRates(_ context.Context, _ ingest.BatchID, rates []valuation.FXRate) (int, error) {
	f.calls++
	f.rates = rates
	return f.counted("fx_rates", len(rates)), f.err
}

func (f *fakeStores) StoreIndexReadings(_ context.Context, _ ingest.BatchID, readings []ingest.IndexReading) (int, error) {
	f.calls++
	f.readings = readings
	return f.counted("index_readings", len(readings)), f.err
}

func (f *fakeStores) StoreIndexLevels(_ context.Context, _ ingest.BatchID, levels []valuation.IndexLevel) (int, error) {
	f.calls++
	f.levels = levels
	return f.counted("index_levels", len(levels)), f.err
}

// counted is how many of n stored values of kind the fake counts as new or
// changed: what counts says, else changed's.
func (f *fakeStores) counted(kind string, n int) int {
	if c, ok := f.counts[kind]; ok {
		return c
	}
	return f.changed(n)
}

// changed is how many of n stored values the fake counts as new or changed:
// all of them, unless unchanged says they were stored before.
func (f *fakeStores) changed(n int) int {
	if f.unchanged {
		return 0
	}
	return n
}

// delivery returns a synthetic delivery from xtb: mapping(t) plus one price,
// FX rate, index reading and index level, each with a source the core must
// overwrite.
func delivery(t *testing.T) app.Delivery {
	t.Helper()
	day := march2(t)
	usd := mustCurrency(t, "USD")
	cpi, err := kernel.NewDate(2026, time.February, 1)
	if err != nil {
		t.Fatalf("NewDate: %v", err)
	}
	return app.Delivery{
		Institution: "xtb", Mapping: mapping(t), Watermark: "w-2",
		Prices:        []valuation.Price{{Instrument: "PLTEST000010/TST", Date: day, Close: kernel.NewMoney(kernel.NewDecimal(1234, -2), usd), Source: "spoofed"}},
		FXRates:       []valuation.FXRate{{Currency: usd, Date: day, Rate: kernel.NewDecimal(39876, -4), Source: "spoofed"}},
		IndexReadings: []ingest.IndexReading{{Index: ingest.IndexCPI, Date: cpi, Value: kernel.NewDecimal(49, -3), Source: "spoofed"}},
		IndexLevels:   []valuation.IndexLevel{{Index: "FAKE20", Date: day, Level: kernel.NewDecimal(152260, -2), Source: "spoofed"}},
	}
}

// fakeBindings binds every instance to its accounts, or fails with err.
// Syncs of several instances look up their bindings at once.
type fakeBindings struct {
	accounts []ledger.AccountID
	err      error
	mu       sync.Mutex
	calls    int
}

func (f *fakeBindings) BoundAccounts(context.Context, string) ([]ledger.AccountID, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	return f.accounts, f.err
}

// connectors returns Connectors over the fakes, with the instance bound to
// acc-1, the account of mapping(t), and allowed to deliver bond terms,
// index levels (D-179) and index readings (D-186).
func connectors(t *testing.T, caller app.ConnectorCaller, l app.LedgerImporter, stores *fakeStores) *app.Connectors {
	t.Helper()
	day := march2(t)
	return &app.Connectors{
		Caller: caller, Ledger: l, Prices: stores, FXRates: stores, Indices: stores, Levels: stores, Terms: stores,
		CrossChecks: stores, Sources: stores, Bindings: &fakeBindings{accounts: []ledger.AccountID{"acc-1"}},
		Declarations: fakeDeclarations{deliveries: true}, Today: func() kernel.Date { return day },
	}
}

func TestConnectorsSync(t *testing.T) {
	t.Parallel()
	caller := &fakeCaller{delivery: delivery(t)}
	l := &fakeLedger{summary: ingest.ImportSummary{New: 1}}
	stores := &fakeStores{}
	got, err := connectors(t, caller, l, stores).Sync(t.Context(), "xtb-main", &app.SyncCall{ID: "b-1", Mode: ingest.ModeTransactions, Watermark: "w-1"})
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	want := app.SyncResult{Watermark: "w-2", Batch: ingest.Batch{
		ID: "b-1", Institution: "xtb", Source: app.SourceSync, Mode: ingest.ModeTransactions, Started: march2(t),
		Transactions: 1, Assertions: 1, Imported: ingest.ImportSummary{New: 1}, Accounts: []ledger.AccountID{"acc-1"},
		PerAccount: []ingest.AccountCounts{{Account: "acc-1", Transactions: 1}},
		Problems:   []ingest.Problem{ingest.Unsupported("row 2", "broker interest")}, Prices: 2,
	}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Sync (-want +got):\n%s", diff)
	}
	if caller.instance != "xtb-main" || caller.id != "b-1" || caller.mode != ingest.ModeTransactions || caller.watermark != "w-1" {
		t.Errorf("caller asked %+v", caller)
	}
	wantTxs := mapping(t).Transactions
	wantTxs[0].Key.Source = "plugin:xtb-main:test"
	if diff := cmp.Diff(wantTxs, l.txs); diff != "" {
		t.Errorf("imported transactions (-want +got):\n%s", diff)
	}
	d := delivery(t)
	d.Prices[0].Source, d.FXRates[0].Source, d.IndexReadings[0].Source, d.IndexLevels[0].Source = "xtb-main", "xtb-main", "xtb-main", "xtb-main"
	if diff := cmp.Diff([]any{d.Prices, d.FXRates, d.IndexReadings, d.IndexLevels}, []any{stores.prices, stores.rates, stores.readings, stores.levels}); diff != "" {
		t.Errorf("stored inputs (-want +got):\n%s", diff)
	}
	wantSources := []valuation.Source{
		{Kind: valuation.KindPrices, Name: "xtb-main", Institution: "xtb"},
		{Kind: valuation.KindFXRates, Name: "xtb-main", Institution: "xtb"},
		{Kind: valuation.KindIndexReadings, Name: "xtb-main", Institution: "xtb"},
	}
	if diff := cmp.Diff(wantSources, stores.sources); diff != "" {
		t.Errorf("recorded sources (-want +got):\n%s", diff)
	}
}

// fakeSyncAudit runs a sync's writes as the real auditor does, in order, and
// keeps what it reports.
type fakeSyncAudit struct {
	calls   int
	changes []app.SyncChange
}

func (f *fakeSyncAudit) AuditedSync(ctx context.Context, _ string, write func(context.Context) (app.SyncChange, error)) error {
	f.calls++
	c, err := write(ctx)
	f.changes = append(f.changes, c)
	return err
}

// TestConnectorsSyncReportsOnlyWhatChangedState checks what a sync hands the
// auditor (D-198, D-211): the transaction versions the ledger stored, and the
// prices, FX rates, index readings, index levels and bond terms that were new
// or different, one count for each kind of market data a sync writes, with the
// accounts the transactions were stored in; a sync that re-sends what is stored
// reports an empty change, so the auditor writes no entry, and one that brings
// only one kind of market data new reports that kind alone.
func TestConnectorsSyncReportsOnlyWhatChangedState(t *testing.T) {
	t.Parallel()
	same := ingest.ImportSummary{Unchanged: 5, Accounts: []ingest.AccountCounts{{Account: "acc-1", Unchanged: 5}}}
	base := app.SyncChange{Instance: "xtb-main", Batch: "b-1"}
	only := func(kind string, n int) fakeStores {
		return fakeStores{unchanged: true, counts: map[string]int{kind: n}}
	}
	tests := []struct {
		name    string
		summary ingest.ImportSummary
		stores  fakeStores
		want    app.SyncChange
	}{
		{
			name:    "everything is new",
			summary: ingest.ImportSummary{New: 2, NewVersions: 1, Accounts: []ingest.AccountCounts{{Account: "acc-1", New: 2, NewVersions: 1}, {Account: "acc-2", Unchanged: 4}}},
			want: app.SyncChange{
				Instance: "xtb-main", Batch: "b-1", Transactions: 3, Prices: 1, FXRates: 1, IndexReadings: 1, IndexLevels: 1, BondTerms: 1,
				Accounts: []ledger.AccountID{"acc-1"},
			},
		},
		{name: "the same again", summary: same, stores: fakeStores{unchanged: true}, want: base},
		{
			name: "only the transactions are new", summary: ingest.ImportSummary{New: 1, Accounts: []ingest.AccountCounts{{Account: "acc-1", New: 1}}},
			stores: fakeStores{unchanged: true},
			want:   app.SyncChange{Instance: "xtb-main", Batch: "b-1", Transactions: 1, Accounts: []ledger.AccountID{"acc-1"}},
		},
		{name: "only a price is new", summary: same, stores: only("prices", 1), want: app.SyncChange{Instance: "xtb-main", Batch: "b-1", Prices: 1}},
		{name: "only an FX rate is new", summary: same, stores: only("fx_rates", 1), want: app.SyncChange{Instance: "xtb-main", Batch: "b-1", FXRates: 1}},
		{name: "only an index level is new", summary: same, stores: only("index_levels", 1), want: app.SyncChange{Instance: "xtb-main", Batch: "b-1", IndexLevels: 1}},
		{name: "only an index reading is new", summary: same, stores: only("index_readings", 1), want: app.SyncChange{Instance: "xtb-main", Batch: "b-1", IndexReadings: 1}},
		{name: "only bond terms are new", summary: same, stores: only("bond_terms", 1), want: app.SyncChange{Instance: "xtb-main", Batch: "b-1", BondTerms: 1}},
		{
			name: "some of the rates and levels are new", summary: same,
			stores: fakeStores{unchanged: true, counts: map[string]int{"fx_rates": 3, "index_levels": 2}},
			want:   app.SyncChange{Instance: "xtb-main", Batch: "b-1", FXRates: 3, IndexLevels: 2},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := syncChangeOf(t, &tt.summary, &tt.stores)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("the change (-want +got):\n%s", diff)
			}
			wantEmpty := tt.want.Transactions+tt.want.Prices+tt.want.FXRates+tt.want.IndexReadings+tt.want.IndexLevels+tt.want.BondTerms == 0
			if got.Empty() != wantEmpty {
				t.Errorf("Empty = %v, want %v", got.Empty(), wantEmpty)
			}
		})
	}
}

// syncChangeOf runs a sync of a delivery with a price, an FX rate, an index
// reading, an index level and bond terms, whose import was summary and whose
// stores answer as stores says, and returns the one change the auditor was
// handed.
func syncChangeOf(t *testing.T, summary *ingest.ImportSummary, stores *fakeStores) app.SyncChange {
	t.Helper()
	d := delivery(t)
	d.BondTerms = []ingest.BondTerms{{}}
	audit := &fakeSyncAudit{}
	c := connectors(t, &fakeCaller{delivery: d}, &fakeLedger{summary: *summary}, stores)
	c.Audit = audit
	if _, err := c.Sync(t.Context(), "xtb-main", &app.SyncCall{ID: "b-1", Mode: ingest.ModeTransactions, Watermark: "w-1"}); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if audit.calls != 1 || len(audit.changes) != 1 {
		t.Fatalf("the auditor was asked %d times, want once", audit.calls)
	}
	return audit.changes[0]
}

// TestConnectorsUploadIsNotAuditedAsASync checks that only a sync is handed to
// the auditor: the owner's upload has its own entry.
func TestConnectorsUploadIsNotAuditedAsASync(t *testing.T) {
	t.Parallel()
	audit := &fakeSyncAudit{}
	c := connectors(t, &fakeCaller{delivery: delivery(t)}, &fakeLedger{summary: ingest.ImportSummary{New: 1}}, &fakeStores{})
	c.Audit = audit
	file := app.NamedFile{Name: "s.csv", Contents: strings.NewReader("x")}
	if _, err := c.ImportFile(t.Context(), "xtb-main", "b-2", ingest.ModeTransactions, file, nil); err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	if audit.calls != 0 {
		t.Errorf("the auditor was asked %d times for an upload, want none", audit.calls)
	}
}

// fakeDeclarations answers each instance's manifest declarations, or fails
// with err. An instance whose entry declares no institution declares those
// the test deliveries name (testInstitutions), unless noInstitutions is set.
// With deliveries, every instance may also deliver bond terms, index
// levels (D-179) and index readings (D-186).
type fakeDeclarations struct {
	byInstance     map[string]ingest.Declarations
	noInstitutions bool
	deliveries     bool
	err            error
}

func (f fakeDeclarations) Declarations(_ context.Context, instance string) (ingest.Declarations, error) {
	d := f.byInstance[instance]
	d.BondTerms, d.IndexLevels = d.BondTerms || f.deliveries, d.IndexLevels || f.deliveries
	d.IndexReadings = d.IndexReadings || f.deliveries
	if d.Institutions == nil && !f.noInstitutions {
		d.Institutions = testInstitutions()
	}
	return d, f.err
}

// testInstitutions are the institutions the tests' deliveries name.
func testInstitutions() []ingest.InstitutionID {
	return []ingest.InstitutionID{"xtb", "ibkr", "pl-treasury-bonds", "eodhd", "nbp"}
}

// crossCheckDelivery is a delivery of one cross-check price, a spoofed
// source on it, and nothing else of market data.
func crossCheckDelivery(t *testing.T) (app.Delivery, valuation.CrossCheckPrice) {
	t.Helper()
	d := delivery(t)
	d.Prices, d.FXRates, d.IndexReadings, d.IndexLevels = nil, nil, nil, nil
	mark := valuation.CrossCheckPrice{
		Instrument: "PLTEST000010/TST", Date: march2(t), Close: kernel.NewMoney(kernel.NewDecimal(1235, -2), mustCurrency(t, "EUR")), Source: "spoofed",
	}
	d.CrossCheckPrices = []valuation.CrossCheckPrice{mark}
	return d, mark
}

// TestConnectorsCrossCheckPrices checks that the cross-check prices of an
// instance whose manifest declares them are stored apart from its prices,
// with the instance as their source, and that a delivery with some fails
// without a store for them.
func TestConnectorsCrossCheckPrices(t *testing.T) {
	t.Parallel()
	d, mark := crossCheckDelivery(t)
	declared := fakeDeclarations{byInstance: map[string]ingest.Declarations{"ibkr-main": {CrossCheckPrices: true}}}
	stores := &fakeStores{}
	c := connectors(t, &fakeCaller{delivery: d}, &fakeLedger{}, stores)
	c.Declarations = declared
	if _, err := c.Sync(t.Context(), "ibkr-main", &app.SyncCall{ID: "b-1", Mode: ingest.ModeTransactions}); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	mark.Source = "ibkr-main"
	if diff := cmp.Diff([]valuation.CrossCheckPrice{mark}, stores.checks); diff != "" {
		t.Errorf("stored cross-check prices (-want +got):\n%s", diff)
	}
	if len(stores.prices) != 0 || stores.calls != 1 {
		t.Errorf("stores got prices %v in %d calls; want only the cross-check prices", stores.prices, stores.calls)
	}

	c = connectors(t, &fakeCaller{delivery: d}, &fakeLedger{}, &fakeStores{})
	c.CrossChecks, c.Declarations = nil, declared
	_, err := c.Sync(t.Context(), "ibkr-main", &app.SyncCall{ID: "b-2", Mode: ingest.ModeTransactions})
	if diff := cmp.Diff(app.ErrNoCrossCheckStore, err, cmpopts.EquateErrors()); diff != "" {
		t.Errorf("Sync without a cross-check store error (-want +got):\n%s", diff)
	}
}

// TestConnectorsUndeclaredCrossCheckPrices checks that the cross-check
// prices of an instance whose manifest doesn't declare them are not stored
// and become one ingest problem while the rest is imported (D-112), and
// that a failure to read the declarations fails the batch.
func TestConnectorsUndeclaredCrossCheckPrices(t *testing.T) {
	t.Parallel()
	d, _ := crossCheckDelivery(t)
	for _, decl := range []app.ConnectorDeclarations{fakeDeclarations{}, fakeDeclarations{byInstance: map[string]ingest.Declarations{"ibkr-main": {StatementFiles: true}}}} {
		stores := &fakeStores{}
		c := connectors(t, &fakeCaller{delivery: d}, &fakeLedger{}, stores)
		c.Declarations = decl
		got, err := c.Sync(t.Context(), "ibkr-main", &app.SyncCall{ID: "b-1", Mode: ingest.ModeTransactions})
		if err != nil {
			t.Fatalf("Sync: %v", err)
		}
		if len(stores.checks) != 0 || !slices.Contains(got.Batch.Problems, ingest.UndeclaredCrossCheckPrices(1)) || got.Batch.Transactions != len(d.Mapping.Transactions) {
			t.Errorf("an undeclared delivery stored %v with problems %v; want none stored, one problem, the transactions imported", stores.checks, got.Batch.Problems)
		}
	}
	c := connectors(t, &fakeCaller{delivery: d}, &fakeLedger{}, &fakeStores{})
	c.Declarations = fakeDeclarations{err: errStore}
	if _, err := c.Sync(t.Context(), "ibkr-main", &app.SyncCall{ID: "b-2", Mode: ingest.ModeTransactions}); !errors.Is(err, errStore) {
		t.Errorf("Sync with the declarations failing = %v, want %v", err, errStore)
	}
}

// TestConnectorsUndeclaredInstitution checks that a delivery naming an
// institution its connector's manifest doesn't declare is refused whole,
// with nothing imported or stored and no market-data source recorded, so a
// connector can't book or rank as another institution (D-182); and that
// without declarations every delivery is refused.
func TestConnectorsUndeclaredInstitution(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		declared app.ConnectorDeclarations
	}{
		{name: "another institution declared", declared: fakeDeclarations{byInstance: map[string]ingest.Declarations{
			"aaa": {Institutions: []ingest.InstitutionID{"aaa-broker"}},
		}}},
		{name: "none declared", declared: fakeDeclarations{noInstitutions: true}},
		{name: "no declarations", declared: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			l, stores := &fakeLedger{}, &fakeStores{}
			c := connectors(t, &fakeCaller{delivery: delivery(t)}, l, stores)
			c.Declarations = tt.declared
			_, err := c.Sync(t.Context(), "aaa", &app.SyncCall{ID: "b-1", Mode: ingest.ModeTransactions})
			if !errors.Is(err, ingest.ErrUndeclaredInstitution) {
				t.Fatalf("Sync error = %v, want ErrUndeclaredInstitution", err)
			}
			if len(l.txs) != 0 || len(stores.prices) != 0 || len(stores.sources) != 0 || stores.calls != 0 {
				t.Errorf("a refused delivery imported %d transactions, stored %d prices and %d sources in %d calls; want none",
					len(l.txs), len(stores.prices), len(stores.sources), stores.calls)
			}
		})
	}
}

// fixedSeeding seeds acc-1 on goLive, or fails with err.
type fixedSeeding struct {
	goLive kernel.Date
	err    error
}

func (f fixedSeeding) GoLive(_ context.Context, account ledger.AccountID) (kernel.Date, bool, error) {
	return f.goLive, account == "acc-1" && f.err == nil, f.err
}

// TestConnectorsSyncKeepsFromGoLive checks that a sync's transactions batch
// leaves out a seeded account's transactions up to its go-live, as skipped
// problems (D-95, D-23).
func TestConnectorsSyncKeepsFromGoLive(t *testing.T) {
	t.Parallel()
	d := delivery(t)
	d.Prices, d.FXRates, d.IndexReadings, d.IndexLevels = nil, nil, nil, nil
	l := &fakeLedger{}
	c := connectors(t, &fakeCaller{delivery: d}, l, &fakeStores{})
	c.Seeding = fixedSeeding{goLive: march2(t)}
	got, err := c.Sync(t.Context(), "xtb-main", &app.SyncCall{ID: "b-1", Mode: ingest.ModeTransactions})
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	wantProblems := []ingest.Problem{
		ingest.Unsupported("row 2", "broker interest"),
		ingest.Skipped("test/1", "a transaction before go-live 2026-03-02"),
	}
	if diff := cmp.Diff(wantProblems, got.Batch.Problems); diff != "" || len(l.txs) != 0 || got.Batch.Transactions != 0 {
		t.Errorf("Sync booked %d transactions with problems (-want +got):\n%s", len(l.txs), diff)
	}
	c.Seeding = fixedSeeding{err: errStore}
	if _, err := c.Sync(t.Context(), "xtb-main", &app.SyncCall{ID: "b-3", Mode: ingest.ModeTransactions}); !errors.Is(err, errStore) {
		t.Errorf("Sync with a failing ledger = %v, want its error", err)
	}
}

// TestConnectorsUploadKeepsFromGoLive checks that an upload in transactions
// mode leaves out a seeded account's transactions up to its go-live, as a
// sync does, so a statement continues an account from its start (D-136),
// while an opening upload is booked whole, for the ledger to decide.
func TestConnectorsUploadKeepsFromGoLive(t *testing.T) {
	t.Parallel()
	d := delivery(t)
	d.Prices, d.FXRates, d.IndexReadings, d.IndexLevels = nil, nil, nil, nil
	l := &fakeLedger{}
	c := connectors(t, &fakeCaller{delivery: d}, l, &fakeStores{})
	c.Seeding = fixedSeeding{goLive: march2(t)}
	upload, err := c.ImportFile(t.Context(), "xtb-main", "b-2", ingest.ModeTransactions, app.NamedFile{Contents: strings.NewReader("x")}, nil)
	if err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	wantProblems := []ingest.Problem{
		ingest.Unsupported("row 2", "broker interest"),
		ingest.Skipped("test/1", "a transaction before go-live 2026-03-02"),
	}
	if diff := cmp.Diff(wantProblems, upload.Problems); diff != "" || len(l.txs) != 0 {
		t.Errorf("a transactions upload booked %d transactions with problems (-want +got):\n%s", len(l.txs), diff)
	}
	if _, err := c.ImportFile(t.Context(), "xtb-main", "b-4", ingest.ModeOpening, app.NamedFile{Contents: strings.NewReader("x")}, nil); err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	if len(l.txs) != 1 || l.seeds != 1 {
		t.Errorf("an opening upload booked %d transactions in %d seedings, want 1 in 1", len(l.txs), l.seeds)
	}
}

func TestConnectorsImportFile(t *testing.T) {
	t.Parallel()
	d := delivery(t)
	d.Prices, d.FXRates, d.IndexReadings, d.IndexLevels, d.Watermark = nil, nil, nil, nil, ""
	caller := &fakeCaller{delivery: d}
	stores := &fakeStores{}
	file := app.NamedFile{Name: "statement.csv", Contents: strings.NewReader("synthetic")}
	l := &fakeLedger{}
	got, err := connectors(t, caller, l, stores).ImportFile(t.Context(), "xtb-main", "b-2", ingest.ModeOpening, file, nil)
	if err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	if l.seeds != 1 {
		t.Errorf("an opening batch seeded %d times, want 1", l.seeds)
	}
	if got.ID != "b-2" || got.Source != app.SourceUpload || got.Mode != ingest.ModeOpening || got.Transactions != 1 {
		t.Errorf("ImportFile = %+v", got)
	}
	if caller.file != "statement.csv:synthetic" {
		t.Errorf("connector got %q", caller.file)
	}
	if stores.calls != 0 {
		t.Errorf("stores called %d times for a delivery without valuation inputs", stores.calls)
	}
}

func TestConnectorsFailures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		edit       func(d *app.Delivery)
		callerErr  error
		ledgerErr  error
		storeErr   error
		mode       ingest.Mode
		wantErr    error
		wantImport bool
	}{
		{name: "connector fails", callerErr: errCaller, mode: ingest.ModeTransactions, wantErr: errCaller},
		{name: "no institution", edit: func(d *app.Delivery) { d.Institution = "" }, mode: ingest.ModeTransactions, wantErr: ingest.ErrInvalidBatch},
		{name: "no mode", wantErr: ingest.ErrInvalidBatch},
		{
			name: "invalid index reading", mode: ingest.ModeTransactions, wantErr: ingest.ErrInvalidIndexReading,
			edit: func(d *app.Delivery) { d.IndexReadings[0].Date = d.IndexReadings[0].Date.AddDays(3) },
		},
		{name: "ledger fails", ledgerErr: errLedger, mode: ingest.ModeTransactions, wantErr: errLedger, wantImport: true},
		{name: "store fails", storeErr: errStore, mode: ingest.ModeTransactions, wantErr: errStore, wantImport: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := delivery(t)
			if tt.edit != nil {
				tt.edit(&d)
			}
			l := &fakeLedger{err: tt.ledgerErr}
			c := connectors(t, &fakeCaller{delivery: d, err: tt.callerErr}, l, &fakeStores{err: tt.storeErr})
			_, err := c.Sync(t.Context(), "xtb-main", &app.SyncCall{ID: "b-1", Mode: tt.mode})
			if diff := cmp.Diff(tt.wantErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("Sync error (-want +got):\n%s", diff)
			}
			if got := l.calls == 1; got != tt.wantImport {
				t.Errorf("ledger imported = %v, want %v", got, tt.wantImport)
			}
			_, err = c.ImportFile(t.Context(), "xtb-main", "b-1", tt.mode, app.NamedFile{Contents: strings.NewReader("")}, nil)
			if diff := cmp.Diff(tt.wantErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("ImportFile error (-want +got):\n%s", diff)
			}
		})
	}
}

// fakeAttention records the attention items of undeclared cross-check
// prices (ingest.KindUndeclaredCrossCheckPrices) raised and cleared, as
// "raise <kind> <subject>" and "clear <kind> <subject>", or fails with err;
// it ignores the other kinds, such as undeclared deliveries' (D-179).
type fakeAttention struct {
	calls  []string
	detail string
	err    error
}

func (f *fakeAttention) Raise(_ context.Context, kind, subject, detail string) error {
	if kind != ingest.KindUndeclaredCrossCheckPrices {
		return f.err
	}
	f.calls = append(f.calls, "raise "+kind+" "+subject)
	f.detail = detail
	return f.err
}

func (f *fakeAttention) Clear(_ context.Context, kind, subject string) error {
	if kind != ingest.KindUndeclaredCrossCheckPrices {
		return f.err
	}
	f.calls = append(f.calls, "clear "+kind+" "+subject)
	return f.err
}

// TestConnectorsUndeclaredCrossCheckPricesRaiseAttention checks D-141: a
// delivery whose cross-check prices the instance's manifest doesn't declare
// has them dropped, raises the instance's attention item, and is imported
// otherwise; the instance's next delivery without undeclared ones, none or
// declared, clears it; and a failing attention store fails the sync rather
// than drop prices silently.
func TestConnectorsUndeclaredCrossCheckPricesRaiseAttention(t *testing.T) {
	t.Parallel()
	d, _ := crossCheckDelivery(t)
	caller := &fakeCaller{delivery: d}
	stores := &fakeStores{}
	l := &fakeLedger{}
	c := connectors(t, caller, l, stores)
	attn := &fakeAttention{}
	decl := fakeDeclarations{byInstance: map[string]ingest.Declarations{}}
	c.Declarations, c.Attention = decl, attn
	got, err := c.Sync(t.Context(), "ibkr-main", &app.SyncCall{ID: "b-1", Mode: ingest.ModeTransactions})
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if len(stores.checks) != 0 || got.Batch.Transactions != len(d.Mapping.Transactions) || len(l.txs) != len(d.Mapping.Transactions) {
		t.Errorf("an undeclared delivery stored %v and imported %d transactions; want none stored and the rest imported", stores.checks, len(l.txs))
	}
	if attn.detail != ingest.UndeclaredCrossCheckPricesDetail {
		t.Errorf("raised with detail %q, want %q", attn.detail, ingest.UndeclaredCrossCheckPricesDetail)
	}

	none := d
	none.CrossCheckPrices = nil
	caller.delivery = none
	if _, err := c.Sync(t.Context(), "ibkr-main", &app.SyncCall{ID: "b-2", Mode: ingest.ModeTransactions}); err != nil {
		t.Fatalf("Sync without cross-check prices: %v", err)
	}
	caller.delivery = d
	decl.byInstance["ibkr-main"] = ingest.Declarations{CrossCheckPrices: true}
	if _, err := c.Sync(t.Context(), "ibkr-main", &app.SyncCall{ID: "b-3", Mode: ingest.ModeTransactions}); err != nil {
		t.Fatalf("Sync with declared cross-check prices: %v", err)
	}
	kind := ingest.KindUndeclaredCrossCheckPrices
	want := []string{"raise " + kind + " ibkr-main", "clear " + kind + " ibkr-main", "clear " + kind + " ibkr-main"}
	if diff := cmp.Diff(want, attn.calls); diff != "" {
		t.Errorf("attention calls (-want +got):\n%s", diff)
	}

	delete(decl.byInstance, "ibkr-main")
	attn.err = errStore
	if _, err := c.Sync(t.Context(), "ibkr-main", &app.SyncCall{ID: "b-4", Mode: ingest.ModeTransactions}); !errors.Is(err, errStore) {
		t.Errorf("Sync with the attention store failing = %v, want %v", err, errStore)
	}
}

// TestConnectorsEarlierInstitution checks that a delivery naming the
// treasury bond registry by its earlier ID, as a plugin not yet upgraded
// sends, is imported as the registry's (D-161), and that a connector
// approved only for another institution is still refused (D-182, D-185).
func TestConnectorsEarlierInstitution(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		declared ingest.InstitutionID
		wantErr  error
	}{
		{name: "approved for the registry", declared: ingest.TreasuryBonds},
		{name: "approved only for another institution", declared: "xtb", wantErr: ingest.ErrUndeclaredInstitution},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := delivery(t)
			d.Institution = "treasury-bonds"
			stores := &fakeStores{}
			c := connectors(t, &fakeCaller{delivery: d}, &fakeLedger{}, stores)
			c.Declarations = fakeDeclarations{deliveries: true, byInstance: map[string]ingest.Declarations{
				"bonds-main": {Institutions: []ingest.InstitutionID{tt.declared}},
			}}
			got, err := c.Sync(t.Context(), "bonds-main", &app.SyncCall{ID: "b-1", Mode: ingest.ModeTransactions})
			if diff := cmp.Diff(tt.wantErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Fatalf("Sync error (-want +got):\n%s", diff)
			}
			if err != nil {
				if stores.calls != 0 {
					t.Errorf("stores got %d calls of a refused delivery", stores.calls)
				}
				return
			}
			if got.Batch.Institution != ingest.TreasuryBonds {
				t.Errorf("batch institution = %q, want %q", got.Batch.Institution, ingest.TreasuryBonds)
			}
		})
	}
}
