package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/spicedb"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// What a core under SpiceDB says while it is not ready (D-164): an owner who
// upgraded without SpiceDB's database objects (install step 5), or whose
// Secret is missing, reads in /readyz and in the log exactly what is missing,
// by name, never a bare "not ready".
const (
	// initJobLabel is the label of the install's Job that creates
	// SpiceDB's Secrets (deploy/spicedb/secrets.yaml, D-216).
	initJobLabel = "app.kubernetes.io/name=openfief-init-credentials"
	// spicedbDatabaseName is SpiceDB's own database in the openfief-db
	// cluster, which its role owns (deploy/database/spicedb-database.yaml).
	spicedbDatabaseName = "spicedb"
	// schemaPending is what a core waits for once it has the key: SpiceDB
	// answering, with its schema written.
	schemaPending = "waiting for SpiceDB to answer and take its schema"
	// storeCheckTimeout bounds the database query a diagnosis makes.
	storeCheckTimeout = 2 * time.Second
	// demoPollEvery is how often a demo core reads its accounts to see
	// whether the demo's loader changed them (followDemo).
	demoPollEvery = 15 * time.Second
	// reconcileEvery is how often a core reconciles SpiceDB again although
	// nothing failed, as a backstop (followTables, followDemo).
	reconcileEvery = 5 * time.Minute
	// reconcileAfter is how long after a change that may not have reached
	// SpiceDB the reconcile follows, and how often it is tried again: longer
	// than a call to SpiceDB takes, so one that timed out has landed by then.
	reconcileAfter = 15 * time.Second
)

// keyPendingReason says that the core waits for SpiceDB's preshared key, in
// file, naming the Secret it comes from and what creates it.
func keyPendingReason(file string) string {
	return fmt.Sprintf("waiting for SpiceDB's preshared key: the Secret %s is not in %s yet; "+
		"the install's credentials Job (label %s) creates it, and every authorization check is refused until it is there",
		identity.PresharedKeyName, file, initJobLabel)
}

// schemaPendingReason says that the core waits for SpiceDB, with why's
// reason when an attempt has failed.
func schemaPendingReason(why *atomic.Pointer[string]) string {
	if why != nil {
		if r := why.Load(); r != nil && *r != "" {
			return schemaPending + ": " + *r
		}
	}
	return schemaPending
}

// spicedbStore is what the core's database says of SpiceDB's own role and
// database in the same cluster.
type spicedbStore struct {
	// role and database are whether the role spicedb and the database
	// spicedb exist.
	role, database bool
}

