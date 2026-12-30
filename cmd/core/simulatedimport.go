package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	simbrokerpg "github.com/arkadiuss/openfief/internal/execution/simbroker/postgres"
	"github.com/arkadiuss/openfief/internal/ingest"
	ingestapp "github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/ingest/simulatedbroker"
	"github.com/arkadiuss/openfief/internal/ledger"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

const (
	// simulatedImportQueue is the River queue of the import of the simulated broker's fills.
	simulatedImportQueue = "simulated-import"
	// simulatedImportEvery is how often the fills are imported.
	simulatedImportEvery = time.Hour
	// simulatedImportTimeout bounds one run.
	simulatedImportTimeout = 2 * time.Minute
	// simulatedInstitution names the made-up broker in the ingest context.
	simulatedInstitution ingest.InstitutionID = "simulated-broker"
)

// errFillInTwoCurrencies reports a simulated fill whose fee isn't in the currency of its price,
// which the simulated broker never charges.
var errFillInTwoCurrencies = errors.New("a simulated fill has its fee in another currency")

// importSimulatedFills is the River job that imports what the simulated broker filled, so that
// a demo's portfolio counts what its agent bought (D-300).
type importSimulatedFills struct{}

// Kind names the job kind.
func (importSimulatedFills) Kind() string { return "demo.import_simulated_fills" }

// InsertOpts puts the job on its queue.
func (importSimulatedFills) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: simulatedImportQueue}
}

// simulatedEvents is where the broker's fills are read: *simulatedConnection.
type simulatedEvents interface {
	Events(ctx context.Context, account ledger.AccountID, after string) ([]executionapp.BrokerEvent, string, error)
}

// simulatedStatement fetches the statement of the account at the simulated broker: every fill
// it had, those of orders placed there directly too. A fill imported before changes nothing.
type simulatedStatement struct {
	broker  simulatedEvents
	account ledger.AccountID
	loc     *time.Location
}

var _ ingestapp.StatementFetcher = (*simulatedStatement)(nil)

// FetchStatement implements ingestapp.StatementFetcher.
func (s *simulatedStatement) FetchStatement(ctx context.Context) ([]byte, error) {
	events, _, err := s.broker.Events(ctx, s.account, "")
	if err != nil {
		return nil, fmt.Errorf("asking the simulated broker: %w", err)
	}
	out := simulatedbroker.Statement{Fills: []simulatedbroker.Fill{}}
	for i := range events {
		e := &events[i]
		if e.Kind != executionapp.EventFill {
			continue
		}
		cost := e.Fill.Cost()
		if !e.Fill.Fee.Currency().Equal(cost.Currency()) {
			return nil, errFillInTwoCurrencies
		}
		side := simulatedbroker.Buy
		if e.Side == execution.SideSell {
			side = simulatedbroker.Sell
		}
		out.Fills = append(out.Fills, simulatedbroker.Fill{
			ID: string(e.Fill.ID), Day: e.Fill.At.In(s.loc).Format(time.DateOnly), ISIN: e.Instrument.ISIN.String(), Symbol: e.Instrument.Symbol,
			Side: side, Quantity: e.Fill.Quantity.String(), Amount: cost.Amount().String(), Currency: cost.Currency().String(), Fee: e.Fill.Fee.Amount().String(),
		})
	}
	raw, err := json.Marshal(&out)
	if err != nil {
		return nil, fmt.Errorf("writing the simulated broker's statement: %w", err)
	}
	return raw, nil
}

// simulatedImport imports the fills of the simulated broker's account.
type simulatedImport struct {
	service   *ingestapp.Service
	statement *simulatedStatement
}

// newSimulatedImport returns the import into books of what the broker filled on the account.
func newSimulatedImport(broker simulatedEvents, account ledger.AccountID, books *ledgerapp.Ledger, loc *time.Location, now func() time.Time) *simulatedImport {
	return &simulatedImport{
		statement: &simulatedStatement{broker: broker, account: account, loc: loc},
		service: &ingestapp.Service{
			Ledger: ledgerImporter{ledger: books}, Mappers: map[ingest.InstitutionID]ingestapp.Mapper{simulatedInstitution: simulatedbroker.Mapper{Account: account}},
			Today: valuationpg.TodayIn(loc, now), NewBatchID: newBatchID,
		},
	}
}

