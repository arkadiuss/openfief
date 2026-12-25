package spicedb

import (
	"context"
	"errors"
	"fmt"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"

	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
)

// The object types, relations and permissions of a fief's records in
// authz/schema.zed.
const (
	typeAgent  = "agent"
	typeFief   = "fief"
	typeThesis = "thesis"

	relAgent   = "agent"
	relFief    = "fief"
	relAccount = "account"

	// permAct is what the agent a fief is leased to may do on it and its thesis.
	permAct = "act"
)

// probeID is the fief and the agent AgentsEnforced asks about; no fief has this
// ID.
const probeID = "ping"

// fiefRelations is how many relationships a fief has at most: its household, its
// agent, its account, and its thesis's.
const fiefRelations = 4

var (
	_ identityapp.FiefAuthorizer = (*Authorizer)(nil)
	_ identityapp.FiefProjector  = (*Syncer)(nil)
)

// AgentsEnforced implements identityapp.FiefAuthorizer: SpiceDB enforces an
// agent's rights while it answers a check of them, which it does only with the
// model that knows agents in place.
func (z *Authorizer) AgentsEnforced(ctx context.Context) error {
	_, err := z.check(ctx, &v1.ObjectReference{ObjectType: typeFief, ObjectId: probeID}, permAct, &v1.ObjectReference{ObjectType: typeAgent, ObjectId: probeID})
	if err != nil {
		return fmt.Errorf("asking SpiceDB for agents' rights: %w", err)
	}
	return nil
}

// AgentMayAct implements identityapp.FiefAuthorizer.
func (z *Authorizer) AgentMayAct(ctx context.Context, agent identity.AgentID, r identity.FiefRecord) (bool, error) {
	if err := agent.Validate(); err != nil {
		return false, fmt.Errorf("authorizing an agent: %w", err)
	}
	on, err := recordObject(r)
	if err != nil {
		return false, fmt.Errorf("authorizing an agent: %w", err)
	}
	return z.check(ctx, on, permAct, &v1.ObjectReference{ObjectType: typeAgent, ObjectId: string(agent)})
}

// MayOnFief implements identityapp.FiefAuthorizer. A caller that is no holder,
// or an action that is none, may do nothing, with no call to SpiceDB.
func (z *Authorizer) MayOnFief(ctx context.Context, c identity.Caller, a identity.FiefAction, r identity.FiefRecord) (bool, error) {
	if a < identity.FiefActionChange || a > identity.FiefActionViewThesis {
		return false, nil
	}
	on, err := recordObject(r)
	if err != nil {
		return false, fmt.Errorf("authorizing %s of a fief: %w", a, err)
	}
	subj, err := subject(c)
	if errors.Is(err, ErrUnknownHolder) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("authorizing %s of a fief: %w", a, err)
	}
	return z.check(ctx, on, fiefPermission(a, r), subj.GetObject())
}

// fiefPermission returns the permission of r's definition that is a: a thesis has
// one of reading it.
func fiefPermission(a identity.FiefAction, r identity.FiefRecord) string {
	if r.Kind == identity.FiefRecordThesis && a == identity.FiefActionViewThesis {
		a = identity.FiefActionView
	}
	return a.String()
}

// check asks SpiceDB whether who has permission on on. Any error is a refusal.
func (z *Authorizer) check(ctx context.Context, on *v1.ObjectReference, permission string, who *v1.ObjectReference) (bool, error) {
	parent := ctx
	ctx, cancel := context.WithTimeout(ctx, z.timeout)
	defer cancel()
	resp, err := z.perms.CheckPermission(ctx, &v1.CheckPermissionRequest{
		Consistency: fullyConsistent(), Resource: on, Permission: permission, Subject: &v1.SubjectReference{Object: who},
	})
	if err != nil {
		return false, unavailable(parent, fmt.Errorf("checking %s of a %s in SpiceDB: %w", permission, on.GetObjectType(), err))
	}
	return resp.GetPermissionship() == v1.CheckPermissionResponse_PERMISSIONSHIP_HAS_PERMISSION, nil
}

// recordObject returns r as SpiceDB's object.
func recordObject(r identity.FiefRecord) (*v1.ObjectReference, error) {
	if err := r.Validate(); err != nil {
		return nil, err //nolint:wrapcheck // the caller says what it was authorizing
	}
	id, err := ObjectID(r.ID)
	if err != nil {
		return nil, err
	}
	typ := typeFief
	if r.Kind == identity.FiefRecordThesis {
		typ = typeThesis
	}
	return &v1.ObjectReference{ObjectType: typ, ObjectId: id}, nil
}

