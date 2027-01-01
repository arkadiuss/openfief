package spicedb

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/arkadiuss/openfief/internal/identity"
)

// errNoType reports an object reference without a type.
var errNoType = errors.New("no type")

// errUnknownKind reports a grant of a kind of holder or target the schema
// has no relation for.
var errUnknownKind = errors.New("unknown kind")

// accountRelations is how many relationships an account has at most: its
// household and its sleeve.
const accountRelations = 2

// batchSize is how many relationship updates one WriteRelationships call
// carries, well under SpiceDB's default limit of 1,000.
const batchSize = 500

// Tuple is one relationship the Syncer owns: Resource#Relation@Subject, each
// side as "type:objectID" with the ID already an ObjectID.
type Tuple struct {
	Resource, Relation, Subject string
}

// String returns the tuple in zed's notation, for a log or a test failure.
func (t Tuple) String() string { return t.Resource + "#" + t.Relation + "@" + t.Subject }

// Desired is what the core's own contexts say the relationships the Syncer
// owns must be: the accounts the ledger holds, the sleeve each account in
// one is in (the portfolio's), and whether demo sessions exist.
type Desired struct {
	// Accounts are the IDs of every account.
	Accounts []string
	// Sleeves maps an account ID to its sleeve's ID; an account in none is
	// absent.
	Sleeves map[string]string
	// DemoSessions is whether every demo session holds the household grant
	// (D-68, D-137).
	DemoSessions bool
	// Grants are the owner's grants in force, the identity context's table
	// (D-209): each is the relationship that lets its holder view.
	Grants []identity.Grant
}

// Syncer writes the relationships the core owns to SpiceDB: the household's
// owner and the demo sessions' household grant, each account's household
// and sleeve (D-164), and the owner's grants (D-209): a viewer relation of
// an account or sleeve, a household reader of a person, script token or view
// plugin. The grants table of the identity context is the source of truth for
// the grants, as the ledger and the portfolio are for the accounts and
// sleeves; SpiceDB holds a projection, and nothing writes a grant to SpiceDB
// that the table doesn't hold.
//
// SpiceDB is written after the database commits, in a call of its own, so a
// failure between them leaves the database ahead: AccountPlaced,
// AccountUnplaced and ProjectGrants return the error, and Reconcile, which
// the core runs at start, repairs any drift. A revocation is the exception:
// the grants use case removes the relationship first, so SpiceDB never holds
// a grant the table has ended.
type Syncer struct {
	perms   Permissions
	timeout time.Duration
	// schemas and schema are what Reconcile writes first; schemas is nil
	// without WithSchema.
	schemas Schemas
	schema  string
	// turn serializes the Syncer's read-then-write sequences, so a placement
	// can't land between Reconcile's read and its write and be undone. It holds
	// a value while one runs (lock).
	turn chan struct{}
}

// NewSyncer returns the Syncer over perms.
func NewSyncer(perms Permissions, opts ...Option) *Syncer {
	o := newOptions(opts)
	return &Syncer{perms: perms, timeout: o.timeout, schemas: o.schemas, schema: o.schema, turn: make(chan struct{}, 1)}
}

// accountTuples returns the relationships account has: its household, and
// its sleeve when it is in one.
func accountTuples(account, sleeve string) ([]Tuple, error) {
	a, err := ObjectID(account)
	if err != nil {
		return nil, fmt.Errorf("account: %w", err)
	}
	res := typeAccount + ":" + a
	out := make([]Tuple, 0, accountRelations)
	out = append(out, Tuple{Resource: res, Relation: relHousehold, Subject: typeHousehold + ":" + householdID})
	if sleeve == "" {
		return out, nil
	}
	s, err := ObjectID(sleeve)
	if err != nil {
		return nil, fmt.Errorf("sleeve: %w", err)
	}
	return append(out, Tuple{Resource: res, Relation: relSleeve, Subject: typeSleeve + ":" + s}), nil
}

// householdTuples returns the household relationships the Syncer owns: its
// owner, and the demo sessions' grant when they exist.
func householdTuples(demo bool) []Tuple {
	res := typeHousehold + ":" + householdID
	out := []Tuple{{Resource: res, Relation: relOwner, Subject: typePerson + ":" + ownerID}}
	if demo {
		out = append(out, Tuple{Resource: res, Relation: relReader, Subject: typeDemoSession + ":" + wildcardID})
	}
	return out
}