// run imports them once and returns the batch.
func (i *simulatedImport) run(ctx context.Context) (ingest.Batch, error) {
	b, err := i.service.Pull(ctx, simulatedInstitution, ingest.ModeTransactions, i.statement)
	if err != nil {
		return ingest.Batch{}, fmt.Errorf("importing the simulated broker's fills: %w", err)
	}
	return b, nil
}

// simulatedImportWorker works importSimulatedFills jobs.
type simulatedImportWorker struct {
	river.WorkerDefaults[importSimulatedFills]

	imports *simulatedImport
	// complete says whether the demo is loaded and its past was played to its end.
	complete func(ctx context.Context) (bool, error)
	log      *slog.Logger
}

// Timeout bounds a run.
func (*simulatedImportWorker) Timeout(*river.Job[importSimulatedFills]) time.Duration {
	return simulatedImportTimeout
}

// Work imports the fills. On a database without the demo's marker, as before a demo is loaded,
// there is no broker and nothing to do. While the demo's past is played the job doesn't ask the
// broker either: it goes by today's clock, and the broker by the past's.
func (w *simulatedImportWorker) Work(ctx context.Context, _ *river.Job[importSimulatedFills]) error {
	complete, err := w.complete(ctx)
	if err != nil {
		return err
	}
	if !complete {
		w.log.LogAttrs(ctx, slog.LevelInfo, "no simulated fills imported: the demo isn't loaded, or its past isn't complete")
		return nil
	}
	b, err := w.imports.run(ctx)
	if errors.Is(err, simbrokerpg.ErrNotDemo) {
		w.log.LogAttrs(ctx, slog.LevelInfo, "no simulated fills imported: the database doesn't carry the demo marker")
		return nil
	}
	if err != nil {
		return err
	}
	if b.Imported.New > 0 {
		w.log.LogAttrs(ctx, slog.LevelInfo, "imported the simulated broker's fills", slog.Int("new", b.Imported.New))
	}
	return nil
}

// simulatedImportJobs are the jobs of a core that trades at the simulated broker: the import of
// its fills, at the start and every hour. Any other core has none.
func simulatedImportJobs(pool *pgxpool.Pool, vstore *valuationpg.Store, cfg *serveConfig, now func() time.Time, log *slog.Logger) ([]valuationpg.Job, error) {
	if cfg.Trading.Mode != tradingSimulated {
		return nil, nil
	}
	cash, fee, err := demo.AgentsTerms()
	if err != nil {
		return nil, fmt.Errorf("the demo's account for agents: %w", err)
	}
	books, _ := ingestDeps(pool, vstore)
	loc := cfg.EndOfDay.Location
	broker := &simulatedConnection{
		pool: cfg.Trading.Pools.broker, loaded: loadedDemo(pool), terms: simulatedTerms{account: demo.AgentsAccount, cash: cash, fee: fee}, loc: loc,
	}
	w := &simulatedImportWorker{
		imports: newSimulatedImport(broker, demo.AgentsAccount, books, loc, now), log: log,
		complete: func(ctx context.Context) (bool, error) { return historyComplete(ctx, pool) },
	}
	return []valuationpg.Job{{
		Queue: simulatedImportQueue, MaxWorkers: 1,
		Register: func(all *river.Workers) error { return river.AddWorkerSafely(all, w) },
		Periodic: []*river.PeriodicJob{river.NewPeriodicJob(river.PeriodicInterval(simulatedImportEvery), func() (river.JobArgs, *river.InsertOpts) {
			return importSimulatedFills{}, nil
		}, &river.PeriodicJobOpts{ID: importSimulatedFills{}.Kind(), RunOnStart: true})},
	}}, nil
}
