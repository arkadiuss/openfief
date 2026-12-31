package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	thesisapp "github.com/arkadiuss/openfief/internal/thesis/app"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
	viewskube "github.com/arkadiuss/openfief/internal/views/kube"
)

// fiefAccess tells the authorization model whose each fief is. The fiefs' store is the
// truth and SpiceDB its copy: a job writes a fief once a change of it has committed
// (fiefPlacing, fiefPlacer), and run repairs what an outage or a crash lost, a fief
// that is missing and one that is left over. Until SpiceDB holds a fief every question
// about it is refused.
//
// The core runs it with trading off too (access.followFiefs), since a fief ends for its agent
// however it ends, and it tells the fiefs' use cases which agents are installed
// (Fiefs.WithAgentInstalls).
type fiefAccess struct {
	store fiefsapp.AccessStore
	// theses tell which version of its thesis a fief follows, the latest one.
	theses savedVersions
	// agents are the installed plugins, nil outside a cluster, where no agent runs and
	// none is linked to a fief.
	agents installedPlugins
	// live are the same as the API server has them now, where agents may be a moment behind.
	live installedPlugins
	log  *slog.Logger
}

// savedVersions reads when each version of a thesis was saved: *thesispg.Store.
type savedVersions interface {
	SavedAt(ctx context.Context, thesis string) ([]time.Time, error)
}

// newFiefAccess returns it over the fiefs in pool and the installed plugins, nil outside a
// cluster.
func newFiefAccess(pool *pgxpool.Pool, installed *viewskube.Plugins, log *slog.Logger) fiefAccess {
	f := fiefAccess{store: fiefspg.New(joined(pool)), theses: thesispg.New(joined(pool)), log: log}
	if installed != nil {
		f.agents, f.live = installed, installed.Live()
	}
	return f
}

// followFiefs keeps SpiceDB in step with the fiefs until ctx ends, and takes the fiefs of an
// uninstalled plugin from it at once. Call it before the watch of the plugins starts. With the
// policy there is nothing to do.
func (a *access) followFiefs(ctx context.Context, installed *viewskube.Plugins) error {
	if a.syncer == nil {
		return nil
	}
	if installed != nil {
		if err := installed.OnRemoved(a.fiefs.onUninstall(ctx, a.authorization)); err != nil {
			return fmt.Errorf("watching for uninstalled agents: %w", err)
		}
	}
	go a.fiefs.run(ctx, a.authorization)
	return nil
}

// telling returns the outbox next that also has SpiceDB, when it answers for the core, told of
// each fief whose lifecycle a change moved.
func (a *access) telling(next fiefsapp.Outbox, insert *river.Client[pgx.Tx]) fiefPlacing {
	if a.syncer == nil {
		insert = nil
	}
	return fiefPlacing{next: next, insert: insert}
}

// tellingEdits returns the Auditor next that also has SpiceDB, when it answers for the core, told
// of the fiefs that follow a thesis the owner edits.
func (a *access) tellingEdits(next thesisapp.Auditor, insert *river.Client[pgx.Tx]) thesisPlacing {
	if a.syncer == nil {
		insert = nil
	}
	return thesisPlacing{next: next, fiefs: a.fiefs.store, insert: insert}
}

// fiefJobs are the jobs that telling enqueues, none with the policy.
func (a *access) fiefJobs() []valuationpg.Job {
	if a.syncer == nil {
		return nil
	}
	return []valuationpg.Job{fiefAccessJob(a.fiefs, a.authorization)}
}

var (
	_ identityapp.FiefReader = fiefAccess{}
	_ fiefsapp.AgentInstalls = fiefAccess{}
)

// linksOf returns what the authorization model holds of a fief. Who besides the owner
// may reach its records follows from it alone, and fiefsapp.Access says it. installed is
// the UID of each installed plugin instance.
func linksOf(a *fiefsapp.Access, installed map[string]string) identity.FiefLinks {
	return identity.FiefLinks{
		ID: string(a.ID), Agent: identity.AgentID(a.ActingAgent(installed[string(a.Agent)])),
		Thesis: a.Thesis, Version: a.Version, Followed: a.Followed, Account: string(a.SharedAccount()),
	}
}

