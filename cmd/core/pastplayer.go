//go:build demohistory

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"slices"
	"time"
	_ "time/tzdata" // the distroless image has no zoneinfo for Europe/Warsaw

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/dynamic"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/views"
	viewskube "github.com/arkadiuss/openfief/internal/views/kube"
)

// demoDSNEnv names the environment variable with the demo database's connection string, as
// cmd/demo-seed has it.
const demoDSNEnv = "OPENFIEF_DEMO_DSN"

const (
	// defaultAgentWait is how long the run waits for the agent's plugin to run.
	defaultAgentWait = 10 * time.Minute
	// agentEvery is how often it looks.
	agentEvery = 5 * time.Second
	// demoLock is the advisory lock the demo's loaders take on its database (cmd/demo-seed's
	// guardLock): nothing loads the demo again while its past is played.
	demoLock int64 = 0x64656d6f
)

// Why no past is played, each with what to do about it.
var (
	errNoDemoDSN    = errors.New(demoDSNEnv + " isn't set. Set it to the demo database's connection string")
	errNoAgentNamed = errors.New("--agent isn't set. Name the Plugin that is the demo's agent")
	errNotADemo     = errors.New("the database isn't marked as a demo's, so nothing was written. Load the demo first with demo-seed, and never point this at real data")
	errNotMigrated  = errors.New("the demo database doesn't have the tables of this version of the core, so no history was written. Load the demo with the demo-seed of this same image")
	errPastBegun    = errors.New("an earlier run stopped in the middle of the demo's history, and it can't go on from there. Run demo-seed again, which empties the demo database, and then this")
	errNoAgentRuns  = errors.New("the demo's agent doesn't run, and its history needs its install. Check that its Plugin is there, approved and Ready, and run the Job again")
	errOtherAgent   = errors.New("the demo's agent runs an image that isn't the scripted agent's. Give its digest in --scripted-agent-digests, or correct the Plugin's image")
)

// pastConfig is what a run that plays the demo's past needs.
type pastConfig struct {
	DSN string
	// Agent is the name of the agent's Plugin.
	Agent string
	// Scripted are the digests of the scripted agent's image, the one agent this history is of.
	Scripted digestList
	Wait     time.Duration
	// Now is the real clock, which the history never gets ahead of.
	Now func() time.Time
}

// pastPlayer returns what plays the demo's past (D-300): the seed run's own build of the core, with
// the tag demohistory, is the only one that can.
func pastPlayer() func(ctx context.Context, args []string, getenv func(string) string, log *slog.Logger) error {
	return func(ctx context.Context, args []string, getenv func(string) string, log *slog.Logger) error {
		cfg, err := parsePast(args, getenv)
		if err != nil {
			return err
		}
		cl, err := inCluster()
		if err != nil {
			return fmt.Errorf("the cluster that the demo's agent is installed in: %w", err)
		}
		return playPast(ctx, &cfg, oneAgent{plugins: cl.dynamic.Resource(viewskube.PluginResource()).Namespace(cl.namespace), name: cfg.Agent}, log)
	}
}

// pastFailures are the errors the demo's history may end with whose text is fixed, so its log
// line may say it (GR-12): each says what to do.
func pastFailures() []error {
	return []error{
		context.Canceled, context.DeadlineExceeded,
		errNoDemoDSN, errNoAgentNamed, errNotADemo, errNotMigrated, errPastBegun, errNoAgentRuns, errOtherAgent,
		errNoPlugin, errPluginLeaves, errNoImageRuns, errKills, errNoClose, errNoItem, errNotTaken, errNotApproved,
		errNotPlayedOut, errWakeFailed, errWakesOn,
	}
}

// parsePast reads the arguments.
func parsePast(args []string, getenv func(string) string) (pastConfig, error) {
	cfg := pastConfig{DSN: getenv(demoDSNEnv), Now: time.Now}
	fs := flag.NewFlagSet("demo-history", flag.ContinueOnError)
	fs.StringVar(&cfg.Agent, "agent", "", "the name of the Plugin that is the demo's agent")
	fs.Var(&cfg.Scripted, "scripted-agent-digests", "digests (sha256:...), comma-separated, of the images of OpenFief's scripted agent, one of which that Plugin has to run")
	fs.DurationVar(&cfg.Wait, "wait", defaultAgentWait, "how long to wait for the agent's plugin to run")
	if err := fs.Parse(args); err != nil {
		return pastConfig{}, fmt.Errorf("the arguments: %w", err)
	}
	if cfg.DSN == "" {
		return pastConfig{}, errNoDemoDSN
	}
	if cfg.Agent == "" {
		return pastConfig{}, errNoAgentNamed
	}
	return cfg, nil
}

// agentLookup looks up the agent's Plugin and says whether there is one: oneAgent.
type agentLookup interface {
	Plugin(ctx context.Context) (views.PluginRecord, bool, error)
}

// playPast plays the past of the demo that is loaded in cfg's database, unless it was played before.
func playPast(ctx context.Context, cfg *pastConfig, agent agentLookup, log *slog.Logger) error {
	pool, err := pgxpool.New(ctx, cfg.DSN)
	if err != nil {
		return fmt.Errorf("connecting to the demo database: %w", err)
	}
	defer pool.Close()
	alone, err := pgx.Connect(ctx, cfg.DSN)
	if err != nil {
		return fmt.Errorf("connecting to the demo database: %w", err)
	}
	// Closing the connection gives the lock back.
	defer func() {
		if closeErr := alone.Close(context.WithoutCancel(ctx)); closeErr != nil {
			log.Warn("closing the connection with the demo's lock", "error", closeErr)
		}
	}()
	if _, err = alone.Exec(ctx, "SELECT pg_advisory_lock($1)", demoLock); err != nil {
		return fmt.Errorf("taking the demo's lock: %w", err)
	}
	today, played, err := playable(ctx, pool)
	if err != nil {
		return err
	}
	if played {
		log.Info("the demo has its history already; nothing to do", "day", today.String())
		return nil
	}
	install, err := waitsForAgent(ctx, agent, cfg, log)
	if err != nil {
		return err
	}
	return playsOut(ctx, cfg, install, today, log)
}

