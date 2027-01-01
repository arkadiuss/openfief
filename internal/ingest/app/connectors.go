package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
	"github.com/arkadiuss/openfief/sdk/go/telemetry"
)

// tracerScope names the ingest use cases' spans (telemetry.Run).
const tracerScope = "github.com/arkadiuss/openfief/internal/ingest/app"

const (
	// SourceSync is the ingest path of a batch the core pulled from a
	// connector plugin with Sync.
	SourceSync = "sync"
	// SourceEntry is the ingest path of a batch the owner entered by hand,
	// such as a treasury bond lot (D-9), which the core handed to a
	// connector plugin.
	SourceEntry = "entry"
	// SourceUpload is the ingest path of a statement file the owner
	// uploaded, which the core handed to a connector plugin (D-49).
	SourceUpload = "upload"
)

// Delivery is what a connector plugin returns for one import batch: its
// mapping of what the institution reported, plus any prices, FX rates,
// index readings, market index levels, treasury bond series terms and
// cross-check prices, and for a sync the watermark the next one continues
// from.
type Delivery struct {
	Institution   ingest.InstitutionID
	Mapping       ingest.Mapping
	Prices        []valuation.Price
	FXRates       []valuation.FXRate
	IndexReadings []ingest.IndexReading
	IndexLevels   []valuation.IndexLevel
	BondTerms     []ingest.BondTerms
	// CrossCheckPrices are the institution's own prices, which only
	// cross-check Prices (D-22) and never value a holding.
	CrossCheckPrices []valuation.CrossCheckPrice
	// InstrumentNames are the display names the delivery gives its
	// instruments (D-197).
	InstrumentNames []ledger.InstrumentName
	// RegistryISINs are the registry's ISINs of instruments the sync
	// request named as provisional (D-214), which the core re-keys to.
	RegistryISINs []ingest.RegistryISIN
	// MissingPrices are the instruments and indices a market-data connector
	// got no new prices of, by reason.
	MissingPrices []ingest.MissingPrices
	Watermark     string
	// More says the connector left some of what its source holds already for
	// the next sync.
	More bool
}

// InstrumentNamer records the display names connectors deliver for
// instruments, the first for each kept (D-197); *ledger/app.Names
// implements it.
type InstrumentNamer interface {
	Deliver(ctx context.Context, source string, names []ledger.InstrumentName) error
}

// Errors a ConnectorCaller wraps when the connector answers that it won't
// take what the owner entered or uploaded, so the owner learns why.
var (
	// ErrEntryRefused reports entries the connector refused, such as a bond
	// lot that breaks a rule or a file it can't read; the error carries the
	// connector's reason.
	ErrEntryRefused error = &kernel.RefusalError{
		Text:   "the connector refused the entry",
		Public: "The connector can't use this, so nothing was changed. Check it and try again.",
	}
	// ErrNoEntries reports a connector that takes no entries of the kind,
	// such as one that takes no bond lots or no files.
	ErrNoEntries error = &kernel.RefusalError{
		Text:   "the connector takes no such entries",
		Public: "The account's connector doesn't take entries like this one, so nothing was changed. Connect the account to one that does.",
	}
	// ErrConnectorUnavailable reports a connector instance that can't be
	// reached now, such as one that isn't running; the same entry may be
	// sent again later.
	ErrConnectorUnavailable error = &kernel.RefusalError{
		Text:   "the connector can't be reached",
		Public: "The account's connector can't be reached right now, so nothing was changed. Try again in a moment.",
	}
	// ErrInvalidDelivery reports a connector's answer that doesn't translate
	// into a delivery, such as a malformed amount or ISIN; the error names
	// the field.
	ErrInvalidDelivery error = &kernel.RefusalError{
		Text:   "the connector's answer doesn't translate",
		Public: "OpenFief can't read what the connector made of this, so nothing was imported. It isn't something you entered; check for an update of the connector.",
	}
)

// ConnectorCaller calls connector plugins' connector contract (D-49). The
// instance names the connector instance (D-48). Implementations
// authenticate as the core (D-59) and translate the contract into a
// Delivery; a delivery for another batch than id is an error.
type ConnectorCaller interface {
	Sync(ctx context.Context, instance string, call *SyncCall) (Delivery, error)
	// ImportFile streams a statement file to instance. A file the connector
	// refuses wraps ErrEntryRefused with its reason, a connector that takes
	// no files ErrNoEntries, one that can't be reached
	// ErrConnectorUnavailable, and a failure to read the file the read's
	// error.
	ImportFile(ctx context.Context, instance string, id ingest.BatchID, mode ingest.Mode, file NamedFile) (Delivery, error)
	// ImportBondLots hands treasury bond lots the owner entered to instance
	// as a transactions batch. A refusal wraps ErrEntryRefused, a connector
	// that takes no bond lots ErrNoEntries.
	ImportBondLots(ctx context.Context, instance string, id ingest.BatchID, e *ingest.BondLotEntries) (Delivery, error)
}

// SyncCall is one Sync call to a connector instance: the import batch, its
// mode, the watermark of the previous sync, and, for a market-data
// connector, what to price (D-93), and for one bound to accounts, what each
// of them holds with the bond terms of their treasury bonds (D-117), and
// the instruments they post to under a provisional ISIN (D-214).
type SyncCall struct {
	ID          ingest.BatchID
	Mode        ingest.Mode
	Watermark   string
	Scope       ingest.MarketDataScope
	Held        []ingest.HeldAccount
	BondTerms   []ingest.BondTerms
	Provisional []ledger.Instrument
}

// NamedFile is a statement file to import: its contents, the name the owner
// gave it (a hint, never a path) and its media type when known, with the
// cash balance the owner entered once with an opening upload of a
// statement that holds none, such as an xStation export's open positions
// (D-136): nil when none was entered.
type NamedFile struct {
	Name        string
	MediaType   string
	Contents    io.Reader
	OpeningCash *kernel.Money
}