// grantTuple returns the relationship that is grant g (D-209): the holder is
// a viewer of the account or the sleeve, or a reader of the household.
func grantTuple(g *identity.Grant) (Tuple, error) {
	subjectType, ok := holderTypes()[g.Holder.Kind]
	if !ok {
		return Tuple{}, fmt.Errorf("grant holder %q: %w", g.Holder.Kind, errUnknownKind)
	}
	holder := wildcardID // a demo's visitors are every object of their type
	if g.Holder != identity.DemoSessions() {
		var err error
		if holder, err = ObjectID(g.Holder.ID); err != nil {
			return Tuple{}, fmt.Errorf("grant holder: %w", err)
		}
	}
	subject := subjectType + ":" + holder
	switch g.Target.Kind {
	case identity.GrantTargetHousehold:
		return Tuple{Resource: typeHousehold + ":" + householdID, Relation: relReader, Subject: subject}, nil
	case identity.GrantTargetAccount, identity.GrantTargetSleeve:
		target, err := ObjectID(g.Target.ID)
		if err != nil {
			return Tuple{}, fmt.Errorf("grant target: %w", err)
		}
		typ := typeAccount
		if g.Target.Kind == identity.GrantTargetSleeve {
			typ = typeSleeve
		}
		return Tuple{Resource: typ + ":" + target, Relation: relViewer, Subject: subject}, nil
	}
	return Tuple{}, fmt.Errorf("grant target %q: %w", g.Target.Kind, errUnknownKind)
}

// holderTypes is the subject type of each kind of grant holder in
// authz/schema.zed.
func holderTypes() map[identity.GrantHolderKind]string {
	return map[identity.GrantHolderKind]string{
		identity.GrantHolderPerson:      typePerson,
		identity.GrantHolderScriptToken: typeScriptToken,
		identity.GrantHolderViewPlugin:  typeViewPlugin,
		identity.GrantHolderDemoSession: typeDemoSession,
	}
}

// wanted returns every relationship d says the Syncer owns.
func wanted(d Desired) ([]Tuple, error) {
	out := householdTuples(d.DemoSessions)
	for i := range d.Grants {
		t, err := grantTuple(&d.Grants[i])
		if err != nil {
			return nil, fmt.Errorf("grant %d: %w", i, err)
		}
		out = append(out, t)
	}
	for _, a := range d.Accounts {
		ts, err := accountTuples(a, d.Sleeves[a])
		if err != nil {
			return nil, fmt.Errorf("account %q: %w", a, err)
		}
		out = append(out, ts...)
	}
	return out, nil
}

// Changes are what to write to SpiceDB: the relationships to touch and those
// to delete.
type Changes struct {
	Touch, Delete []Tuple
}

// none reports whether there is nothing to change.
func (c Changes) none() bool { return len(c.Touch)+len(c.Delete) == 0 }

// Plan returns what to write so that have, the relationships the Syncer owns
// that SpiceDB holds, become want: every wanted one not held is touched,
// every held one not wanted deleted. Duplicates in either count once.
func Plan(have, want []Tuple) Changes {
	var c Changes
	h := make(map[Tuple]struct{}, len(have))
	for _, t := range have {
		h[t] = struct{}{}
	}
	w := make(map[Tuple]struct{}, len(want))
	for _, t := range want {
		w[t] = struct{}{}
		if _, ok := h[t]; !ok {
			c.Touch = append(c.Touch, t)
			h[t] = struct{}{} // once
		}
	}
	for _, t := range have {
		if _, ok := w[t]; !ok {
			c.Delete = append(c.Delete, t)
			w[t] = struct{}{} // once
		}
	}
	return c
}

// AccountPlaced makes SpiceDB hold the sleeve that account is in, which sleeve reads
// from the portfolio, "" for none: its household and that sleeve, in one atomic write
// that also removes the sleeve it was in. An account in no sleeve loses only that: its
// household stays until Reconcile finds the account deleted, so that the owner never
// loses one the ledger still holds. It is idempotent.
//
// sleeve is read as Reconcile's load is (converge), so a placement whose write is slow
// doesn't put back a sleeve that a later one, in this process or another, took the
// account out of.
func (s *Syncer) AccountPlaced(ctx context.Context, account string, sleeve func(context.Context) (string, error)) error {
	if err := s.place(ctx, account, sleeve); err != nil {
		return fmt.Errorf("placing an account in SpiceDB: %w", err)
	}
	return nil
}