// FiefsHolding implements identityapp.FiefReader, for the policy: a core over the
// grants table answers from the same links. It names no agent, which that policy knows
// nothing of.
func (f fiefAccess) FiefsHolding(ctx context.Context, r identity.FiefRecord) ([]identity.FiefLinks, error) {
	var (
		of  []fiefsapp.Access
		err error
	)
	switch r.Kind {
	case identity.FiefRecordFief:
		var one fiefsapp.Access
		one, err = f.store.AccessOf(ctx, fiefs.ID(r.ID))
		if errors.Is(err, fiefsapp.ErrUnknownFief) {
			return nil, nil
		}
		of = []fiefsapp.Access{one}
	case identity.FiefRecordThesis, identity.FiefRecordThesisVersion:
		of, err = f.store.AccessByThesis(ctx, r.ID)
	}
	if err == nil {
		err = f.follow(ctx, of)
	}
	if err != nil {
		return nil, fmt.Errorf("reading whose the fief is: %w", err)
	}
	return f.links(of, nil), nil
}

// AgentInstall implements fiefsapp.AgentInstalls. It is the one place that says which image an
// agent runs: what the owner signs, what an upgrade is seen by and whatever checks the version an
// agent runs all ask it.
func (f fiefAccess) AgentInstall(ctx context.Context, agent fiefsapp.AgentID) (fiefsapp.AgentInstall, error) {
	installed, err := f.plugins(ctx)
	return installed[string(agent)], err
}

// ThesisVersions returns the versions of its thesis that the fief follows or followed
// (executionapp.Sources).
func (f fiefAccess) ThesisVersions(ctx context.Context, fief fiefs.ID) ([]int, error) {
	a, err := f.store.AccessOf(ctx, fief)
	if err != nil {
		return nil, fmt.Errorf("reading the fief: %w", err)
	}
	of := []fiefsapp.Access{a}
	if err := f.follow(ctx, of); err != nil {
		return nil, err
	}
	return of[0].Followed, nil
}

// installs returns f as what tells the installs of the agents, nil outside a cluster, where nobody
// can say.
func (f fiefAccess) installs() *fiefAccess {
	if f.agents == nil {
		return nil
	}
	return &f
}

// now returns f with the installed plugins as the API server has them now.
func (f fiefAccess) now() fiefAccess {
	f.agents = f.live
	return f
}

// installed returns the UID of each plugin instance by its name, as plugins has them.
func (f fiefAccess) installed(ctx context.Context) (map[string]string, error) {
	of, err := f.plugins(ctx)
	out := make(map[string]string, len(of))
	for name := range of {
		out[name] = of[name].UID
	}
	return out, err
}

// plugins returns the install of each plugin instance by its name, without those being
// uninstalled. It fails while the plugins aren't known yet.
func (f fiefAccess) plugins(ctx context.Context) (map[string]fiefsapp.AgentInstall, error) {
	if f.agents == nil {
		return nil, nil //nolint:nilnil // no cluster, no agents
	}
	records, err := f.agents.InstalledPlugins(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading which agents are installed: %w", err)
	}
	out := make(map[string]fiefsapp.AgentInstall, len(records))
	for i := range records {
		if !records[i].Deleting {
			out[records[i].Instance] = fiefsapp.AgentInstall{UID: records[i].UID, Image: records[i].Running, At: records[i].CreatedAt}
		}
	}
	return out, nil
}

// links returns the links of the fiefs the model can hold. One it can't, such as a fief
// whose agent isn't named as a plugin instance is, is left out, so everything of it is
// refused and the others are written all the same.
func (f fiefAccess) links(of []fiefsapp.Access, installed map[string]string) []identity.FiefLinks {
	out := make([]identity.FiefLinks, 0, len(of))
	for i := range of {
		l := linksOf(&of[i], installed)
		if err := l.Validate(); err != nil {
			f.log.Warn("a fief that the authorization model can't hold; everything of it is refused", "fief", l.ID, "error", kernel.LogSafe(err, identity.ErrInvalidFief))
			continue
		}
		out = append(out, l)
	}
	return out
}

// follow has each fief say which versions of its thesis it follows and followed, as the theses
// are saved now.
func (f fiefAccess) follow(ctx context.Context, of []fiefsapp.Access) error {
	saved := map[string][]time.Time{}
	for i := range of {
		id := of[i].Thesis
		if _, read := saved[id]; !read {
			at, err := f.theses.SavedAt(ctx, id)
			if err != nil {
				return fmt.Errorf("which version of its thesis a fief follows: %w", err)
			}
			saved[id] = at
		}
		of[i].Follow(saved[id])
	}
	return nil
}