// CoreTokens issues the token the core presents to a connector instance: a
// short-lived ServiceAccount token whose audience is that instance (D-59).
// The identity context implements it with the TokenRequest API.
type CoreTokens interface {
	TokenFor(ctx context.Context, instance string) (string, error)
}

// PriceStore records end-of-day prices (D-21). Recording a price again for
// the same instrument, date and source replaces it, so a retried batch has
// no further effect.
type PriceStore interface {
	// StorePrices records prices and returns how many were new or differed
	// from the stored one: prices sent again unchanged are none.
	StorePrices(ctx context.Context, batch ingest.BatchID, prices []valuation.Price) (int, error)
}

// FXRateStore records FX rates (D-20), idempotently like PriceStore, keyed
// by currency, date and source.
type FXRateStore interface {
	// StoreFXRates records rates and returns how many were new or differed
	// from the stored one: rates sent again unchanged are none.
	StoreFXRates(ctx context.Context, batch ingest.BatchID, rates []valuation.FXRate) (int, error)
}

// IndexReadingStore records index readings, idempotently like PriceStore,
// keyed by index, date and source.
type IndexReadingStore interface {
	// StoreIndexReadings records readings and returns how many were new or
	// differed from the stored one.
	StoreIndexReadings(ctx context.Context, batch ingest.BatchID, readings []ingest.IndexReading) (int, error)
}

// IndexLevelStore records market index levels (D-51), idempotently like
// PriceStore, keyed by index and date.
type IndexLevelStore interface {
	// StoreIndexLevels records levels and returns how many were new or
	// differed from the stored one.
	StoreIndexLevels(ctx context.Context, batch ingest.BatchID, levels []valuation.IndexLevel) (int, error)
}

// SourceStore records the market-data sources a delivery's values come
// from: the instance, with the institution it named, for each kind it
// delivered (D-94). The institution places a source in its default rank.
type SourceStore interface {
	StoreSources(ctx context.Context, batch ingest.BatchID, sources []valuation.Source) error
}

// CrossCheckPriceStore records cross-check prices (D-22) apart from
// prices: they value nothing. Recording one again for the same instrument,
// date and source replaces it, so a retried batch has no further effect.
type CrossCheckPriceStore interface {
	StoreCrossCheckPrices(ctx context.Context, batch ingest.BatchID, prices []valuation.CrossCheckPrice) error
}

// BondTermsStore records treasury bond series terms (D-9), which make the
// core value holdings of their instruments as bonds. Recording a series'
// terms again replaces them, so a retried batch has no further effect.
type BondTermsStore interface {
	// StoreBondTerms records terms and returns how many were new or differed
	// from those stored: terms sent again unchanged are none.
	StoreBondTerms(ctx context.Context, batch ingest.BatchID, terms []ingest.BondTerms) (int, error)
}

// AccountSeeding tells whether an account is seeded, and its go-live date
// (D-23): the date of its opening lots and opening cash. The ledger
// (ledger/app.Ledger.GoLive) answers it.
type AccountSeeding interface {
	GoLive(ctx context.Context, account ledger.AccountID) (kernel.Date, bool, error)
}

// AccountStarts keeps the go-live date an opening upload recorded for each
// account it started (D-160), even when nothing could be booked yet.
// *ingest/postgres.Store implements it.
type AccountStarts interface {
	// RecordStarts records each account's go-live; an account started
	// before keeps its date.
	RecordStarts(ctx context.Context, starts map[ledger.AccountID]kernel.Date) error
	// Start returns account's recorded go-live, and false when none was.
	Start(ctx context.Context, account ledger.AccountID) (kernel.Date, bool, error)
}

// AttentionRaiser raises and clears attention items (D-130), such as a
// connector instance's undeclared cross-check prices (D-141) or bond
// terms and index levels (D-179). The ingest
// context declares it with plain strings, so it doesn't import the
// attention context; cmd/core implements it over the attention items.
type AttentionRaiser interface {
	// Raise raises the item of kind and subject with detail, or opens it
	// again when its detail changed.
	Raise(ctx context.Context, kind, subject, detail string) error
	// Clear resolves the open or acknowledged item of kind and subject.
	Clear(ctx context.Context, kind, subject string) error
}

// ConnectorDeclarations tells what the running version of each connector
// instance declares in its signed manifest (D-112, D-109).
// ingest/kube.Discovery implements it from the Plugin resources.
type ConnectorDeclarations interface {
	Declarations(ctx context.Context, instance string) (ingest.Declarations, error)
}

// ConnectorBindings knows which accounts each connector instance may write
// to: its connector bindings.
type ConnectorBindings interface {
	BoundAccounts(ctx context.Context, instance string) ([]ledger.AccountID, error)
}

// SyncResult is a completed sync: the import batch and the watermark the
// next sync continues from.
type SyncResult struct {
	Batch     ingest.Batch
	Watermark string
	// CatchingUp says the connector has more to deliver and the sync brought
	// it further: it moved the watermark. A connector that says it has more
	// without moving is not catching up.
	CatchingUp bool
}

