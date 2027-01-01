package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"

	identityconnect "github.com/arkadiuss/openfief/internal/identity/connectapi"
	"github.com/arkadiuss/openfief/internal/ingest"
	ingestapp "github.com/arkadiuss/openfief/internal/ingest/app"
	ingestconnect "github.com/arkadiuss/openfief/internal/ingest/connectapi"
	"github.com/arkadiuss/openfief/internal/ingest/connectrpc"
	ingestpg "github.com/arkadiuss/openfief/internal/ingest/postgres"
)

// entryCaller is the connector client the core hands the owner's manual
// entries to (D-49): none until the core has found the cluster's connector
// instances, and then the client over them. Until then, and outside a
// cluster, every call fails with ingestapp.ErrConnectorUnavailable.
type entryCaller struct {
	client    atomic.Pointer[connectrpc.Client]
	discovery atomic.Pointer[connectorDiscovery]
}

// connectorDiscovery lists the running connector instances and what their
// manifests declare; *ingestkube.Discovery implements it.
type connectorDiscovery interface {
	ingestapp.InstanceLister
	ingestapp.ConnectorDeclarations
}

// Declarations returns what instance's manifest declares, from discovery
// once the core has found the instances; until then nothing.
func (e *entryCaller) Declarations(ctx context.Context, instance string) (ingest.Declarations, error) {
	d := e.discovery.Load()
	if d == nil {
		return ingest.Declarations{}, nil
	}
	got, err := (*d).Declarations(ctx, instance)
	if err != nil {
		return ingest.Declarations{}, fmt.Errorf("declarations: %w", err)
	}
	return got, nil
}

// ConnectorInstances returns the running connector instances, from
// discovery once the core has found them; until then none.
func (e *entryCaller) ConnectorInstances(ctx context.Context) ([]string, error) {
	d := e.discovery.Load()
	if d == nil {
		return nil, nil
	}
	got, err := (*d).ConnectorInstances(ctx)
	if err != nil {
		return nil, fmt.Errorf("connector instances: %w", err)
	}
	return got, nil
}

// Sync syncs instance through the client.
func (e *entryCaller) Sync(ctx context.Context, instance string, call *ingestapp.SyncCall) (ingestapp.Delivery, error) {
	c, err := e.get()
	if err != nil {
		return ingestapp.Delivery{}, err
	}
	d, err := c.Sync(ctx, instance, call)
	if err != nil {
		return ingestapp.Delivery{}, fmt.Errorf("sync: %w", err)
	}
	return d, nil
}

// ImportFile imports a file into instance through the client.
func (e *entryCaller) ImportFile(ctx context.Context, instance string, id ingest.BatchID, mode ingest.Mode, file ingestapp.NamedFile) (ingestapp.Delivery, error) {
	c, err := e.get()
	if err != nil {
		return ingestapp.Delivery{}, err
	}
	d, err := c.ImportFile(ctx, instance, id, mode, file)
	if err != nil {
		return ingestapp.Delivery{}, fmt.Errorf("import file: %w", err)
	}
	return d, nil
}

// ImportBondLots hands bond lots to instance through the client.
func (e *entryCaller) ImportBondLots(ctx context.Context, instance string, id ingest.BatchID, entries *ingest.BondLotEntries) (ingestapp.Delivery, error) {
	c, err := e.get()
	if err != nil {
		return ingestapp.Delivery{}, err
	}
	d, err := c.ImportBondLots(ctx, instance, id, entries)
	if err != nil {
		return ingestapp.Delivery{}, fmt.Errorf("import bond lots: %w", err)
	}
	return d, nil
}

// LookupInstruments asks instance, a market-data connector, for the ISINs
// of tickers through the client (D-116).
func (e *entryCaller) LookupInstruments(ctx context.Context, instance string, tickers []ingest.Ticker) ([]ingest.ISINProposal, error) {
	c, err := e.get()
	if err != nil {
		return nil, err
	}
	got, err := c.LookupInstruments(ctx, instance, tickers)
	if err != nil {
		return nil, fmt.Errorf("look up instruments: %w", err)
	}
	return got, nil
}