// AccountUnplaced does as AccountPlaced once account was taken out of its sleeve: when
// it is in one again by then, that one stays.
func (s *Syncer) AccountUnplaced(ctx context.Context, account string, sleeve func(context.Context) (string, error)) error {
	if err := s.place(ctx, account, sleeve); err != nil {
		return fmt.Errorf("unplacing an account in SpiceDB: %w", err)
	}
	return nil
}

// ProjectGrants writes the relationship of each grant, in batches, each batch
// atomic. It is idempotent, and it is what makes the grants table's change
// count for SpiceDB's checks.
func (s *Syncer) ProjectGrants(ctx context.Context, grants []identity.Grant) error {
	tuples, err := grantTuples(grants)
	if err != nil {
		return fmt.Errorf("writing grants to SpiceDB: %w", err)
	}
	if err := s.lock(ctx); err != nil {
		return fmt.Errorf("writing grants to SpiceDB: %w", err)
	}
	defer s.unlock()
	if err := s.write(ctx, tuples, nil); err != nil {
		return fmt.Errorf("writing grants to SpiceDB: %w", err)
	}
	return nil
}

// UnprojectGrants removes the relationship of each grant. It is idempotent: a
// relationship SpiceDB doesn't hold is already gone.
func (s *Syncer) UnprojectGrants(ctx context.Context, grants []identity.Grant) error {
	tuples, err := grantTuples(grants)
	if err != nil {
		return fmt.Errorf("removing grants from SpiceDB: %w", err)
	}
	if err := s.lock(ctx); err != nil {
		return fmt.Errorf("removing grants from SpiceDB: %w", err)
	}
	defer s.unlock()
	if err := s.write(ctx, nil, tuples); err != nil {
		return fmt.Errorf("removing grants from SpiceDB: %w", err)
	}
	return nil
}