// Connectors runs connector plugins' ingest paths (D-7, D-49): the core
// calls a connector instance to sync or to import a file, and imports what
// it delivers. The caller of Sync and ImportFile owns the schedule and the
// retries, and retries a failed batch with the same batch ID.
//
// A delivery is imported in two steps that are separate database
// transactions: the ledger first, then the valuation inputs. A failure
// between them leaves the transactions imported and the inputs not, and the
// batch fails; retrying it with the same batch ID imports the transactions
// again with no further effect (D-18) and stores the inputs, which replace
// any stored for the same key. The caller stores a sync's watermark only
// after both steps succeed.
type Connectors struct {
	Caller ConnectorCaller
	// Bindings says which accounts each instance may write to. A delivery
	// that names any other account is refused whole.
	Bindings ConnectorBindings
	Ledger   LedgerImporter
	Prices   PriceStore
	FXRates  FXRateStore
	Indices  IndexReadingStore
	Levels   IndexLevelStore
	Terms    BondTermsStore
	// CrossChecks stores cross-check prices; a delivery that carries some
	// fails without it.
	CrossChecks CrossCheckPriceStore
	// Declarations tells which instances declare cross-check prices in their
	// manifest: only theirs are stored (D-112); and which are market-data
	// connectors (D-123), and which may deliver bond terms and index levels
	// (D-179). Without it, none declares.
	Declarations ConnectorDeclarations
	// Attention raises an attention item for an instance that delivered
	// bond terms or index levels it may not deliver (D-179), and another
	// for one whose delivery carried cross-check prices its manifest
	// doesn't declare (D-141), clearing each on a delivery that carries
	// none; nil raises nothing.
	Attention AttentionRaiser
	// Brokers keeps the broker accounts instances report and the OpenFief
	// accounts they are mapped to (D-72); a delivery that names broker
	// accounts fails without it.
	Brokers BrokerAccountStore
	// Sources records which instances delivered prices, FX rates and index
	// readings, for the owner's ranking of them (D-94); nil records none.
	Sources SourceStore
	// Seeding says which accounts are seeded and from when (D-23, D-95).
	// A sync never books again what an account's seeding holds: its
	// opening batch leaves out the seeding of accounts already seeded, and
	// its transactions batch the transactions dated on or before an
	// account's go-live (ingest.KeepFromGoLive). Without it, no account
	// counts as seeded.
	Seeding AccountSeeding
	// Starts keeps the go-live an opening upload recorded for an account
	// it started before anything could be booked (D-160): until the ledger
	// knows the account's go-live, it counts as seeded from that date. Nil
	// records none.
	Starts AccountStarts
	// Tickers keeps the tickers instances name instruments by without an
	// ISIN and their entries until the owner confirms each ticker's ISIN
	// (D-116); a delivery with ticker entries fails without it.
	Tickers TickerStore
	// Lookup asks the market-data connectors, the running Instances whose
	// Declarations make them one (D-123), to propose the ISIN of a ticker
	// first reported; nil, or nil Instances, proposes none.
	Lookup    InstrumentLookup
	Instances InstanceLister
	// Names records the display names deliveries give instruments
	// (D-197); nil records none.
	Names InstrumentNamer
	// Audit keeps each sync's writes with its audit entry, the system's,
	// when the sync changed state (D-211); nil enters none.
	Audit SyncAuditor
	// Rekeyers re-key, in order, what each context stores under a
	// provisional instrument once a delivery brings its registry ISIN
	// (D-214); the ledger's must come last (rekey). A delivery with
	// registry ISINs fails without any.
	Rekeyers []InstrumentRekeyer
	// Today returns the date a batch starts on.
	Today func() kernel.Date
}

// Sync pulls instance's data since the call's watermark as its import
// batch and imports it. It runs in a span ingest.sync naming the instance
// and the mode.
func (c *Connectors) Sync(ctx context.Context, instance string, call *SyncCall) (SyncResult, error) {
	var (
		res SyncResult
		err error
	)
	telemetry.Run(ctx, tracerScope, "ingest.sync", func(ctx context.Context) error {
		res, err = c.syncBatch(ctx, instance, call)
		return err
	}, telemetry.KeyInstance.String(instance), telemetry.KeyMode.String(call.Mode.String()))
	return res, err
}

// GoLiveDates returns the go-live date of each of accounts that is seeded,
// as Seeding answers, or else started by an opening upload, as Starts
// answers (D-160); none without either.
func (c *Connectors) GoLiveDates(ctx context.Context, accounts []ledger.AccountID) (map[ledger.AccountID]kernel.Date, error) {
	out := map[ledger.AccountID]kernel.Date{}
	asked := map[ledger.AccountID]bool{}
	for _, a := range accounts {
		if asked[a] {
			continue
		}
		asked[a] = true
		day, live, err := c.goLive(ctx, a)
		if err != nil {
			return nil, fmt.Errorf("go-live of %s: %w", a, err)
		}
		if live {
			out[a] = day
		}
	}
	return out, nil
}

// ImportFile hands file, a statement the owner uploaded, to instance as
// import batch id and imports what it maps, with source SourceUpload (D-49:
// uploads go through the core to the right connector). A statement of
// several accounts, such as an IBKR Flex statement of linked accounts,
// books every mapped account bound to instance, and the batch lists the
// broker accounts that aren't mapped (D-109); a transaction or balance
// assertion in an account not bound to instance refuses it whole. In an
// opening upload, started holds the other accounts that have already
// started, by their go-live: their seeding is left out, each row a skipped
// problem, so the upload seeds only the accounts not seeded yet (D-140).
// It runs in a span ingest.import_file naming the instance and the mode,
// never the file.
func (c *Connectors) ImportFile(ctx context.Context, instance string, id ingest.BatchID, mode ingest.Mode, file NamedFile, started map[ledger.AccountID]kernel.Date) (ingest.Batch, error) {
	var (
		res ingest.Batch
		err error
	)
	telemetry.Run(ctx, tracerScope, "ingest.import_file", func(ctx context.Context) error {
		var p *PreparedDelivery
		if p, err = c.prepareFileBatch(ctx, instance, id, mode, file, started); err != nil {
			return err
		}
		res, err = c.commit(ctx, p)
		if err != nil {
			err = fmt.Errorf("import file into %s: %w", instance, err)
		}
		return err
	}, telemetry.KeyInstance.String(instance), telemetry.KeyMode.String(mode.String()))
	return res, err
}

// PreparedDelivery is a delivery admitted and ready to write: what a connector
// answered and the core's checks of it, but nothing yet written of it. The
// owner's changes that hand a connector a file or a bond lot (PrepareFile,
// PrepareBondLots) hold one while they ask the audit outbox for the
// transaction that writes it (Commit): the connector call, the instance
// lookups and the manifest reads happen before that transaction opens, since
// no network call is made inside a change's transaction (D-211, D-18).
type PreparedDelivery struct {
	batch    ingest.Batch
	unmapped []ingest.BrokerAccountID
	writes   *deliveryWrites
}

// BondTerms are the bond series' terms the delivery brings.
func (p *PreparedDelivery) BondTerms() []ingest.BondTerms { return p.writes.d.BondTerms }

