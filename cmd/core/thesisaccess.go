package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
)

// thesisProjector passes thesis grants on to SpiceDB, once its key is there.
type thesisProjector struct{ az authorization }

var _ identityapp.GrantProjector = thesisProjector{}

// ProjectGrants implements identityapp.GrantProjector.
func (p thesisProjector) ProjectGrants(ctx context.Context, grants []identity.Grant) error {
	s, err := p.az.spicedbSyncer()
	if err != nil {
		return err
	}
	return s.Theses().ProjectGrants(ctx, grants) //nolint:wrapcheck // the syncer says which write failed
}

// UnprojectGrants implements identityapp.GrantProjector.
func (p thesisProjector) UnprojectGrants(ctx context.Context, grants []identity.Grant) error {
	s, err := p.az.spicedbSyncer()
	if err != nil {
		return err
	}
	return s.Theses().UnprojectGrants(ctx, grants) //nolint:wrapcheck // the syncer says which write failed
}

// newThesisGrants returns the use cases of the thesis grants over store, with holders and
// targets looked up in dir as the grants' are, passing each change on to SpiceDB, and to
// nothing with the policy. Only the run that plays the demo's history calls Create, for the
// demo's visitors: no page gives a thesis grant.
func newThesisGrants(store *identitypg.Store, demo identityapp.DemoMarker, dir identityapp.Directory, az authorization, now func() time.Time) *identityapp.ThesisGrants {
	var proj identityapp.GrantProjector
	if az.syncer != nil {
		proj = thesisProjector{az}
	}
	return identityapp.NewThesisGrants(store, identityapp.NewTokens(store, now, nil), dir, store, proj, now).WithDemo(demo).WithRepair(az.fellBehind)
}

// heldTheses reads the thesis grants, for the policy: SpiceDB holds them itself.
type heldTheses struct{ store *identitypg.Store }

var _ identityapp.GrantReader = heldTheses{}

// Grants implements identityapp.GrantReader.
func (h heldTheses) Grants(ctx context.Context, m identity.GrantMatch, inForceOnly bool) ([]identity.Grant, error) {
	return h.store.ThesisGrants(ctx, m, inForceOnly) //nolint:wrapcheck // the store says what it did
}

// startTheses ends, at start, the thesis grants whose holder or target went while the core
// was down, and makes SpiceDB hold exactly the others, again until that succeeded. After it
// the repair of the accounts' grants does the same for these (repairTheses). View plugins are
// kept out until then (grantsSwept).
func (a *access) startTheses(ctx context.Context, log *slog.Logger) {
	keepInStep(ctx, 0, grantsRetryUnknown, "the thesis grants", func(ctx context.Context) error {
		if err := a.modelReady(); err != nil {
			return err
		}
		if err := pluginsRead(ctx, a.grants); err != nil {
			return err
		}
		if err := a.sweepTheses(log)(ctx); err != nil && !errors.Is(err, identityapp.ErrGrantNotProjected) {
			return err
		}
		if err := a.reconcileTheses(ctx); err != nil {
			return err
		}
		a.swept.theses.Store(true)
		return nil
	}, log)
}

// repairTheses returns r repairing the thesis grants after the accounts': an account, a
// sleeve or a plugin that is deleted takes its thesis grants with it at once
// (grantCleanup, grantsOnUninstall), since another may get its name, and a token or a
// viewer that is revoked too (Grants.WithTheses); when SpiceDB failed then, a sweep ends
// them before anything is written again.
func (a *access) repairTheses(r repair, log *slog.Logger) repair {
	r.sweep = sweepBoth(r.sweep, a.sweepTheses(log))
	if r.reconcile != nil {
		r.reconcile = inTurn(r.reconcile, a.reconcileTheses)
	}
	return r
}

// sweepBoth returns a sweep of both, whatever becomes of the first. When either left a
// grant in the table, that is the error; one wrapping ErrGrantNotProjected says that
// neither did (Grants.Sweep).
func sweepBoth(first, second func(context.Context) error) func(context.Context) error {
	return func(ctx context.Context) error {
		var left, unsettled error
		for _, sweep := range []func(context.Context) error{first, second} {
			if err := sweep(ctx); errors.Is(err, identityapp.ErrGrantNotProjected) {
				unsettled = err
			} else if err != nil {
				left = errors.Join(left, err)
			}
		}
		if left != nil {
			return left
		}
		return unsettled
	}
}

// inTurn returns first and then, when that succeeded, second.
func inTurn(first, second func(context.Context) error) func(context.Context) error {
	return func(ctx context.Context) error {
		if err := first(ctx); err != nil {
			return err
		}
		return second(ctx)
	}
}

// sweepTheses returns the sweep of the thesis grants whose holder or target is gone.
func (a *access) sweepTheses(log *slog.Logger) func(context.Context) error {
	return func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(ctx, reconcileTimeout)
		defer cancel()
		ended, err := a.theses.Sweep(ctx, systemActor())
		if ended > 0 {
			log.Info("ended the thesis grants of holders and targets that are gone", "grants", ended)
		}
		if err != nil {
			return fmt.Errorf("the sweep of the thesis grants: %w", err)
		}
		return nil
	}
}

// reconcileTheses makes SpiceDB hold exactly the thesis grants in force; with the policy
// there is nothing to do.
func (a *access) reconcileTheses(ctx context.Context) error {
	if a.syncer == nil {
		return nil
	}
	s, err := a.spicedbSyncer()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, reconcileTimeout)
	defer cancel()
	return s.ReconcileThesisGrants(ctx, a.theses.InForce) //nolint:wrapcheck // the syncer says what failed
}