// rowQuerier is the query the diagnosis runs: *pgxpool.Pool has it.
type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// readSpiceDBStore asks the database whether SpiceDB's role and database
// exist. Every role may read pg_roles and pg_database, so the core's own
// role asks without a right of its own, and reads nothing of SpiceDB's.
func readSpiceDBStore(ctx context.Context, q rowQuerier) (spicedbStore, error) {
	ctx, cancel := context.WithTimeout(ctx, storeCheckTimeout)
	defer cancel()
	var s spicedbStore
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = $1),
		EXISTS (SELECT FROM pg_catalog.pg_database WHERE datname = $2)`,
		identity.RoleUser, spicedbDatabaseName).Scan(&s.role, &s.database)
	if err != nil {
		return spicedbStore{}, fmt.Errorf("asking for SpiceDB's role and database: %w", err)
	}
	return s, nil
}

// spicedbWaitReason says why a reconcile of SpiceDB at endpoint failed with
// a call that ended with code, given what the database said of SpiceDB's
// role and database (storeErr when it could not be asked): what is missing,
// by name, and where it comes from. It never quotes the error.
func spicedbWaitReason(endpoint string, code codes.Code, store spicedbStore, storeErr error) string {
	if storeErr == nil && (!store.role || !store.database) {
		var missing []string
		if !store.role {
			missing = append(missing, "no role "+identity.RoleUser)
		}
		if !store.database {
			missing = append(missing, "no database "+spicedbDatabaseName)
		}
		return fmt.Sprintf("the openfief-db cluster has %s yet: add the managed role %s and the Database %s of the release's "+
			"database file to yours and apply it (install step 5); CloudNativePG creates the role once the Secret %s exists",
			strings.Join(missing, " and "), identity.RoleUser, spicedbDatabaseName, identity.RoleAuthName)
	}
	if code == codes.Unauthenticated || code == codes.PermissionDenied {
		return fmt.Sprintf("SpiceDB at %s refuses the core's preshared key: SpiceDB and the core read different keys of the Secret %s; "+
			"restart SpiceDB, then the core", endpoint, identity.PresharedKeyName)
	}
	if storeErr != nil {
		return fmt.Sprintf("SpiceDB at %s has not answered, and the database could not be asked whether it has SpiceDB's role %s and database %s",
			endpoint, identity.RoleUser, spicedbDatabaseName)
	}
	return fmt.Sprintf("SpiceDB at %s has not answered; the openfief-db cluster has its role and database %s, "+
		"so check that the Deployment openfief-spicedb is ready and that the Secret %s exists",
		endpoint, spicedbDatabaseName, identity.RoleAuthName)
}

// spicedbDiagnosis returns the authorization's diagnose for SpiceDB at
// endpoint over the core's database q: it asks the database for SpiceDB's
// role and database, and reads the gRPC code of the failed call.
func spicedbDiagnosis(q rowQuerier, endpoint string) func(context.Context, error) string {
	return func(ctx context.Context, err error) string {
		store, storeErr := readSpiceDBStore(ctx, q)
		if errors.Is(err, context.Canceled) && ctx.Err() != nil {
			return "the core is shutting down"
		}
		return spicedbWaitReason(endpoint, status.Code(err), store, storeErr)
	}
}

// repair is how a core brings SpiceDB back in step with its tables after the start: a
// reconcile, and before it a sweep of the grants whose holder or target is gone, once
// something may not have reached SpiceDB (fellBehind). The end of a deleted sleeve's
// grants is such a change: when it failed, the table still holds them, a reconcile alone
// would write them to SpiceDB again, and a sleeve made later under the same name would
// inherit them.
//
// The sweep runs for such a mark alone, never because time passed or a reconcile failed: it
// ends grants for good, so over a database that is being restored it would end those whose
// holders and targets are still to come.
//
// run repairs what was marked before it; due, or whoever reads the marks, says that.
type repair struct {
	start *startState
	sweep func(context.Context) error
	// reconcile is nil with the policy, which reads the tables themselves.
	reconcile func(context.Context) error
	// marked is set from a mark until a sweep succeeded.
	marked bool
}

// due reports whether something was marked and is not repaired yet.
func (r *repair) due() bool {
	select {
	case <-r.start.behind:
		r.marked = true
	default:
	}
	return r.marked
}

// run repairs once. A grant that the sweep couldn't end in the table keeps the reconcile
// from running, which could give it back; the next run sweeps again. A sweep that failed
// in SpiceDB alone (ErrGrantNotProjected) keeps nothing from running: the reconcile takes
// from SpiceDB what the table has ended, and it alone writes the schema a SpiceDB that was
// replaced lacks.
func (r *repair) run(ctx context.Context) error {
	if r.marked {
		if err := r.sweep(ctx); err != nil && !errors.Is(err, identityapp.ErrGrantNotProjected) {
			return err
		}
		r.marked = false
	}
	if r.reconcile == nil {
		return nil
	}
	return r.reconcile(ctx)
}

// followDemo keeps a demo core's SpiceDB in step with the accounts the
// demo's loader (cmd/demo-seed) writes. The loader drops and loads the ledger
// and the portfolio again next to a running core, which learns of no account
// it writes, so a start's reconcile that ran in between left SpiceDB without
// them and every demo session viewing nothing. Once the start's reconcile has
// succeeded, followDemo reads what SpiceDB must hold every poll and
// reconciles when the accounts or their sleeves differ from those it last
// reconciled, skipping an empty ledger, which on a demo is only the moment
// between the loader's drop and its accounts; and it reconciles every sweep,
// and at the poll after a change that may not have reached SpiceDB (repair),
// whatever it read. One that failed, or that an empty ledger put off, follows at the next
// poll. The loader saves its accounts one at a time, so a repair, whose sweep would end the
// grants of those still to come, waits until two looks in a row read the same placements.
// A failure is logged as a warning without
// any credential; it stops when ctx ends.
func (az authorization) followDemo(ctx context.Context, load func(context.Context) (spicedb.Desired, error),
	r repair, poll, sweep time.Duration, log *slog.Logger,
) {
	pollT, sweepT := time.NewTicker(poll), time.NewTicker(sweep)
	defer pollT.Stop()
	defer sweepT.Stop()
	d := demoFollower{repair: r, load: load, log: log}
	for {
		select {
		case <-ctx.Done():
			return
		case <-pollT.C:
		case <-sweepT.C:
			d.force = true
		}
		if az.start.done.Load() { // until then the start's reconcile is retrying on its own
			d.step(ctx)
		}
	}
}

// followTables keeps SpiceDB in step with the core's tables once the start's
// reconcile has succeeded, as any core but a demo's needs: it repairs (repair) every
// so often, for what another process wrote or a crash lost, and shortly after a
// change that may not have reached SpiceDB (fellBehind), again until that
// succeeds. A reconcile that finds nothing to do reads the tables and SpiceDB once
// and writes nothing. The first failure is logged as a warning without any credential,
// then one every so often with how many there were, and the success after them. It
// stops when ctx ends.
//
// after counts from the first such change, so that changes in a row don't put the repair
// off. One that is marked while it counts is repaired once more, after as long again: its
// call to SpiceDB, when it timed out, may land after the first repair.
func (az authorization) followTables(ctx context.Context, r repair, every, after time.Duration, log *slog.Logger) {
	t := time.NewTicker(every)
	defer t.Stop()
	logged := reporting(&r, every, log)
	next := repairTimer{after: after}
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if next.takes(r.due) {
				continue
			}
		case <-next.c:
		case <-az.start.behind:
			r.marked = true
			next.mark()
			continue
		}
		if !az.start.done.Load() { // until then the start's reconcile is retrying on its own
			next.restart(r.due())
			continue
		}
		err := r.run(ctx)
		r.marked = r.marked || next.more
		next.restart(err != nil || next.more)
		logged.report(ctx, err)
	}
}

// repairTimer says when followTables repairs next.
type repairTimer struct {
	after time.Duration
	// c is set while something is still to repair.
	c <-chan time.Time
	// more is whether something was marked while c was set.
	more bool
}

// mark notes a change that may not have reached SpiceDB, without putting off what is due.
func (t *repairTimer) mark() {
	if t.c != nil {
		t.more = true
		return
	}
	t.c = time.After(t.after)
}

// takes reports whether the repair that is due takes the place of a reconcile because time
// passed. A change that was marked by then, though nobody has read the mark yet, makes one
// due: a reconcile alone wouldn't sweep.
func (t *repairTimer) takes(due func() bool) bool {
	if t.c == nil && due() {
		t.mark()
	}
	return t.c != nil
}

// restart sets the timer anew when something is due, and stops it otherwise.
func (t *repairTimer) restart(due bool) {
	t.c, t.more = nil, false
	if due {
		t.c = time.After(t.after)
	}
}

// repeated logs how the reconciles of followTables end.
type repeated struct {
	log   *slog.Logger
	every time.Duration // at most how often failures in a row are logged
	// failed and again say that one failed and that one succeeded after it.
	failed, again string

	failures int
	warned   time.Time
}

// reporting returns what logs how the repairs of r end: with the policy they only end the
// grants of what is gone.
func reporting(r *repair, every time.Duration, log *slog.Logger) repeated {
	if r.reconcile == nil {
		return repeated{log: log, every: every, failed: "the grants of what is gone could not be ended; retrying", again: "the grants of what is gone are ended"}
	}
	return repeated{
		log: log, every: every,
		failed: "SpiceDB could not be reconciled with the core's tables; retrying", again: "SpiceDB is reconciled with the core's tables again",
	}
}

// report logs err, how a reconcile failed: the first in a row, and then one each r.every,
// with how many there were. It logs the success after them, and no other, and nothing once
// ctx has ended.
func (r *repeated) report(ctx context.Context, err error) {
	if ctx.Err() != nil {
		return
	}
	if err == nil {
		if r.failures > 0 {
			r.log.Info(r.again, "failures", r.failures)
		}
		r.failures = 0
		return
	}
	r.failures++
	if r.failures > 1 && time.Since(r.warned) < r.every {
		return
	}
	r.warned = time.Now()
	r.log.Warn(r.failed, "failures", r.failures,
		"error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded, spicedb.ErrInvalidID, spicedb.ErrUnsettled))
}

// demoFollower is what followDemo keeps between its looks.
type demoFollower struct {
	repair

	load func(context.Context) (spicedb.Desired, error)
	log  *slog.Logger
	// last are the placements last reconciled, and seen those of the look before.
	last, seen string
	// force is set until a reconcile succeeded that is due whatever was read.
	force bool
}

// step is one look: it reconciles when what it read differs from what it last reconciled,
// or when one is due anyway.
func (f *demoFollower) step(ctx context.Context) {
	due := f.due() || f.force
	lctx, cancel := context.WithTimeout(ctx, reconcileTimeout)
	defer cancel()
	d, err := f.load(lctx)
	if err != nil || len(d.Accounts) == 0 {
		f.seen = ""
		return // the loader is between its drop and its accounts; the next poll sees them
	}
	placed := placements(&d)
	still := placed == f.seen
	f.seen = placed
	if (f.marked && !still) || (placed == f.last && !due) {
		return
	}
	if err := f.run(ctx); err != nil {
		f.log.Warn("the reconcile of the demo's accounts failed; retrying at the next poll",
			"error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded, spicedb.ErrInvalidID, spicedb.ErrUnsettled))
		// What is due stays so, also when the sweep before the reconcile did succeed.
		f.force = f.force || due
		return
	}
	f.last, f.force = placed, false
}

// placements returns d's accounts and the sleeve each is in, in one string
// that is equal for equal sets, whatever their order.
func placements(d *spicedb.Desired) string {
	lines := make([]string, 0, len(d.Accounts))
	for _, a := range d.Accounts {
		lines = append(lines, a+"\x00"+d.Sleeves[a])
	}
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}