// PrepareFile is the first half of ImportFile: it hands file to instance and
// admits the delivery it answers, with the same checks and the same errors,
// and writes nothing of it. Commit writes it. It runs in a span
// ingest.prepare_file naming the instance and the mode, never the file.
func (c *Connectors) PrepareFile(ctx context.Context, instance string, id ingest.BatchID, mode ingest.Mode, file NamedFile, started map[ledger.AccountID]kernel.Date) (*PreparedDelivery, error) {
	var (
		res *PreparedDelivery
		err error
	)
	telemetry.Run(ctx, tracerScope, "ingest.prepare_file", func(ctx context.Context) error {
		res, err = c.prepareFileBatch(ctx, instance, id, mode, file, started)
		return err
	}, telemetry.KeyInstance.String(instance), telemetry.KeyMode.String(mode.String()))
	return res, err
}

// Commit writes a delivery PrepareFile or PrepareBondLots admitted, as
// ImportFile and ImportBondLots do, in the transaction ctx carries, and
// returns its completed batch. It makes no network call: the ledger and the
// valuation inputs write to the database. It runs in a span
// ingest.commit_delivery naming the delivery's instance.
func (c *Connectors) Commit(ctx context.Context, p *PreparedDelivery) (ingest.Batch, error) {
	var (
		res ingest.Batch
		err error
	)
	telemetry.Run(ctx, tracerScope, "ingest.commit_delivery", func(ctx context.Context) error {
		res, err = c.commit(ctx, p)
		return err
	}, telemetry.KeyInstance.String(p.writes.instance))
	return res, err
}

// ImportBondLots hands treasury bond lots the owner entered for account, and
// those the owner deletes, to instance as transactions batch id, and
// imports what it maps (D-9, D-49: manual bond-lot entries go through the
// core to the right connector). It sends the account with the lots (D-118),
// so one instance serves every bond account. Each lot is booked on its
// real purchase date, as a deposit of its cost and a buy, so the account's
// history starts at its first purchase (D-98); only an account seeded with
// opening lots before that rule gets its go-live date, as Seeding answers,
// so those lots keep their keys. Any opening lots delivered are added to
// the account one at a time (LedgerImporter.AddOpeningLots). Every
// transaction and balance assertion delivered must be in account, or
// nothing is imported. It runs in a span ingest.import_bond_lots naming the
// instance, never the lots.
func (c *Connectors) ImportBondLots(ctx context.Context, instance string, id ingest.BatchID, account ledger.AccountID, entries *ingest.BondLotEntries) (ingest.Batch, error) {
	var (
		res ingest.Batch
		err error
	)
	telemetry.Run(ctx, tracerScope, "ingest.import_bond_lots", func(ctx context.Context) error {
		var p *PreparedDelivery
		if p, err = c.prepareBondLotsBatch(ctx, instance, id, account, entries); err != nil {
			return err
		}
		res, err = c.commit(ctx, p)
		if err != nil {
			err = fmt.Errorf("import bond lots into %s: %w", instance, err)
		}
		return err
	}, telemetry.KeyInstance.String(instance))
	return res, err
}

// PrepareBondLots is the first half of ImportBondLots: it hands the lots to
// instance and admits the delivery it answers, and writes nothing of it.
// Commit writes it. It runs in a span ingest.prepare_bond_lots naming the
// instance, never the lots.
func (c *Connectors) PrepareBondLots(ctx context.Context, instance string, id ingest.BatchID, account ledger.AccountID, entries *ingest.BondLotEntries) (*PreparedDelivery, error) {
	var (
		res *PreparedDelivery
		err error
	)
	telemetry.Run(ctx, tracerScope, "ingest.prepare_bond_lots", func(ctx context.Context) error {
		res, err = c.prepareBondLotsBatch(ctx, instance, id, account, entries)
		return err
	}, telemetry.KeyInstance.String(instance))
	return res, err
}

// syncBatch is Sync without its span.
func (c *Connectors) syncBatch(ctx context.Context, instance string, call *SyncCall) (SyncResult, error) {
	d, err := c.Caller.Sync(ctx, instance, call)
	if err != nil {
		return SyncResult{}, fmt.Errorf("sync %s batch %s: %w", instance, call.ID, err)
	}
	batch, err := c.deliver(ctx, instance, call.ID, SourceSync, call.Mode, &d, deliveryScope{})
	if err != nil {
		return SyncResult{}, err
	}
	return SyncResult{Batch: batch, Watermark: d.Watermark, CatchingUp: d.More && d.Watermark != call.Watermark}, nil
}

// prepareFileBatch is PrepareFile without its span.
func (c *Connectors) prepareFileBatch(ctx context.Context, instance string, id ingest.BatchID, mode ingest.Mode, file NamedFile, started map[ledger.AccountID]kernel.Date) (*PreparedDelivery, error) {
	d, err := c.Caller.ImportFile(ctx, instance, id, mode, file)
	if err != nil {
		return nil, fmt.Errorf("import file into %s batch %s: %w", instance, id, err)
	}
	p, err := c.prepare(ctx, instance, id, SourceUpload, mode, &d, deliveryScope{started: started})
	if err != nil {
		return nil, fmt.Errorf("import file into %s: %w", instance, err)
	}
	return p, nil
}

// prepareBondLotsBatch is PrepareBondLots without its span.
func (c *Connectors) prepareBondLotsBatch(ctx context.Context, instance string, id ingest.BatchID, account ledger.AccountID, entries *ingest.BondLotEntries) (*PreparedDelivery, error) {
	e := *entries
	e.Account = account
	goLive, err := c.GoLiveDates(ctx, []ledger.AccountID{account})
	if err != nil {
		return nil, fmt.Errorf("import bond lots into %s batch %s: %w", instance, id, err)
	}
	e.GoLive = goLive[account]
	d, err := c.Caller.ImportBondLots(ctx, instance, id, &e)
	if err != nil {
		return nil, fmt.Errorf("import bond lots into %s batch %s: %w", instance, id, err)
	}
	p, err := c.prepare(ctx, instance, id, SourceEntry, ingest.ModeTransactions, &d, deliveryScope{only: []ledger.AccountID{account}})
	if err != nil {
		return nil, fmt.Errorf("import bond lots into %s: %w", instance, err)
	}
	return p, nil
}

