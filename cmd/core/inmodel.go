package main

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/spicedb"
	"github.com/arkadiuss/openfief/internal/kernel"
)

const (
	// modelRepairEvery is how often the core makes SpiceDB hold again what it stores
	// of the fiefs, whatever an outage or a crash lost.
	modelRepairEvery = time.Minute
	// modelRetryEvery is how soon it tries again when that failed, or SpiceDB has not
	// taken the model yet.
	modelRetryEvery = 10 * time.Second
)

var (
	// errModelPending reports that the start's reconcile has not written the model yet,
	// which its own log and readiness say why.
	errModelPending = errors.New("SpiceDB has not taken the model yet")
	// errNoSyncer reports a core that writes nothing to SpiceDB.
	errNoSyncer = errors.New("this core has no SpiceDB to write to")
)

// spicedbSyncer returns SpiceDB's syncer: errSpiceDBKeyPending until the key is there,
// and errNoSyncer with the policy.
func (az authorization) spicedbSyncer() (*spicedb.Syncer, error) {
	switch s := az.syncer.(type) {
	case *spicedb.Syncer:
		return s, nil
	case gatedSyncer:
		return s.syncer()
	}
	return nil, errNoSyncer
}

// modelReady returns nil once SpiceDB holds the model, which the start's reconcile
// writes, and errModelPending until then.
func (az authorization) modelReady() error {
	if az.waiting() != "" {
		return errModelPending
	}
	return nil
}

// keepInStep runs step at once and then every `every`, or after retry when it failed,
// until ctx ends, or until it succeeded once when every is 0. It logs, as what, that step
// began to fail and that it works again, and nothing in between or while the model is
// pending or the installed plugins aren't read yet.
func keepInStep(ctx context.Context, every, retry time.Duration, what string, step func(context.Context) error, log *slog.Logger) {
	failing := false
	for {
		err := step(ctx)
		wait := every
		switch {
		case err == nil && failing:
			failing = false
			log.Info("in step again with what the core stores", "what", what)
		case err != nil:
			wait = retry
			if !failing && ctx.Err() == nil && !pending(err) {
				failing = true
				log.Warn("could not be brought in step with what the core stores; retrying", "what", what, "error",
					kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded, identity.ErrInvalidGrant, identity.ErrInvalidFief, identityapp.ErrDirectoryUnknown))
			}
		}
		if wait == 0 || !paused(ctx, wait) {
			return
		}
	}
}

// pending reports whether err says only that the core has just started: the model isn't
// written or the installed plugins aren't read yet.
func pending(err error) bool {
	return errors.Is(err, errModelPending) || errors.Is(err, identityapp.ErrDirectoryUnknown)
}

// paused waits for d and reports whether ctx is still running then.
func paused(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return ctx.Err() == nil
	}
}