// playable returns the day the demo was loaded on and whether its past was played already, and
// migrates a demo that has none yet. It refuses a database that isn't a demo's, and one where an
// earlier run stopped halfway.
func playable(ctx context.Context, pool *pgxpool.Pool) (kernel.Date, bool, error) {
	load, there, err := loadedDemo(pool)(ctx)
	if err != nil {
		return kernel.Date{}, false, err
	}
	if !there {
		return kernel.Date{}, false, errNotADemo
	}
	played, err := historyComplete(ctx, pool)
	if err != nil || played {
		return load.day, played, err
	}
	// The loader empties the database, and nothing else migrates it before the Job ends.
	if err = migrate(ctx, pool); err != nil {
		return kernel.Date{}, false, fmt.Errorf("%w: %w", errNotMigrated, err)
	}
	var begun bool
	if err = pool.QueryRow(ctx, `SELECT EXISTS (SELECT FROM fiefs.fief) OR EXISTS (SELECT FROM identity.passkeys)`).Scan(&begun); err != nil {
		return kernel.Date{}, false, fmt.Errorf("looking for an earlier run's history: %w", err)
	}
	if begun {
		return kernel.Date{}, false, errPastBegun
	}
	return load.day, false, nil
}

// playsOut plays every day up to today, by a clock of that past.
func playsOut(ctx context.Context, cfg *pastConfig, install *views.PluginRecord, today kernel.Date, log *slog.Logger) error {
	loc, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		return fmt.Errorf("the demo's time zone: %w", err)
	}
	from := time.Now()
	y, closeAll, err := newPlayedYear(ctx, cfg, install, today, cfg.Now(), loc, log)
	if err != nil {
		return fmt.Errorf("preparing the demo's history: %w", err)
	}
	defer closeAll()
	if err = y.play(ctx, today); err != nil {
		return fmt.Errorf("%w. The demo keeps its data, but its agent stays paused. The next try of the Job loads the demo again and plays from the start. "+
			"If it stops on the same day again, the script (internal/demo/history.go) no longer fits the core's rules: correct it", err)
	}
	log.Info("the demo's history is complete", "day", today.String(), "took", time.Since(from).Round(time.Second).String())
	return nil
}

// waitsForAgent returns the agent's install once the operator runs the scripted agent's image. An
// image of another digest may be the one before, until the operator has rolled the new one out, so
// that is waited for too: a run that stopped at once would have the next try load the demo again.
func waitsForAgent(ctx context.Context, agent agentLookup, cfg *pastConfig, log *slog.Logger) (*views.PluginRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, cfg.Wait)
	defer cancel()
	tick := time.NewTicker(agentEvery)
	defer tick.Stop()
	for {
		r, waiting := runningAgent(ctx, agent, cfg.Scripted)
		if waiting == nil {
			return r, nil
		}
		log.Info("waiting for the demo's agent", "plugin", cfg.Agent, "why", waiting.Error())
		select {
		case <-ctx.Done():
			if errors.Is(waiting, errOtherAgent) {
				return nil, fmt.Errorf("Plugin %q after %s: %w", cfg.Agent, cfg.Wait, waiting)
			}
			return nil, fmt.Errorf("Plugin %q after %s: %w (%w)", cfg.Agent, cfg.Wait, errNoAgentRuns, waiting)
		case <-tick.C:
		}
	}
}

// Why the agent doesn't run.
var (
	errNoPlugin     = errors.New("there is no such Plugin")
	errPluginLeaves = errors.New("the Plugin is being removed")
	errNoImageRuns  = errors.New("the operator runs no image of it yet")
)

// runningAgent returns the agent's install, or why it doesn't run as one of the scripted images.
func runningAgent(ctx context.Context, agent agentLookup, scripted digestList) (*views.PluginRecord, error) {
	r, found, err := agent.Plugin(ctx)
	switch {
	case err != nil:
		return nil, fmt.Errorf("looking for it: %w", err)
	case !found:
		return nil, errNoPlugin
	case r.Deleting:
		return nil, errPluginLeaves
	case r.Running == "":
		return nil, errNoImageRuns
	}
	if ref, err := plugins.ParseImageRef(r.Running); err != nil || !slices.Contains(scripted, ref.Digest()) {
		return nil, errOtherAgent
	}
	return &r, nil
}

// oneAgent reads one Plugin resource, the only one the Job's ServiceAccount may read.
type oneAgent struct {
	plugins dynamic.ResourceInterface
	name    string
}

// Plugin implements agentLookup.
func (a oneAgent) Plugin(ctx context.Context) (views.PluginRecord, bool, error) {
	u, err := a.plugins.Get(ctx, a.name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return views.PluginRecord{}, false, nil
	}
	if err != nil {
		return views.PluginRecord{}, false, fmt.Errorf("reading the Plugin at the API server: %w", err)
	}
	return viewskube.RecordOf(u), true, nil
}