// current returns the links of the fiefs the model can hold. The error, with which the
// links are good all the same, is why the installed plugins couldn't be read when a leased
// fief needs them. The model then leaves the agents of the leased fiefs as they are, so
// none loses its fief because the core has just started, and everything else is right:
// whatever ended is over in it too.
func (f fiefAccess) current(ctx context.Context, of []fiefsapp.Access) ([]identity.FiefLinks, error) {
	if !slices.ContainsFunc(of, func(a fiefsapp.Access) bool { return a.Leased() }) {
		return f.links(of, nil), nil
	}
	installed, unread := f.installed(ctx)
	links := f.links(of, installed)
	if unread == nil {
		return links, nil
	}
	leased := make(map[string]identity.AgentID, len(of))
	for i := range of {
		if of[i].Leased() {
			leased[string(of[i].ID)] = identity.AgentID(of[i].Agent)
		}
	}
	for i := range links {
		agent, ok := leased[links[i].ID]
		if ok && agent.Validate() == nil {
			links[i].Agent, links[i].AgentUnread = agent, true
		}
	}
	return links, unread
}

// place writes the fief id to SpiceDB as it is stored when SpiceDB takes it. One the
// model can't hold it leaves to repair, which takes away what SpiceDB has of it. When only
// the installed plugins can't be read it writes the rest (current) and fails then.
func (f fiefAccess) place(ctx context.Context, proj identityapp.FiefProjector, id fiefs.ID) error {
	var unread error
	err := proj.PlaceFief(ctx, string(id), func(ctx context.Context) (identity.FiefLinks, error) {
		one, err := f.store.AccessOf(ctx, id)
		of := []fiefsapp.Access{one}
		if err == nil {
			err = f.follow(ctx, of)
		}
		if err != nil {
			return identity.FiefLinks{}, fmt.Errorf("reading whose the fief is: %w", err)
		}
		var links []identity.FiefLinks
		if links, unread = f.current(ctx, of); len(links) == 0 {
			return identity.FiefLinks{}, identity.ErrInvalidFief
		}
		return links[0], nil
	})
	if errors.Is(err, identity.ErrInvalidFief) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("passing the fief on: %w", err)
	}
	return unread
}

// onUninstall returns what the core does when a plugin instance is uninstalled: take its
// fiefs away at once, since another may get its name. When that fails, run's next repair
// does it, and by the time each instance was installed it also finds one that was replaced
// unseen.
func (f fiefAccess) onUninstall(ctx context.Context, az authorization) func(instance string) {
	return func(instance string) {
		call, cancel := context.WithTimeout(context.WithoutCancel(ctx), grantsCallTimeout)
		defer cancel()
		if err := f.repair(call, az); err != nil {
			f.log.Warn("the fiefs of an uninstalled plugin could not be taken from it; the next repair does", "plugin", instance,
				"error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded, errModelPending))
		}
	}
}

// run keeps SpiceDB in step with every fief until ctx ends. With the policy, which
// reads the fiefs themselves, there is nothing to do.
func (f fiefAccess) run(ctx context.Context, az authorization) {
	if az.syncer == nil {
		return
	}
	keepInStep(ctx, modelRepairEvery, modelRetryEvery, "SpiceDB's fiefs", func(ctx context.Context) error { return f.repair(ctx, az) }, f.log)
}

// repair makes SpiceDB hold exactly the fiefs there are. When only the installed plugins
// can't be read it repairs the rest (current) and fails then.
func (f fiefAccess) repair(ctx context.Context, az authorization) error {
	if err := az.modelReady(); err != nil {
		return err
	}
	s, err := az.spicedbSyncer()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, reconcileTimeout)
	defer cancel()
	var unread error
	err = s.ReconcileFiefs(ctx, func(ctx context.Context) ([]identity.FiefLinks, error) {
		of, readErr := f.store.AccessOfAll(ctx)
		if readErr == nil {
			readErr = f.follow(ctx, of)
		}
		if readErr != nil {
			return nil, fmt.Errorf("reading the fiefs: %w", readErr)
		}
		var links []identity.FiefLinks
		links, unread = f.current(ctx, of)
		return links, nil
	})
	if err != nil {
		return err //nolint:wrapcheck // the syncer says what failed
	}
	return unread
}

const (
	// fiefAccessQueue is the River queue of the jobs that write a fief to SpiceDB.
	fiefAccessQueue = "fief_access"
	// fiefAccessAttempts is how often such a job tries: a minute later fiefAccess.run
	// has written what it couldn't.
	fiefAccessAttempts = 3
)