// deliveryScope limits what a delivery books. only, when set, are the
// accounts it may name at all; started, in an opening upload, are the
// accounts other than the one it was uploaded for that have already
// started, whose seeding it leaves out (D-140).
type deliveryScope struct {
	only    []ledger.AccountID
	started map[ledger.AccountID]kernel.Date
}

// deliver imports a delivery as one import batch: entries named by broker
// account resolved into the accounts they are mapped to (D-72), in a sync,
// or an upload in transactions mode, what accounts' seeding already holds
// left out (D-95, D-136), in an opening upload the seeding of the other
// accounts already started left out (D-140), ticker entries booked with
// their confirmed ISIN
// or held for the owner (D-116), the transactions
// scoped to the instance into the ledger, seeded in an
// opening batch (D-23), then prices, FX rates, index readings, index
// levels and cross-check prices with the instance as their source, the
// instance recorded as a source of each kind of market data, then
// treasury bond series terms, and last the re-key of each provisional
// instrument the delivery brings the registry's ISIN of (D-214). Every
// index reading and registry ISIN must be valid and every
// transaction and balance assertion must be in an account the instance is
// bound to, and in one of scope.only when it is set, or nothing is
// imported.
//
// It is two steps, so that no network call happens inside a transaction
// (D-211): prepare admits the delivery, which may ask the market-data
// connectors for the ISIN of a ticker and read the manifest's declarations,
// and commit writes it, in one transaction when something audits it, which
// makes no network call.
func (c *Connectors) deliver(ctx context.Context, instance string, id ingest.BatchID, source string, mode ingest.Mode, d *Delivery, scope deliveryScope) (ingest.Batch, error) {
	p, err := c.prepare(ctx, instance, id, source, mode, d, scope)
	if err != nil {
		return ingest.Batch{}, err
	}
	return c.commit(ctx, p)
}

// prepare admits a delivery to import (see deliver): every check and every
// read, and any call to a connector, before anything of it is written.
func (c *Connectors) prepare(ctx context.Context, instance string, id ingest.BatchID, source string, mode ingest.Mode, d *Delivery, scope deliveryScope) (*PreparedDelivery, error) {
	// A connector not yet upgraded may name its institution by an earlier ID.
	current := *d
	current.Institution = ingest.CurrentInstitution(d.Institution)
	d = &current
	batch, err := ingest.NewBatch(id, d.Institution, source, mode, c.Today())
	if err != nil {
		return nil, fmt.Errorf("deliver from %s: %w", instance, err)
	}
	declared, err := c.declarations(ctx, instance, d.Institution)
	if err != nil {
		return nil, fmt.Errorf("deliver from %s batch %s: %w", instance, id, err)
	}
	readings, err := checkedInputs(instance, d)
	if err != nil {
		return nil, fmt.Errorf("deliver from %s batch %s: %w", instance, id, err)
	}
	r, starts, err := c.admit(ctx, instance, source, mode, d, scope)
	if err != nil {
		return nil, fmt.Errorf("deliver from %s batch %s: %w", instance, id, err)
	}
	m := r.Mapping
	if d, err = c.keepDeclared(ctx, instance, &declared, d, &m); err != nil {
		return nil, fmt.Errorf("deliver from %s batch %s: %w", instance, id, err)
	}
	m.Transactions = ingest.ScopeToConnector(instance, m.Transactions)
	w := &deliveryWrites{
		instance: instance, id: id, source: source, mode: mode, m: &m, d: d, readings: readings,
		seeding: r.Seeding, starts: starts,
	}
	return &PreparedDelivery{batch: batch, unmapped: r.Unmapped, writes: w}, nil
}

// commit writes a delivery prepare admitted: a sync the core starts keeps its
// writes and its audit entry in one transaction, when something audits it
// (D-211), any other delivery writes in the transaction ctx carries, if any.
func (c *Connectors) commit(ctx context.Context, p *PreparedDelivery) (ingest.Batch, error) {
	w := p.writes
	var err error
	if c.Audit != nil && w.source == SourceSync {
		err = c.Audit.AuditedSync(ctx, w.instance, func(ctx context.Context) (SyncChange, error) { return c.write(ctx, w) })
	} else {
		_, err = c.write(ctx, w)
	}
	if err != nil {
		return ingest.Batch{}, fmt.Errorf("deliver from %s batch %s: %w", w.instance, w.id, err)
	}
	batch := p.batch
	batch.Complete(w.m, &w.imported)
	batch.Unmapped = p.unmapped
	batch.Prices, batch.MissingPrices = len(w.d.Prices)+len(w.d.IndexLevels), ingest.SumMissingPrices(w.d.MissingPrices)
	return batch, nil
}

// deliveryWrites is what deliver writes once it has admitted a delivery: the
// mapping to the ledger, the market data, the seeded marks and the go-live
// dates, and, after it wrote them, what the ledger imported.
type deliveryWrites struct {
	instance string
	id       ingest.BatchID
	source   string
	mode     ingest.Mode
	m        *ingest.Mapping
	d        *Delivery
	readings []ingest.IndexReading
	seeding  []ingest.BrokerAccountID
	starts   *ingest.Mapping

	imported ingest.ImportSummary
}

// write makes the writes of w, in this order: the ledger import, the market
// data, which counts what was new or different, the seeded marks and the
// go-live dates. It returns what they changed, for the audit entry of a sync.
func (c *Connectors) write(ctx context.Context, w *deliveryWrites) (SyncChange, error) {
	var err error
	if w.imported, err = importMapping(ctx, c.Ledger, w.mode, w.source, w.m); err != nil {
		return SyncChange{}, err
	}
	tally, err := c.storeMarketData(ctx, w.instance, w.id, w.d, w.readings)
	if err != nil {
		return SyncChange{}, err
	}
	if markErr := c.markSeeded(ctx, w.instance, w.seeding); markErr != nil {
		return SyncChange{}, markErr
	}
	if startErr := c.recordStarts(ctx, w.source, w.mode, w.starts); startErr != nil {
		return SyncChange{}, startErr
	}
	return changeOf(w.instance, w.id, &w.imported, tally), nil
}