// LookupQuote asks instance, a market-data connector, for a ticker's or an
// ISIN's latest price and history through the client (D-226).
func (e *entryCaller) LookupQuote(ctx context.Context, instance string, req ingest.QuoteRequest) (ingest.QuoteAnswer, error) {
	c, err := e.get()
	if err != nil {
		return ingest.QuoteAnswer{}, err
	}
	got, err := c.LookupQuote(ctx, instance, req)
	if err != nil {
		return ingest.QuoteAnswer{}, fmt.Errorf("look up a quote: %w", err)
	}
	return got, nil
}

// setDiscovery makes d the source of every later Declarations and
// ConnectorInstances.
func (e *entryCaller) setDiscovery(d connectorDiscovery) { e.discovery.Store(&d) }

// set makes c the client every later call goes through.
func (e *entryCaller) set(c *connectrpc.Client) { e.client.Store(c) }

// get returns the client, or an error wrapping
// ingestapp.ErrConnectorUnavailable when there is none yet.
func (e *entryCaller) get() (*connectrpc.Client, error) {
	c := e.client.Load()
	if c == nil {
		return nil, fmt.Errorf("%w: no connector instances found; the core finds them only in a cluster with --connectors", ingestapp.ErrConnectorUnavailable)
	}
	return c, nil
}

// newBondLots returns the manual bond lot use case (D-9, D-49) over d: the
// owner's sessions checked by owners, the account's bound instance from the
// ingest schema, the lot handed to it through d.entries and its delivery
// imported into the ledger and valuation like a sync's, and the batch
// recorded in the ingest schema. The connector is told the go-live of an
// account seeded with opening lots, from the ledger, as a sync is, so such
// an account's opening lots keep their keys (D-98); and a deleted lot's
// connector learns what it booked in the account from the ledger, while the
// deletion holds the instance's sync claim in the ingest schema (D-154).
func newBondLots(d *connectorDeps, owners ingestapp.Owners) *ingestapp.BondLots {
	store := ingestpg.New(joined(d.pool))
	connectors := entryConnectors(d, store)
	connectors.Seeding, connectors.Starts = d.ledger, store
	lots := &ingestapp.BondLots{
		Owners: owners, Bindings: store, Batches: store, Connectors: connectors,
		Booked:     ledgerImporter{ledger: d.ledger},
		Terms:      d.terms,
		Claims:     store,
		Entries:    store,
		Now:        d.now,
		Today:      d.today,
		NewBatchID: newBatchID,
	}
	if a, ok := owners.(ingestapp.ChangeAuditor); ok {
		lots.Audit = a
	}
	return lots
}

// entryConnectors returns the connector use case the owner's entries and
// uploads go through: d.entries as the client, store's connector bindings
// and broker accounts (D-72), its tickers without an ISIN, looked up by
// the market-data connectors through d.entries (D-116),
// and the delivery imported into the ledger and valuation like a sync's,
// cross-check prices included (D-22), with an attention item for
// undeclared ones (D-141) and one for bond terms or index levels the
// instance may not deliver (D-179).
func entryConnectors(d *connectorDeps, store *ingestpg.Store) *ingestapp.Connectors {
	inputs := valuationInputs{recorder: d.recorder}
	return &ingestapp.Connectors{
		Caller: d.entries, Bindings: store, Ledger: ledgerImporter{ledger: d.ledger},
		Prices: inputs, FXRates: inputs, Indices: inputs, Levels: inputs, Terms: inputs,
		CrossChecks: crossCheckInputs{checks: d.crossChecks}, Brokers: store, Today: d.today,
		Sources: sourceInputs{rankings: d.rankings}, Declarations: d.entries,
		Tickers: store, Lookup: d.entries, Instances: d.entries, Attention: valuationAttention{items: d.attention},
		Names: d.names, Rekeyers: d.rekeyers,
	}
}

// withBondLotService returns h with the BondLotService mounted next to it
// (D-49): its calls go to the bond lots' handler, admitted like the
// AuthService's, view plugins only, every other path to h. Nothing may
// store its responses.
func withBondLotService(h http.Handler, lots *ingestapp.BondLots, callers identityconnect.Callers, log *slog.Logger) http.Handler {
	path, handler := ingestconnect.New(lots, identityconnect.NewCallerInterceptor(callers, log), log)
	mux := http.NewServeMux()
	mux.Handle(path, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		handler.ServeHTTP(w, r)
	}))
	mux.Handle("/", h)
	return mux
}