// placeFiefArgs is the River job that writes one fief to SpiceDB.
type placeFiefArgs struct {
	Fief string `json:"fief"`
}

// Kind names the job kind.
func (placeFiefArgs) Kind() string { return "identity.place_fief" }

// InsertOpts puts the job on its own queue.
func (placeFiefArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: fiefAccessQueue, MaxAttempts: fiefAccessAttempts}
}

// fiefPlacing is a fiefsapp.Outbox that also has each fief whose lifecycle a change moved
// written to SpiceDB: the job is enqueued in the change's transaction, so it runs once
// that has committed and never for one that hasn't, and no change, a kill least of all,
// waits for SpiceDB.
type fiefPlacing struct {
	next fiefsapp.Outbox
	// insert is nil with the policy, which reads the fiefs themselves.
	insert *river.Client[pgx.Tx]
}

var _ fiefsapp.Outbox = fiefPlacing{}

// Enqueue passes the events on and enqueues the jobs of theirs.
func (o fiefPlacing) Enqueue(ctx context.Context, events []fiefsapp.Event) error {
	if err := o.next.Enqueue(ctx, events); err != nil {
		return fmt.Errorf("passing the events on: %w", err)
	}
	if o.insert == nil {
		return nil
	}
	tx, ok := txOf(ctx)
	if !ok {
		return ErrNoChangeTx
	}
	seen := map[fiefs.ID]bool{}
	for i := range events {
		id := events[i].Fief
		if id == "" || seen[id] || !strings.HasPrefix(events[i].Kind, "fief.") {
			continue
		}
		seen[id] = true
		if _, err := o.insert.InsertTx(ctx, tx.Tx, placeFiefArgs{Fief: string(id)}, nil); err != nil {
			return fmt.Errorf("enqueuing the fief for the authorization model: %w", err)
		}
	}
	return nil
}

// thesisPlacing is the draft theses' Auditor that also has each leased fief of an edited thesis
// written to SpiceDB, by a job in the edit's transaction: from then on the fief follows the new
// version, and its agent may read that one.
type thesisPlacing struct {
	next  thesisapp.Auditor
	fiefs fiefsapp.AccessStore
	// insert is nil with the policy, which reads the fiefs themselves.
	insert *river.Client[pgx.Tx]
}

var _ thesisapp.Auditor = thesisPlacing{}

// RecordChange passes the change on and enqueues the jobs.
func (p thesisPlacing) RecordChange(ctx context.Context, c *thesisapp.Change) error {
	if err := p.next.RecordChange(ctx, c); err != nil {
		return fmt.Errorf("passing the change of a thesis on: %w", err)
	}
	if p.insert == nil || !c.Edited {
		return nil
	}
	tx, ok := txOf(ctx)
	if !ok {
		return ErrNoChangeTx
	}
	of, err := p.fiefs.AccessByThesis(ctx, c.Thesis)
	if err != nil {
		return fmt.Errorf("reading the fiefs of a thesis: %w", err)
	}
	for i := range of {
		if !of[i].Leased() {
			continue
		}
		if _, err := p.insert.InsertTx(ctx, tx.Tx, placeFiefArgs{Fief: string(of[i].ID)}, nil); err != nil {
			return fmt.Errorf("enqueuing the fief for the authorization model: %w", err)
		}
	}
	return nil
}

// fiefPlacer writes the fiefs of the jobs to SpiceDB.
type fiefPlacer struct {
	river.WorkerDefaults[placeFiefArgs]

	access fiefAccess
	az     authorization
}

// Work writes the job's fief as it is by now, so jobs may run in any order.
func (w *fiefPlacer) Work(ctx context.Context, job *river.Job[placeFiefArgs]) error {
	s, err := w.az.spicedbSyncer()
	if err != nil {
		return fmt.Errorf("placing a fief: %w", err)
	}
	return w.access.place(ctx, s, fiefs.ID(job.Args.Fief))
}

// fiefAccessJob is the River job that writes changed fiefs to SpiceDB, one at a time.
func fiefAccessJob(f fiefAccess, az authorization) valuationpg.Job {
	return valuationpg.Job{
		Queue: fiefAccessQueue, MaxWorkers: 1,
		Register: func(w *river.Workers) error { return river.AddWorkerSafely(w, &fiefPlacer{access: f, az: az}) },
	}
}