// storeNames records the display names instance delivered (D-197),
// nothing without Names.
func (c *Connectors) storeNames(ctx context.Context, instance string, names []ledger.InstrumentName) error {
	if c.Names == nil || len(names) == 0 {
		return nil
	}
	if err := c.Names.Deliver(ctx, instance, names); err != nil {
		return fmt.Errorf("instrument names: %w", err)
	}
	return nil
}

// declarations returns what instance's manifest declares (D-112, D-182),
// nothing without Declarations, after refusing a delivery naming an
// institution it doesn't declare (D-182).
func (c *Connectors) declarations(ctx context.Context, instance string, institution ingest.InstitutionID) (ingest.Declarations, error) {
	var none ingest.Declarations
	if c.Declarations == nil {
		if err := none.CheckInstitution(institution); err != nil {
			return none, fmt.Errorf("refused: %w", err)
		}
		return none, nil
	}
	declared, err := c.Declarations.Declarations(ctx, instance)
	if err != nil {
		return ingest.Declarations{}, fmt.Errorf("manifest declarations: %w", err)
	}
	if err := declared.CheckInstitution(institution); err != nil {
		return ingest.Declarations{}, fmt.Errorf("refused: %w", err)
	}
	return declared, nil
}

// declaredCrossChecks returns d as it is when it carries no cross-check
// prices or instance's manifest declares them, as declared says, and
// otherwise without them, adding to m the ingest problem that says none
// was stored (D-112) and raising the instance's attention item (D-141); a
// delivery without undeclared ones clears that item. The rest of d is
// imported either way.
func (c *Connectors) declaredCrossChecks(ctx context.Context, instance string, declared *ingest.Declarations, d *Delivery, m *ingest.Mapping) (*Delivery, error) {
	if len(d.CrossCheckPrices) == 0 || declared.CrossCheckPrices {
		return d, c.clearUndeclared(ctx, instance)
	}
	out := *d
	out.CrossCheckPrices = nil
	m.Problems = append(slices.Clone(m.Problems), ingest.UndeclaredCrossCheckPrices(len(d.CrossCheckPrices)))
	if c.Attention != nil {
		if err := c.Attention.Raise(ctx, ingest.KindUndeclaredCrossCheckPrices, instance, ingest.UndeclaredCrossCheckPricesDetail); err != nil {
			return nil, fmt.Errorf("raising undeclared cross-check prices: %w", err)
		}
	}
	return &out, nil
}

// keepDeclared returns d with only what instance's manifest declares, as
// declared says: without undeclared cross-check prices (D-112, D-141) and
// without bond terms, index levels (D-179) and index readings (D-186) it
// may not deliver. What it says about missing prices counts only from a
// market-data connector (D-123).
func (c *Connectors) keepDeclared(ctx context.Context, instance string, declared *ingest.Declarations, d *Delivery, m *ingest.Mapping) (*Delivery, error) {
	d, err := c.declaredCrossChecks(ctx, instance, declared, d, m)
	if err != nil {
		return nil, err
	}
	if !declared.MarketData && len(d.MissingPrices) > 0 {
		out := *d
		out.MissingPrices, d = nil, &out
	}
	return c.declaredDeliveries(ctx, instance, declared, d, m)
}

// declaredDeliveries returns d without the bond terms, index levels
// (D-179) and index readings (D-186) instance may not deliver: those its
// signed manifest doesn't declare or its grant doesn't approve. Registry
// ISINs (D-214) go with the bond terms: only a connector that may deliver
// bond terms may re-key a bond series, and they count among them. Each kind dropped adds an ingest
// problem to m and raises the instance's one attention item, which a
// delivery that drops nothing clears. The rest of d is imported either
// way.
func (c *Connectors) declaredDeliveries(ctx context.Context, instance string, declared *ingest.Declarations, d *Delivery, m *ingest.Mapping) (*Delivery, error) {
	drop := ingest.UndeclaredDeliveries(*declared, len(d.BondTerms)+len(d.RegistryISINs), len(d.IndexLevels), len(d.IndexReadings))
	problems, detail := drop.Problems, drop.Detail
	if c.Attention != nil {
		var err error
		if detail == "" {
			err = c.Attention.Clear(ctx, ingest.KindUndeclaredDeliveries, instance)
		} else {
			err = c.Attention.Raise(ctx, ingest.KindUndeclaredDeliveries, instance, detail)
		}
		if err != nil {
			return nil, fmt.Errorf("attention item for undeclared deliveries: %w", err)
		}
	}
	if detail == "" {
		return d, nil
	}
	out := *d
	if !declared.BondTerms {
		out.BondTerms, out.RegistryISINs = nil, nil
	}
	if !declared.IndexLevels {
		out.IndexLevels = nil
	}
	if !declared.IndexReadings {
		out.IndexReadings = nil
	}
	m.Problems = append(slices.Clone(m.Problems), problems...)
	return &out, nil
}

// clearUndeclared resolves instance's attention item for undeclared
// cross-check prices, if it has one (D-141); without Attention it does
// nothing.
func (c *Connectors) clearUndeclared(ctx context.Context, instance string) error {
	if c.Attention == nil {
		return nil
	}
	if err := c.Attention.Clear(ctx, ingest.KindUndeclaredCrossCheckPrices, instance); err != nil {
		return fmt.Errorf("clearing undeclared cross-check prices: %w", err)
	}
	return nil
}

