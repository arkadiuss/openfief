// Command demo-seed loads the demo dataset (internal/demo) into an OpenFief
// database, through the same paths real data takes: the IBKR history through
// the ibkrflex connector and the ingest service, the other accounts through
// the ledger's API, prices, FX rates, CPI and bond terms through valuation's
// input recorder, and the stored valuations through the River revaluation
// queue (D-36). It exits when every account is valued.
//
// It is for demo databases only. It refuses a database that holds ledger or
// valuation data without the demo marker it writes itself, so it cannot
// overwrite a real portfolio by accident; --reset-demo empties a marked demo
// database first, and so does a demo database of another version of the
// dataset and the agent's history (demo.Version): it is reseeded, not migrated
// (D-161). With --history, so does one whose history isn't complete. It logs internal IDs and counts only, never amounts.
//
// Usage:
//
//	OPENFIEF_DEMO_DSN=postgres://... demo-seed [--reset-demo] [--history] [--today 2026-10-28] [--seed N] [--offline]
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // the distroless image has no zoneinfo for Europe/Warsaw

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation/nbp"
)

// dsnEnv names the environment variable with the database's connection
// string. In the cluster it comes from CloudNativePG's app secret.
const dsnEnv = "OPENFIEF_DEMO_DSN"

// modelSettingsEnv names the environment variable that gives --model-settings
// its value when the flag is not set: the demo's model layer
// (deploy/demo/model) sets it, so it adds no argument to a Job whose arguments
// another patch replaces.
const modelSettingsEnv = "OPENFIEF_DEMO_MODEL_SETTINGS"

const (
	// defaultSeed seeds the demo dataset unless --seed says otherwise.
	defaultSeed = 20261028
	// defaultFXSource is the name of the demo's NBP connector instance
	// (deploy/demo/plugins/nbp.yaml).
	defaultFXSource = "nbp"
	// defaultWait bounds the revaluations unless --wait says otherwise.
	defaultWait = 10 * time.Minute
	// defaultDBWait bounds how long the loader waits for the database to
	// accept connections, as when it starts together with it.
	defaultDBWait = 3 * time.Minute
	// exitUsage is the exit status for bad arguments.
	exitUsage = 2
)

// Errors of the arguments.
var (
	// errNoDSN reports a missing connection string.
	errNoDSN = errors.New(dsnEnv + " is not set")
	// errNoFXSource reports an empty --fx-source.
	errNoFXSource = errors.New("--fx-source is empty")
)

// config is what one run of the loader needs.
type config struct {
	DSN   string
	Seed  uint64
	Today kernel.Date
	Reset bool
	// Offline skips NBP and uses the committed table A rates.
	Offline bool
	NBPURL  string
	// FXSource is the source the loaded FX rates are recorded under: the
	// demo's NBP connector instance, so the history loaded here and the
	// rates that instance syncs later are one series with one source
	// (D-94).
	FXSource string
	// DBWait bounds how long the loader waits for the database to accept
	// connections before it starts.
	DBWait time.Duration
	// Wait bounds how long the revaluations may take.
	Wait time.Duration
	// ModelSettings is the file of the demo's model routes and tier lists
	// (modelSettingsFile) to store when the database has none; empty stores
	// nothing, as the demo does until its model is turned on.
	ModelSettings string
	// Version is demo.Version: a marked database of another one is reseeded
	// (D-161).
	Version string
	// History says that the agent's history is played after this load (D-300),
	// so the marker says that it isn't complete yet, and a demo whose history
	// broke off is loaded again.
	History bool
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	cfg, err := parseConfig(os.Args[1:], os.Getenv(dsnEnv), time.Now())
	if err != nil {
		log.Error("demo-seed: bad arguments", "error", err)
		os.Exit(exitUsage)
	}
	if cfg.ModelSettings == "" {
		cfg.ModelSettings = os.Getenv(modelSettingsEnv)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	err = run(ctx, &cfg, log)
	stop()
	if err != nil {
		log.Error("demo-seed failed", "error", err)
		os.Exit(1)
	}
}

// parseConfig reads the flags in args and the connection string dsn. Today
// defaults to now's date in Warsaw.
func parseConfig(args []string, dsn string, now time.Time) (config, error) {
	fs := flag.NewFlagSet("demo-seed", flag.ContinueOnError)
	reset := fs.Bool("reset-demo", false, "empty a database marked as a demo database before loading")
	history := fs.Bool("history", false, "the agent's history is played after this load: the core's trading waits for it, and a demo whose history isn't complete is emptied and loaded again")
	today := fs.String("today", "", "the dataset's today, YYYY-MM-DD (default: today in Europe/Warsaw)")
	seed := fs.Uint64("seed", defaultSeed, "seed of the generated history and prices")
	offline := fs.Bool("offline", false, "use the committed NBP rates instead of fetching them")
	nbpURL := fs.String("nbp-url", nbp.DefaultBaseURL, "NBP Web API base URL")
	fxSource := fs.String("fx-source", defaultFXSource, "the NBP connector instance the FX rates are recorded as from")
	wait := fs.Duration("wait", defaultWait, "how long to wait for the revaluations")
	dbWait := fs.Duration("db-wait", defaultDBWait, "how long to wait for the database to accept connections")
	modelSettings := fs.String("model-settings", "", "a JSON file of model routes and tier lists to store when the database has none; never turns a model on (default: $"+modelSettingsEnv+")")
	if err := fs.Parse(args); err != nil {
		return config{}, fmt.Errorf("parsing flags: %w", err)
	}
	if dsn == "" {
		return config{}, errNoDSN
	}
	if *fxSource == "" {
		return config{}, errNoFXSource
	}
	cfg := config{DSN: dsn, Seed: *seed, Reset: *reset, Offline: *offline, NBPURL: *nbpURL, FXSource: *fxSource, Wait: *wait, DBWait: *dbWait, ModelSettings: *modelSettings, Version: demo.Version, History: *history}
	if *today == "" {
		loc, err := time.LoadLocation("Europe/Warsaw")
		if err != nil {
			return config{}, fmt.Errorf("time zone: %w", err)
		}
		t := now.In(loc)
		*today = t.Format(time.DateOnly)
	}
	d, err := kernel.ParseDate(*today)
	if err != nil {
		return config{}, fmt.Errorf("--today: %w", err)
	}
	cfg.Today = d
	return cfg, nil
}