// fiefTuples returns the relationships of l's fief: its household, whose owner
// changes it, the agent it is leased to while it is, the thesis it is for, and
// the account it is in, if any.
func fiefTuples(l identity.FiefLinks) ([]Tuple, error) {
	if err := l.Validate(); err != nil {
		return nil, err //nolint:wrapcheck // the caller says which fief's
	}
	id, err := ObjectID(l.ID)
	if err != nil {
		return nil, err
	}
	thesis, err := ObjectID(l.Thesis)
	if err != nil {
		return nil, err
	}
	fief := ref(typeFief, id)
	out := make([]Tuple, 0, fiefRelations)
	out = append(out,
		Tuple{Resource: fief, Relation: relHousehold, Subject: ref(typeHousehold, householdID)},
		Tuple{Resource: ref(typeThesis, thesis), Relation: relFief, Subject: fief})
	if l.Agent != "" {
		out = append(out, Tuple{Resource: fief, Relation: relAgent, Subject: ref(typeAgent, string(l.Agent))})
	}
	if l.Account == "" {
		return out, nil
	}
	account, err := ObjectID(l.Account)
	if err != nil {
		return nil, err
	}
	return append(out, Tuple{Resource: fief, Relation: relAccount, Subject: ref(typeAccount, account)}), nil
}

// PlaceFief implements identityapp.FiefProjector, in one atomic write: the agent
// a fief had before loses it with the write that gives it to another.
func (s *Syncer) PlaceFief(ctx context.Context, l identity.FiefLinks) error {
	want, err := fiefTuples(l)
	if err != nil {
		return fmt.Errorf("placing a fief in SpiceDB: %w", err)
	}
	if err = s.lock(ctx); err != nil {
		return fmt.Errorf("placing a fief in SpiceDB: %w", err)
	}
	defer s.unlock()
	id := want[0].resourceID()
	err = s.replace(ctx, want,
		&v1.RelationshipFilter{ResourceType: typeFief, OptionalResourceId: id},
		&v1.RelationshipFilter{ResourceType: typeThesis, OptionalRelation: relFief, OptionalSubjectFilter: &v1.SubjectFilter{SubjectType: typeFief, OptionalSubjectId: id}})
	if err != nil {
		return fmt.Errorf("placing a fief in SpiceDB: %w", err)
	}
	return nil
}

// ReconcileFiefs implements identityapp.FiefProjector. It needs the model in
// place, which Reconcile writes, so it runs after that. load runs under the
// Syncer's lock, as Reconcile's does.
func (s *Syncer) ReconcileFiefs(ctx context.Context, load func(context.Context) ([]identity.FiefLinks, error)) error {
	if err := s.lock(ctx); err != nil {
		return fmt.Errorf("reconciling the fiefs in SpiceDB: %w", err)
	}
	defer s.unlock()
	fiefs, err := load(ctx)
	if err != nil {
		return fmt.Errorf("reconciling the fiefs in SpiceDB: loading them: %w", err)
	}
	want := make([]Tuple, 0, len(fiefs)*fiefRelations)
	for i := range fiefs {
		ts, tupleErr := fiefTuples(fiefs[i])
		if tupleErr != nil {
			return fmt.Errorf("reconciling the fiefs in SpiceDB: fief %d: %w", i, tupleErr)
		}
		want = append(want, ts...)
	}
	if err := s.replace(ctx, want, &v1.RelationshipFilter{ResourceType: typeFief}, &v1.RelationshipFilter{ResourceType: typeThesis}); err != nil {
		return fmt.Errorf("reconciling the fiefs in SpiceDB: %w", err)
	}
	return nil
}

// replace makes the relationships that the filters select be want. The caller
// holds the lock.
func (s *Syncer) replace(ctx context.Context, want []Tuple, filters ...*v1.RelationshipFilter) error {
	var have []Tuple
	for _, f := range filters {
		ts, err := s.read(ctx, f)
		if err != nil {
			return err
		}
		have = append(have, ts...)
	}
	c := Plan(have, want)
	return s.write(ctx, c.Touch, c.Delete)
}