// keepFromGoLive returns m without what its accounts' seeding already holds
// (ingest.KeepFromGoLive), when it comes from source in mode: a sync, or a
// statement uploaded in transactions mode, which may reach back before the
// account's go-live (D-136). An opening upload leaves out only the seeding
// of started, the other accounts that have already started, so it seeds
// only the accounts not seeded yet (D-140); the account it was uploaded
// for is kept whole, and the ledger decides whether it seeds that one
// again (D-23).
func (c *Connectors) keepFromGoLive(ctx context.Context, source string, mode ingest.Mode, m *ingest.Mapping, started map[ledger.AccountID]kernel.Date) (ingest.Mapping, error) {
	if source == SourceUpload && mode == ingest.ModeOpening {
		return ingest.KeepFromGoLive(m, mode, started), nil
	}
	if source != SourceSync && (source != SourceUpload || mode != ingest.ModeTransactions) {
		return *m, nil
	}
	accounts := make([]ledger.AccountID, 0, len(m.Transactions)+len(m.TickerEntries))
	for i := range m.Transactions {
		accounts = append(accounts, m.Transactions[i].Account)
	}
	for i := range m.TickerEntries {
		accounts = append(accounts, m.TickerEntries[i].Header.Account)
	}
	goLive, err := c.GoLiveDates(ctx, accounts)
	if err != nil {
		return ingest.Mapping{}, err
	}
	return ingest.KeepFromGoLive(m, mode, goLive), nil
}

// admit returns the mapping of d, from source, to import, with its broker
// accounts resolved, the broker accounts left unmapped and those an
// opening batch of it seeds, what its accounts' go-live keeps out left out
// (keepFromGoLive), and its ticker entries booked or held (bookTickers),
// after checking that every account it names is in scope.only, when that
// is set, and bound to instance. It also returns the mapping to import
// before its ticker entries were booked or held, from which an opening
// upload records the accounts it starts (recordStarts).
func (c *Connectors) admit(ctx context.Context, instance, source string, mode ingest.Mode, d *Delivery, scope deliveryScope) (ingest.Resolution, *ingest.Mapping, error) {
	r, err := c.resolveBrokerAccounts(ctx, instance, mode, d)
	if err != nil {
		return ingest.Resolution{}, nil, err
	}
	if scope.only != nil {
		if boundErr := ingest.CheckBound(instance, scope.only, &r.Mapping); boundErr != nil {
			return ingest.Resolution{}, nil, fmt.Errorf("refused: %w", boundErr)
		}
	}
	if boundErr := c.checkBound(ctx, instance, &r.Mapping); boundErr != nil {
		return ingest.Resolution{}, nil, boundErr
	}
	kept, err := c.keepFromGoLive(ctx, source, mode, &r.Mapping, scope.started)
	if err != nil {
		return ingest.Resolution{}, nil, err
	}
	booked, err := c.bookTickers(ctx, instance, d.Institution, &kept)
	if err != nil {
		return ingest.Resolution{}, nil, err
	}
	r.Mapping = booked
	return r, &kept, nil
}

// checkBound refuses m unless every account it names is bound to instance.
func (c *Connectors) checkBound(ctx context.Context, instance string, m *ingest.Mapping) error {
	if len(m.Transactions) == 0 && len(m.Assertions) == 0 && len(m.TickerEntries) == 0 && len(m.TickerAssertions) == 0 {
		return nil
	}
	bound, err := c.Bindings.BoundAccounts(ctx, instance)
	if err != nil {
		return fmt.Errorf("connector bindings: %w", err)
	}
	if err := ingest.CheckBound(instance, bound, m); err != nil {
		return fmt.Errorf("refused: %w", err)
	}
	return nil
}

// storeMarketData records the instance as a source of each kind of market
// data d carries, then stores its valuation inputs and its treasury bond
// series terms, and the display names it gives instruments (D-197), and
// last re-keys each provisional instrument d brings the registry's ISIN of
// (D-214).
// readings are d's index readings with their source; none is stored when
// d no longer carries any, as when they were dropped as undeclared
// (D-186).
func (c *Connectors) storeMarketData(ctx context.Context, instance string, id ingest.BatchID, d *Delivery, readings []ingest.IndexReading) (marketTally, error) {
	var tally marketTally
	if len(d.IndexReadings) == 0 {
		readings = nil
	}
	if err := c.storeSources(ctx, instance, id, d); err != nil {
		return tally, err
	}
	if err := c.storeInputs(ctx, instance, id, d, readings, &tally); err != nil {
		return tally, err
	}
	var err error
	if tally.terms, err = c.storeTerms(ctx, instance, id, d.BondTerms); err != nil {
		return tally, err
	}
	if err := c.storeNames(ctx, instance, d.InstrumentNames); err != nil {
		return tally, err
	}
	return tally, c.rekey(ctx, d.RegistryISINs)
}

// marketTally counts what a delivery's market data wrote: the prices, FX
// rates, index readings, index levels and bond terms that were new or differed
// from those stored.
type marketTally struct {
	prices, fxRates, readings, levels, terms int
}

// storeInputs stores a delivery's prices, FX rates and the validated index
// readings, each with the instance as its source, its cross-check prices and
// its index levels; an empty kind is skipped. It counts into tally how many of
// each of the prices, FX rates, readings and levels were new or differed from
// the stored ones.
func (c *Connectors) storeInputs(ctx context.Context, instance string, id ingest.BatchID, d *Delivery, readings []ingest.IndexReading, tally *marketTally) error {
	var err error
	if len(d.Prices) > 0 {
		prices := make([]valuation.Price, len(d.Prices))
		for i, p := range d.Prices {
			p.Source = instance
			prices[i] = p
		}
		if tally.prices, err = c.Prices.StorePrices(ctx, id, prices); err != nil {
			return fmt.Errorf("store prices: %w", err)
		}
	}
	if len(d.FXRates) > 0 {
		rates := make([]valuation.FXRate, len(d.FXRates))
		for i, r := range d.FXRates {
			r.Source = instance
			rates[i] = r
		}
		if tally.fxRates, err = c.FXRates.StoreFXRates(ctx, id, rates); err != nil {
			return fmt.Errorf("store FX rates: %w", err)
		}
	}
	if len(readings) > 0 {
		if tally.readings, err = c.Indices.StoreIndexReadings(ctx, id, readings); err != nil {
			return fmt.Errorf("store index readings: %w", err)
		}
	}
	if crossErr := c.storeCrossChecks(ctx, instance, id, d.CrossCheckPrices); crossErr != nil {
		return crossErr
	}
	tally.levels, err = c.storeLevels(ctx, instance, id, d.IndexLevels)
	return err
}