// grantTuples returns the relationship of each of grants.
func grantTuples(grants []identity.Grant) ([]Tuple, error) {
	out := make([]Tuple, 0, len(grants))
	for i := range grants {
		t, err := grantTuple(&grants[i])
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

// Reconcile makes the relationships the Syncer owns what load says: it writes
// the missing ones and removes the ones load no longer wants, such as those
// of a deleted account or of a grant that ended. load runs under the
// Syncer's lock, so a placement committed after it ran is written after
// Reconcile, not undone by it, and once more after a write, which finds what
// another process changed meanwhile. Reconcile is idempotent, and run at start it
// repairs what a failed write after a commit left.
func (s *Syncer) Reconcile(ctx context.Context, load func(context.Context) (Desired, error)) error {
	if err := s.lock(ctx); err != nil {
		return fmt.Errorf("reconciling SpiceDB: %w", err)
	}
	defer s.unlock()
	if err := s.writeSchema(ctx); err != nil {
		return fmt.Errorf("reconciling SpiceDB: %w", err)
	}
	err := s.converge(ctx, func(ctx context.Context) ([]Tuple, error) {
		d, err := load(ctx)
		if err != nil {
			return nil, fmt.Errorf("loading what the core holds: %w", err)
		}
		return wanted(d)
	}, ownedFilters())
	if err != nil {
		return fmt.Errorf("reconciling SpiceDB: %w", err)
	}
	return nil
}

// lock waits for the Syncer's turn, or fails once ctx ends: a reconcile holds it while it
// reads the core's tables, and a revocation must not wait longer than its caller does. The
// caller calls unlock after it succeeded.
func (s *Syncer) lock(ctx context.Context) error {
	select {
	case s.turn <- struct{}{}:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("waiting for another write to SpiceDB: %w", ctx.Err())
	}
}

// unlock lets the next one have its turn.
func (s *Syncer) unlock() { <-s.turn }

// place writes the relationships of account in the sleeve that sleeve reads. For one in
// no sleeve it writes no household either: Reconcile gives every account the ledger holds
// its household, and takes it from one that is deleted.
func (s *Syncer) place(ctx context.Context, account string, sleeve func(context.Context) (string, error)) error {
	id, err := ObjectID(account)
	if err != nil {
		return fmt.Errorf("account: %w", err)
	}
	if err := s.lock(ctx); err != nil {
		return err
	}
	defer s.unlock()
	return s.converge(ctx, func(ctx context.Context) ([]Tuple, error) {
		in, sleeveErr := sleeve(ctx)
		if sleeveErr != nil {
			return nil, fmt.Errorf("loading its sleeve: %w", sleeveErr)
		}
		if in == "" {
			return nil, nil
		}
		return accountTuples(account, in)
	}, []*v1.RelationshipFilter{{ResourceType: typeAccount, OptionalResourceId: id, OptionalRelation: relSleeve}})
}

// ErrUnsettled reports that what the core holds changed during every one of
// convergeRounds writes, so SpiceDB may hold something older until it is written again.
var ErrUnsettled = errors.New("what the core holds kept changing while SpiceDB was written")

// convergeRounds is how often converge writes before it gives up, which only
// changes that never stop meanwhile take.
const convergeRounds = 5

// converge makes the relationships that filters select be what want returns, however
// many processes change them at once: the Syncer's lock holds off no other one. The
// caller holds that lock.
//
// It reads SpiceDB first and asks want, the table, after it. That rests on one rule:
// whoever gives access commits its row before writing the relationship. Every
// relationship read here then has its row by the time the table is read, and one whose
// row is missing there is really left over: access given meanwhile is never removed.
//
// What the table says can still change before the write lands. So once converge wrote,
// it asks want again and starts over when that differs from what it last wrote, which
// want returned before that write: of two whose writes cross, the one that wrote older
// data sees the newer and writes again, whichever write landed last. A write that failed
// is an error and counts for nothing, and so is a table that still differs after
// convergeRounds writes (ErrUnsettled), whose last write may be older than it.
//
// Until that second write, for as long as one read of the table and one write take, a
// check can see the older data in two cases: access that ended since want ran is still
// allowed, and access that had ended, its relationship still there, and was given again
// since is refused. When the process ends in between, or the second write fails, that
// lasts until the next reconcile.
func (s *Syncer) converge(ctx context.Context, want func(context.Context) ([]Tuple, error), filters []*v1.RelationshipFilter) error {
	for range convergeRounds {
		have, err := s.readAll(ctx, filters)
		if err != nil {
			return err
		}
		wanted, err := want(ctx)
		if err != nil {
			return err
		}
		c := Plan(have, wanted)
		if c.none() {
			return nil
		}
		if writeErr := s.write(ctx, c.Touch, c.Delete); writeErr != nil {
			return writeErr
		}
		since, err := want(ctx)
		if err != nil {
			return err
		}
		if Plan(wanted, since).none() {
			return nil
		}
	}
	return ErrUnsettled
}

// readAll returns the relationships that any of filters selects.
func (s *Syncer) readAll(ctx context.Context, filters []*v1.RelationshipFilter) ([]Tuple, error) {
	var have []Tuple
	for _, f := range filters {
		ts, err := s.read(ctx, f)
		if err != nil {
			return nil, err
		}
		have = append(have, ts...)
	}
	return have, nil
}

// writeSchema has SpiceDB hold the schema WithSchema gave, if any, before anything is
// read or written against it. The caller holds the lock.
//
// It is written only when SpiceDB says that what it holds differs, as when SpiceDB's
// database was restored or replaced: an older schema can take every relationship and still
// decide otherwise. SpiceDB compares the two, since it gives a schema back in a text of its
// own making; a comment that differs counts too.
func (s *Syncer) writeSchema(ctx context.Context) error {
	if s.schemas == nil {
		return nil
	}
	dctx, cancelDiff := context.WithTimeout(ctx, s.timeout)
	defer cancelDiff()
	d, err := s.schemas.DiffSchema(dctx, &v1.DiffSchemaRequest{Consistency: fullyConsistent(), ComparisonSchema: s.schema})
	switch {
	case err == nil && len(d.GetDiffs()) == 0:
		return nil
	case err != nil && status.Code(err) != codes.NotFound: // NotFound: it holds none
		return fmt.Errorf("comparing the schema: %w", err)
	}
	wctx, cancelWrite := context.WithTimeout(ctx, s.timeout)
	defer cancelWrite()
	if _, err := s.schemas.WriteSchema(wctx, &v1.WriteSchemaRequest{Schema: s.schema}); err != nil {
		return fmt.Errorf("writing the schema: %w", err)
	}
	return nil
}

// ownedFilters are the relationships Reconcile reads: every one of a kind
// the Syncer owns, the grants (a viewer of an account or a sleeve, a reader of
// the household of any subject) among them.
func ownedFilters() []*v1.RelationshipFilter {
	return []*v1.RelationshipFilter{
		{ResourceType: typeAccount, OptionalRelation: relHousehold},
		{ResourceType: typeAccount, OptionalRelation: relSleeve},
		{ResourceType: typeAccount, OptionalRelation: relViewer},
		{ResourceType: typeSleeve, OptionalRelation: relViewer},
		{ResourceType: typeHousehold, OptionalRelation: relOwner},
		{ResourceType: typeHousehold, OptionalRelation: relReader},
	}
}

// read returns the relationships matching f.
func (s *Syncer) read(ctx context.Context, f *v1.RelationshipFilter) ([]Tuple, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	stream, err := s.perms.ReadRelationships(ctx, &v1.ReadRelationshipsRequest{Consistency: fullyConsistent(), RelationshipFilter: f})
	if err != nil {
		return nil, fmt.Errorf("reading relationships: %w", err)
	}
	var out []Tuple
	for {
		r, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("reading relationships: %w", err)
		}
		rel := r.GetRelationship()
		out = append(out, Tuple{
			Resource: ref(rel.GetResource().GetObjectType(), rel.GetResource().GetObjectId()),
			Relation: rel.GetRelation(),
			Subject:  ref(rel.GetSubject().GetObject().GetObjectType(), rel.GetSubject().GetObject().GetObjectId()),
		})
	}
}

// ref joins an object's type and ID.
func ref(typ, id string) string { return typ + ":" + id }

// write touches touch and deletes del, atomically when they fit in one call
// and in order, touches first, in batches of batchSize when they don't.
func (s *Syncer) write(ctx context.Context, touch, del []Tuple) error {
	updates := make([]*v1.RelationshipUpdate, 0, len(touch)+len(del))
	for _, t := range touch {
		u, err := update(v1.RelationshipUpdate_OPERATION_TOUCH, t)
		if err != nil {
			return err
		}
		updates = append(updates, u)
	}
	for _, t := range del {
		u, err := update(v1.RelationshipUpdate_OPERATION_DELETE, t)
		if err != nil {
			return err
		}
		updates = append(updates, u)
	}
	for batch := range slices.Chunk(updates, batchSize) {
		if err := s.writeUpdates(ctx, batch); err != nil {
			return err
		}
	}
	return nil
}

// writeUpdates writes updates in one call.
func (s *Syncer) writeUpdates(ctx context.Context, updates []*v1.RelationshipUpdate) error {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	if _, err := s.perms.WriteRelationships(ctx, &v1.WriteRelationshipsRequest{Updates: updates}); err != nil {
		return fmt.Errorf("writing relationships: %w", err)
	}
	return nil
}

// update returns the RelationshipUpdate doing op to t.
func update(op v1.RelationshipUpdate_Operation, t Tuple) (*v1.RelationshipUpdate, error) {
	res, err := objectOf(t.Resource)
	if err != nil {
		return nil, err
	}
	subj, err := objectOf(t.Subject)
	if err != nil {
		return nil, err
	}
	return &v1.RelationshipUpdate{
		Operation: op,
		Relationship: &v1.Relationship{
			Resource: res,
			Relation: t.Relation,
			Subject:  &v1.SubjectReference{Object: subj},
		},
	}, nil
}

// objectOf parses "type:id".
func objectOf(s string) (*v1.ObjectReference, error) {
	typ, id, ok := strings.Cut(s, ":")
	if !ok {
		return nil, fmt.Errorf("object %q: %w", s, errNoType)
	}
	return &v1.ObjectReference{ObjectType: typ, ObjectId: id}, nil
}
