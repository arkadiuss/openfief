package spicedb

import (
	"context"
	"fmt"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"

	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
)

// The relations of a thesis grant in authz/schema.zed.
const (
	relThesisViewer = "thesis_viewer"
	relThesisReader = "thesis_reader"
)

// Theses returns the projector of the thesis grants, which writes relations of
// their own: it never touches what a grant of an account gives.
func (s *Syncer) Theses() ThesisSyncer { return ThesisSyncer{s} }

// ThesisSyncer is identityapp.GrantProjector over the thesis grants.
type ThesisSyncer struct{ s *Syncer }

var _ identityapp.GrantProjector = ThesisSyncer{}

// ProjectGrants writes the relationship of each thesis grant. It is idempotent.
func (t ThesisSyncer) ProjectGrants(ctx context.Context, grants []identity.Grant) error {
	tuples, err := thesisTuples(grants)
	if err != nil {
		return fmt.Errorf("writing thesis grants to SpiceDB: %w", err)
	}
	if err := t.s.lock(ctx); err != nil {
		return fmt.Errorf("writing thesis grants to SpiceDB: %w", err)
	}
	defer t.s.unlock()
	if err := t.s.write(ctx, tuples, nil); err != nil {
		return fmt.Errorf("writing thesis grants to SpiceDB: %w", err)
	}
	return nil
}

// UnprojectGrants removes the relationship of each thesis grant. It is
// idempotent.
func (t ThesisSyncer) UnprojectGrants(ctx context.Context, grants []identity.Grant) error {
	tuples, err := thesisTuples(grants)
	if err != nil {
		return fmt.Errorf("removing thesis grants from SpiceDB: %w", err)
	}
	if err := t.s.lock(ctx); err != nil {
		return fmt.Errorf("removing thesis grants from SpiceDB: %w", err)
	}
	defer t.s.unlock()
	if err := t.s.write(ctx, nil, tuples); err != nil {
		return fmt.Errorf("removing thesis grants from SpiceDB: %w", err)
	}
	return nil
}

// ReconcileThesisGrants makes SpiceDB hold exactly the thesis grants load returns
// and, with demo, the one that gives a demo's sessions every thesis: nobody has a thesis
// without a grant, so demo is only for a grant the owner gave them. It needs the model in place,
// which Reconcile writes, so it runs after that; load runs under the Syncer's
// lock, as Reconcile's does.
func (s *Syncer) ReconcileThesisGrants(ctx context.Context, demo bool, load func(context.Context) ([]identity.Grant, error)) error {
	if err := s.lock(ctx); err != nil {
		return fmt.Errorf("reconciling the thesis grants in SpiceDB: %w", err)
	}
	defer s.unlock()
	err := s.converge(ctx, func(ctx context.Context) ([]Tuple, error) {
		grants, err := load(ctx)
		if err != nil {
			return nil, fmt.Errorf("loading them: %w", err)
		}
		want, err := thesisTuples(grants)
		if err != nil || !demo {
			return want, err
		}
		return append(want, Tuple{Resource: ref(typeHousehold, householdID), Relation: relThesisReader, Subject: ref(typeDemoSession, wildcardID)}), nil
	}, []*v1.RelationshipFilter{
		{ResourceType: typeAccount, OptionalRelation: relThesisViewer},
		{ResourceType: typeSleeve, OptionalRelation: relThesisViewer},
		{ResourceType: typeHousehold, OptionalRelation: relThesisReader},
	})
	if err != nil {
		return fmt.Errorf("reconciling the thesis grants in SpiceDB: %w", err)
	}
	return nil
}

// thesisTuples returns the relationship of each thesis grant: the holder and the
// target of a grant's (grantTuple), in the relation of the theses.
func thesisTuples(grants []identity.Grant) ([]Tuple, error) {
	out, err := grantTuples(grants)
	if err != nil {
		return nil, err
	}
	for i := range out {
		switch out[i].Relation {
		case relViewer:
			out[i].Relation = relThesisViewer
		case relReader:
			out[i].Relation = relThesisReader
		default:
			return nil, fmt.Errorf("a grant by %s: %w", out[i].Relation, errUnknownKind)
		}
	}
	return out, nil
}