// storeSources records instance, with the delivery's institution, as a
// source of each kind of market data d carries (D-94). Cross-check prices
// are no ranked source: they never win (D-22).
func (c *Connectors) storeSources(ctx context.Context, instance string, id ingest.BatchID, d *Delivery) error {
	if c.Sources == nil {
		return nil
	}
	var sources []valuation.Source
	for kind, n := range map[valuation.MarketDataKind]int{
		valuation.KindPrices: len(d.Prices), valuation.KindFXRates: len(d.FXRates), valuation.KindIndexReadings: len(d.IndexReadings),
	} {
		if n > 0 {
			sources = append(sources, valuation.Source{Kind: kind, Name: instance, Institution: string(d.Institution)})
		}
	}
	if len(sources) == 0 {
		return nil
	}
	slices.SortFunc(sources, func(a, b valuation.Source) int { return int(a.Kind) - int(b.Kind) })
	if err := c.Sources.StoreSources(ctx, id, sources); err != nil {
		return fmt.Errorf("store market-data sources: %w", err)
	}
	return nil
}

// ErrNoCrossCheckStore reports a delivery with cross-check prices to a
// Connectors that has nowhere to store them.
var ErrNoCrossCheckStore = errors.New("no store for cross-check prices")

// storeCrossChecks stores a delivery's cross-check prices with the
// instance as their source, apart from its prices (D-22); none is skipped.
func (c *Connectors) storeCrossChecks(ctx context.Context, instance string, id ingest.BatchID, prices []valuation.CrossCheckPrice) error {
	if len(prices) == 0 {
		return nil
	}
	if c.CrossChecks == nil {
		return ErrNoCrossCheckStore
	}
	out := make([]valuation.CrossCheckPrice, len(prices))
	for i, p := range prices {
		p.Source = instance
		out[i] = p
	}
	if err := c.CrossChecks.StoreCrossCheckPrices(ctx, id, out); err != nil {
		return fmt.Errorf("store cross-check prices: %w", err)
	}
	return nil
}

// storeTerms stores a delivery's treasury bond series terms with the
// instance as their source (D-179); none is skipped.
func (c *Connectors) storeTerms(ctx context.Context, instance string, id ingest.BatchID, terms []ingest.BondTerms) (int, error) {
	if len(terms) == 0 {
		return 0, nil
	}
	out := slices.Clone(terms)
	for i := range out {
		out[i].Source = instance
	}
	changed, err := c.Terms.StoreBondTerms(ctx, id, out)
	if err != nil {
		return 0, fmt.Errorf("store bond terms: %w", err)
	}
	return changed, nil
}

// storeLevels stores a delivery's market index levels with the instance as
// their source, and returns how many were new or differed from the stored
// ones; none is skipped.
func (c *Connectors) storeLevels(ctx context.Context, instance string, id ingest.BatchID, levels []valuation.IndexLevel) (int, error) {
	if len(levels) == 0 {
		return 0, nil
	}
	out := make([]valuation.IndexLevel, len(levels))
	for i, l := range levels {
		l.Source = instance
		out[i] = l
	}
	changed, err := c.Levels.StoreIndexLevels(ctx, id, out)
	if err != nil {
		return 0, fmt.Errorf("store index levels: %w", err)
	}
	return changed, nil
}

// checkedInputs returns d's index readings with instance as their source
// (sourcedReadings), after checking its registry ISINs
// (ingest.CheckRegistryISINs): one that is invalid refuses the delivery
// before anything is imported.
func checkedInputs(instance string, d *Delivery) ([]ingest.IndexReading, error) {
	readings, err := sourcedReadings(instance, d.IndexReadings)
	if err != nil {
		return nil, err
	}
	if _, err := ingest.CheckRegistryISINs(d.RegistryISINs); err != nil {
		return nil, fmt.Errorf("refused: %w", err)
	}
	return readings, nil
}

// sourcedReadings returns copies of readings with instance as their source,
// or the first reading's validation error.
func sourcedReadings(instance string, readings []ingest.IndexReading) ([]ingest.IndexReading, error) {
	out := make([]ingest.IndexReading, len(readings))
	for i, r := range readings {
		r.Source = instance
		if err := r.Validate(); err != nil {
			return nil, fmt.Errorf("index reading %d: %w", i, err)
		}
		out[i] = r
	}
	return out, nil
}

// goLive returns account's go-live: the ledger's when it is seeded, else
// the one an opening upload recorded (D-160), and whether it has either.
func (c *Connectors) goLive(ctx context.Context, account ledger.AccountID) (kernel.Date, bool, error) {
	if c.Seeding != nil {
		day, seeded, err := c.Seeding.GoLive(ctx, account)
		if err != nil {
			return kernel.Date{}, false, fmt.Errorf("seeding: %w", err)
		}
		if seeded {
			return day, true, nil
		}
	}
	if c.Starts == nil {
		return kernel.Date{}, false, nil
	}
	day, started, err := c.Starts.Start(ctx, account)
	if err != nil {
		return kernel.Date{}, false, fmt.Errorf("recorded start: %w", err)
	}
	return day, started, nil
}

// recordStarts records the go-live of each account an opening upload's
// mapping m starts (ingest.OpeningStarts, D-160); any other batch, or no
// Starts, records none.
func (c *Connectors) recordStarts(ctx context.Context, source string, mode ingest.Mode, m *ingest.Mapping) error {
	if c.Starts == nil || source != SourceUpload || mode != ingest.ModeOpening {
		return nil
	}
	if err := c.Starts.RecordStarts(ctx, ingest.OpeningStarts(m)); err != nil {
		return fmt.Errorf("recording account starts: %w", err)
	}
	return nil
}
