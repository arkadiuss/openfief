package spicedb

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"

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
	// typeThesisVersion is a version of a thesis (versionID).
	typeThesisVersion = "thesis_version"

	relAgent    = "agent"
	relFief     = "fief"
	relFollower = "follower"
	relAccount  = "account"

	// permAct is what the agent a fief is leased to may do on it and its thesis.
	permAct = "act"
)

// probeID is the fief and the agent AgentsEnforced asks about; no fief has this
// ID.
const probeID = "ping"

// fiefRelations is how many relationships a fief has at most besides those of the
// versions it followed: its household, its agent, its account, its thesis's
// household and the version it follows.
const fiefRelations = 5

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
	if r.Kind == identity.FiefRecordThesis {
		return false, nil // a thesis as a whole is no agent's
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

// fiefPermission returns the permission of r's definition that is a: a thesis and
// a version have one of reading it.
func fiefPermission(a identity.FiefAction, r identity.FiefRecord) string {
	if r.Kind != identity.FiefRecordFief && a == identity.FiefActionViewThesis {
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
	switch r.Kind {
	case identity.FiefRecordThesisVersion:
		return &v1.ObjectReference{ObjectType: typeThesisVersion, ObjectId: versionID(id, r.Version)}, nil
	case identity.FiefRecordThesis:
		return &v1.ObjectReference{ObjectType: typeThesis, ObjectId: id}, nil
	case identity.FiefRecordFief:
	}
	return &v1.ObjectReference{ObjectType: typeFief, ObjectId: id}, nil
}

// versionID returns the object ID of the version of the thesis whose object ID is
// thesis. The number comes first and has digits only, so whatever follows the first
// "/" is the thesis's ID, one that holds a "/" or begins with a number included, and
// no two versions share an object.
func versionID(thesis string, version int) string {
	return strconv.Itoa(version) + "/" + thesis
}

// fiefTuples returns the relationships of l's fief: its household, whose owner
// changes it, the agent it is leased to while it is, its thesis's household, the
// version of the thesis it follows and those it followed, and the account it is in,
// if any.
func fiefTuples(l *identity.FiefLinks) ([]Tuple, error) {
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
	fief, household := ref(typeFief, id), ref(typeHousehold, householdID)
	out := make([]Tuple, 0, fiefRelations+len(l.Followed))
	out = append(out,
		Tuple{Resource: fief, Relation: relHousehold, Subject: household},
		Tuple{Resource: ref(typeThesis, thesis), Relation: relHousehold, Subject: household})
	for _, v := range l.Followed {
		out = append(out, Tuple{Resource: ref(typeThesisVersion, versionID(thesis, v)), Relation: relFief, Subject: fief})
	}
	if l.Version != 0 {
		version := ref(typeThesisVersion, versionID(thesis, l.Version))
		out = append(out, Tuple{Resource: version, Relation: relFief, Subject: fief}, Tuple{Resource: version, Relation: relFollower, Subject: fief})
	}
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

// keepAgents settles the agents that weren't read (identity.FiefLinks.AgentUnread) by
// what SpiceDB holds: one that has its fief keeps it, and one that hasn't gets nothing.
// The caller holds the lock.
func (s *Syncer) keepAgents(ctx context.Context, of []*identity.FiefLinks) error {
	var held []Tuple
	read := false
	for _, l := range of {
		if !l.AgentUnread || l.Agent == "" {
			continue
		}
		if !read {
			var err error
			if held, err = s.read(ctx, &v1.RelationshipFilter{ResourceType: typeFief, OptionalRelation: relAgent}); err != nil {
				return err
			}
			read = true
		}
		id, err := ObjectID(l.ID)
		if err != nil {
			return err
		}
		if !slices.Contains(held, Tuple{Resource: ref(typeFief, id), Relation: relAgent, Subject: ref(typeAgent, string(l.Agent))}) {
			l.Agent = ""
		}
	}
	return nil
}

// PlaceFief implements identityapp.FiefProjector, in one atomic write: the agent
// a fief had before loses it with the write that gives it to another. The household
// of a thesis the fief was for stays until the reconcile: it says only that the
// thesis is the owner's.
//
// load runs under the Syncer's lock, as Reconcile's does.
func (s *Syncer) PlaceFief(ctx context.Context, id string, load func(context.Context) (identity.FiefLinks, error)) error {
	object, err := ObjectID(id)
	if err != nil {
		return fmt.Errorf("placing a fief in SpiceDB: %w", err)
	}
	if err = s.lock(ctx); err != nil {
		return fmt.Errorf("placing a fief in SpiceDB: %w", err)
	}
	defer s.unlock()
	err = s.converge(ctx, func(ctx context.Context) ([]Tuple, error) {
		l, loadErr := load(ctx)
		if loadErr != nil {
			return nil, fmt.Errorf("loading it: %w", loadErr)
		}
		if l.ID != id {
			return nil, fmt.Errorf("%w: another one was loaded", identity.ErrInvalidFief)
		}
		if keepErr := s.keepAgents(ctx, []*identity.FiefLinks{&l}); keepErr != nil {
			return nil, keepErr
		}
		return fiefTuples(&l) // its thesis's household is written each time: which thesis to read isn't known before
	}, []*v1.RelationshipFilter{
		{ResourceType: typeFief, OptionalResourceId: object},
		{ResourceType: typeThesisVersion, OptionalSubjectFilter: &v1.SubjectFilter{SubjectType: typeFief, OptionalSubjectId: object}},
	})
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
	err := s.converge(ctx, func(ctx context.Context) ([]Tuple, error) {
		fiefs, err := load(ctx)
		if err != nil {
			return nil, fmt.Errorf("loading them: %w", err)
		}
		of := make([]*identity.FiefLinks, len(fiefs))
		for i := range fiefs {
			of[i] = &fiefs[i]
		}
		if keepErr := s.keepAgents(ctx, of); keepErr != nil {
			return nil, keepErr
		}
		want := make([]Tuple, 0, len(fiefs)*fiefRelations)
		for i := range fiefs {
			ts, err := fiefTuples(&fiefs[i])
			if err != nil {
				return nil, fmt.Errorf("fief %d: %w", i, err)
			}
			want = append(want, ts...)
		}
		return want, nil
	}, []*v1.RelationshipFilter{{ResourceType: typeFief}, {ResourceType: typeThesis}, {ResourceType: typeThesisVersion}})
	if err != nil {
		return fmt.Errorf("reconciling the fiefs in SpiceDB: %w", err)
	}
	return nil
}
