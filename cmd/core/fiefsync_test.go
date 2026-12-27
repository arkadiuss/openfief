package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"google.golang.org/grpc"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/spicedb"
	thesisapp "github.com/arkadiuss/openfief/internal/thesis/app"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
	"github.com/arkadiuss/openfief/internal/views"
	viewsapp "github.com/arkadiuss/openfief/internal/views/app"
)

// heldModel is a spicedb.Permissions that holds what is written to it, as
// "type:id#relation@type:id", and fails with err while it is set.
type heldModel struct {
	writeLog

	held []string
	err  error
}

func (m *heldModel) ReadRelationships(_ context.Context, in *v1.ReadRelationshipsRequest, _ ...grpc.CallOption) (grpc.ServerStreamingClient[v1.ReadRelationshipsResponse], error) {
	if m.err != nil {
		return nil, m.err
	}
	var out relationships
	for _, h := range m.held {
		on, by, _ := strings.Cut(h, "@")
		on, relation, _ := strings.Cut(on, "#")
		typ, id, _ := strings.Cut(on, ":")
		subjType, subj, _ := strings.Cut(by, ":")
		f := in.GetRelationshipFilter()
		if typ != f.GetResourceType() || f.GetOptionalResourceId() != "" && id != f.GetOptionalResourceId() ||
			f.GetOptionalRelation() != "" && relation != f.GetOptionalRelation() ||
			f.GetOptionalSubjectFilter() != nil && subj != f.GetOptionalSubjectFilter().GetOptionalSubjectId() {
			continue
		}
		out.of = append(out.of, &v1.Relationship{
			Resource: &v1.ObjectReference{ObjectType: typ, ObjectId: id}, Relation: relation,
			Subject: &v1.SubjectReference{Object: &v1.ObjectReference{ObjectType: subjType, ObjectId: subj}},
		})
	}
	return &out, nil
}

func (m *heldModel) WriteRelationships(ctx context.Context, in *v1.WriteRelationshipsRequest, opts ...grpc.CallOption) (*v1.WriteRelationshipsResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	before := len(m.writes)
	out, err := m.writeLog.WriteRelationships(ctx, in, opts...)
	for _, w := range m.writes[before:] {
		op, tuple, _ := strings.Cut(w, " ")
		m.held = slices.DeleteFunc(m.held, func(h string) bool { return h == tuple })
		if op == v1.RelationshipUpdate_OPERATION_TOUCH.String() {
			m.held = append(m.held, tuple)
		}
	}
	slices.Sort(m.held)
	return out, err
}

// relationships streams of.
type relationships struct {
	emptyStream[v1.ReadRelationshipsResponse]

	of []*v1.Relationship
}

func (r *relationships) Recv() (*v1.ReadRelationshipsResponse, error) {
	if len(r.of) == 0 {
		return r.emptyStream.Recv()
	}
	next := r.of[0]
	r.of = r.of[1:]
	return &v1.ReadRelationshipsResponse{Relationship: next}, nil
}

// placedFixture is the fiefs with their changes passed on to a SpiceDB.
type placedFixture struct {
	*ledgerFixture

	model  *heldModel
	access fiefAccess
	agents *fakePlugins
	az     authorization
}

func newPlacedFixture(t *testing.T) *placedFixture {
	t.Helper()
	f := &placedFixture{ledgerFixture: newLedgerFixture(t), model: &heldModel{}}
	placing := fiefPlacing{next: f.outbox, insert: f.outbox.insert}
	intents := executionpg.New(joined(f.pool))
	f.agents = &fakePlugins{records: []views.PluginRecord{{Instance: "agent-1", UID: "uid-one", Running: "made-up/agent:1"}}}
	f.access = fiefAccess{store: f.store, theses: thesispg.New(joined(f.pool)), agents: f.agents, log: quiet()}
	f.fiefs = fiefsapp.New(f.store, f.sources, f.sources, f.sources, intents, f.sources, placing).WithAgentSwitch(agentsOn{}).WithAgentInstalls(f.access).WithAgentEvals(f.sources)
	f.ledger = executionapp.New(f.store, intents, f.sources, f.fiefs, f.sources, placing)
	f.az = authorization{syncer: spicedb.NewSyncer(f.model)}
	return f
}

// jobsOf takes the jobs that write fiefs to SpiceDB out of pool, and returns whose they are.
func jobsOf(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `DELETE FROM river.river_job WHERE kind = 'identity.place_fief' RETURNING args->>'fief'`)
	noErr(t, "reading the jobs", err)
	placed, err := pgx.CollectRows(rows, pgx.RowTo[string])
	noErr(t, "reading the jobs", err)
	return placed
}

// work runs the jobs enqueued since it last ran and returns whose fiefs they placed.
func (f *placedFixture) work(t *testing.T) []string {
	t.Helper()
	placed := jobsOf(t, f.pool)
	w := &fiefPlacer{access: f.access, az: f.az}
	for _, id := range placed {
		noErr(t, "placing", w.Work(t.Context(), &river.Job[placeFiefArgs]{Args: placeFiefArgs{Fief: id}}))
	}
	slices.Sort(placed)
	return placed
}

// wantHeld checks what of the fief the model holds besides its household, which every
// fief has. more is of the fief, or of a version of its thesis, as "2 follower".
func (f *placedFixture) wantHeld(t *testing.T, step string, id fiefs.ID, more ...string) {
	t.Helper()
	want := make([]string, 0, 1+len(more))
	want = append(want, "fief:"+string(id)+"#household@household:home")
	for _, m := range more {
		if version, relation, ok := strings.Cut(m, " "); ok {
			want = append(want, "thesis_version:"+version+"/"+fiefThesis+"#"+relation+"@fief:"+string(id))
			continue
		}
		want = append(want, "fief:"+string(id)+"#"+m)
	}
	var got []string
	for _, h := range f.model.held {
		if strings.HasPrefix(h, "fief:"+string(id)+"#") || strings.HasSuffix(h, "@fief:"+string(id)) {
			got = append(got, h)
		}
	}
	slices.Sort(want)
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("%s (-want +got):\n%s", step, diff)
	}
}

// proposeOnAccount proposes the fief f1, which names account-1 already.
func (f *placedFixture) proposeOnAccount(t *testing.T) {
	t.Helper()
	l, err := fiefs.NewLease(zloty(t, "1000"))
	noErr(t, "the lease", err)
	noErr(t, "proposing", f.fiefs.Propose(t.Context(), &fiefsapp.Proposal{ID: "f1", Agent: "agent-1", Sleeve: "sleeve-1", Thesis: fiefThesis, Lease: l, Account: "account-1"}))
}

// TestFiefJoinsItsAccountsGrantWhenFirstApproved checks what the model holds of a fief
// along its life: until its first approval it is in no account, though its proposal
// names one, so it is the owner's alone; from then on it is in it, also when a kill or
// the removal of the passkey that signed it makes it proposed again. Its agent has it and
// the version it follows only while it is leased, and every version it followed stays for
// those the account's thesis grant lets read. The policy over the grants table answers a
// viewer the same.
func TestFiefJoinsItsAccountsGrantWhenFirstApproved(t *testing.T) {
	t.Parallel()
	const account, agent = "account@account:account-1", "agent@agent:agent-1"
	const followed, follows = "1 fief", "1 follower"
	approve := func(version int) func(f *placedFixture, id fiefs.ID) func(context.Context) error {
		return func(f *placedFixture, id fiefs.ID) func(context.Context) error {
			rules := f.rules(t, func(*fiefs.RuleSpec) {})
			on := terms(fiefs.ModeApproveEach)
			on.Thesis.Number = version
			return func(ctx context.Context) error { return f.fiefs.ApproveWithRules(ctx, id, on, rules) }
		}
	}
	type step struct {
		name string
		do   func(*placedFixture, fiefs.ID) func(context.Context) error
		held []string
	}
	approved := step{"approved", approve(1), []string{account, agent, followed, follows}}
	newer := step{"approved with a newer version", approve(2), []string{account, agent, followed, "2 fief", "2 follower"}}
	over := func(name string, end func(*fiefsapp.Fiefs, context.Context, fiefs.ID) error, held ...string) step {
		return step{name, func(f *placedFixture, id fiefs.ID) func(context.Context) error {
			return func(ctx context.Context) error { return end(f.fiefs, ctx, id) }
		}, held}
	}
	byOwner := func(end func(*fiefsapp.Fiefs, context.Context, fiefs.ID, fiefsapp.OwnerSessionID) error) func(*fiefsapp.Fiefs, context.Context, fiefs.ID) error {
		return func(s *fiefsapp.Fiefs, ctx context.Context, id fiefs.ID) error {
			return end(s, ctx, id, ownerSessionID)
		}
	}
	removed := func(s *fiefsapp.Fiefs, ctx context.Context, id fiefs.ID) error {
		_, err := s.VoidApprovals(ctx, []fiefs.ID{id})
		return err //nolint:wrapcheck // the test wants the error itself
	}
	void := over("its passkey removed", removed, account, followed)
	kill := step{"killed", func(f *placedFixture, _ fiefs.ID) func(context.Context) error {
		return func(ctx context.Context) error {
			_, err := f.ledger.Kill(ctx, fiefsapp.Scope{Agent: "agent-1"}, ownerSessionID)
			return err //nolint:wrapcheck // the test wants the error itself
		}
	}, []string{account, followed}}
	for name, steps := range map[string][]step{
		"rejected":                {over("rejected", byOwner((*fiefsapp.Fiefs).Reject))},
		"withdrawn":               {over("withdrawn", byOwner((*fiefsapp.Fiefs).Withdraw))},
		"expired":                 {approved, over("expired", (*fiefsapp.Fiefs).Expire, account, followed)},
		"voided by a kill":        {approved, kill},
		"voided by a removed key": {approved, void, newer, over("its passkey removed", removed, account, followed, "2 fief")},
		"rejected once voided":    {approved, void, over("rejected", byOwner((*fiefsapp.Fiefs).Reject), account, followed)},
		"active and then revoked": {
			approved, over("active", (*fiefsapp.Fiefs).Activate, account, agent, followed, follows),
			{"revoked", func(f *placedFixture, id fiefs.ID) func(context.Context) error {
				return func(ctx context.Context) error {
					_, err := f.ledger.Revoke(ctx, id, ownerSessionID)
					return err //nolint:wrapcheck // the test wants the error itself
				}
			}, []string{account, followed}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newPlacedFixture(t)
			f.proposeOnAccount(t)
			f.work(t)
			f.wantHeld(t, "proposed", "f1")
			f.wantViewed(t, "proposed", nil)
			for _, s := range steps {
				noErr(t, s.name, s.do(f, "f1")(t.Context()))
				// An approval that brings rules tells of both, each with a job; a job writes the
				// fief as it is by then, so a second one changes nothing.
				if placed := slices.Compact(f.work(t)); !slices.Equal(placed, []string{"f1"}) {
					t.Errorf("%s: the jobs placed %v, want f1 alone", s.name, placed)
				}
				f.wantHeld(t, s.name, "f1", s.held...)
				f.wantViewed(t, s.name, s.held)
			}
		})
	}
}

// everyAccount is the grant of the tests' viewer: account-1.
type everyAccount struct{}

func (everyAccount) Grants(context.Context, identity.GrantMatch, bool) ([]identity.Grant, error) {
	return []identity.Grant{{
		Holder: identity.GrantHolder{Kind: identity.GrantHolderPerson, ID: "00000000000000cc"},
		Target: identity.GrantTarget{Kind: identity.GrantTargetAccount, ID: "account-1"},
	}}, nil
}

func (everyAccount) TargetAccounts(_ context.Context, t identity.GrantTarget) ([]string, error) {
	return []string{t.ID}, nil
}

// wantViewed checks whether a viewer who holds the account's grant and its thesis grant
// sees under the policy, which reads the fiefs' store, what follows from held: the fief's
// numbers with its account, the versions the fief followed, and never the whole thesis.
func (f *placedFixture) wantViewed(t *testing.T, step string, held []string) {
	t.Helper()
	p := identityapp.NewGrantPolicy(everyAccount{}, everyAccount{}).WithFiefs(f.access, everyAccount{})
	viewer := identity.Caller{Holder: identity.HolderViewer, ID: "00000000000000cc"}
	for r, want := range map[identity.FiefRecord]bool{
		{Kind: identity.FiefRecordFief, ID: "f1"}:                            slices.Contains(held, "account@account:account-1"),
		{Kind: identity.FiefRecordThesis, ID: fiefThesis}:                    false,
		{Kind: identity.FiefRecordThesisVersion, ID: fiefThesis, Version: 1}: slices.Contains(held, "1 fief"),
		{Kind: identity.FiefRecordThesisVersion, ID: fiefThesis, Version: 2}: slices.Contains(held, "2 fief"),
	} {
		for _, a := range []identity.FiefAction{identity.FiefActionView, identity.FiefActionViewThesis} {
			if ok, err := p.MayOnFief(t.Context(), viewer, a, r); ok != want || err != nil {
				t.Errorf("%s: a viewer may %s %v = %v, %v; want %v", step, a, r, ok, err, want)
			}
		}
	}
	if ok, err := p.MayOnFief(t.Context(), viewer, identity.FiefActionView, identity.FiefRecord{Kind: identity.FiefRecordFief, ID: "none"}); ok || err != nil {
		t.Errorf("%s: a fief that is none may be viewed = %v, %v", step, ok, err)
	}
}

// TestFiefsInTheModelAreRepaired checks that the repair writes what the model lacks and
// removes what is left over, waits for the model, says when SpiceDB doesn't take it,
// and leaves out a fief the model can't hold without keeping the others from it.
func TestFiefsInTheModelAreRepaired(t *testing.T) {
	t.Parallel()
	f := newPlacedFixture(t)
	f.proposeOnAccount(t)
	noErr(t, "approving", f.fiefs.Approve(t.Context(), "f1", terms(fiefs.ModeApproveEach)))
	f.agents.records = append(f.agents.records, views.PluginRecord{Instance: "Not A Name", UID: "uid-odd", Running: "made-up/agent:1"})
	f.proposeOf(t, "f2", "agent-1", "sleeve-1")
	_, err := f.pool.Exec(t.Context(), "UPDATE fiefs.fief SET agent_id = 'Not A Name' WHERE fief_id = 'f2'")
	noErr(t, "making its agent's name none", err)
	noErr(t, "approving", f.fiefs.Approve(t.Context(), "f2", terms(fiefs.ModeApproveEach)))
	f.model.held = []string{"account:a#household@household:home", "fief:gone#agent@agent:agent-1", "thesis_version:1/thesis-9#fief@fief:gone"}
	f.model.err = errDown
	if err := f.access.repair(t.Context(), f.az); !errors.Is(err, errDown) {
		t.Errorf("the repair with SpiceDB down = %v, want its error", err)
	}
	pending := f.az
	pending.start = new(startState)
	f.model.err = nil
	if err := f.access.repair(t.Context(), pending); !errors.Is(err, errModelPending) {
		t.Errorf("the repair before the model is written = %v, want errModelPending", err)
	}
	if err := f.access.repair(t.Context(), authorization{}); !errors.Is(err, errNoSyncer) {
		t.Errorf("the repair with the policy = %v, want errNoSyncer", err)
	}
	noErr(t, "repairing", f.access.repair(t.Context(), f.az))
	want := []string{
		"account:a#household@household:home", "fief:f1#account@account:account-1", "fief:f1#agent@agent:agent-1",
		"fief:f1#household@household:home", "thesis:" + fiefThesis + "#household@household:home",
		"thesis_version:1/" + fiefThesis + "#fief@fief:f1", "thesis_version:1/" + fiefThesis + "#follower@fief:f1",
	}
	if diff := cmp.Diff(want, f.model.held); diff != "" {
		t.Errorf("repaired (-want +got):\n%s", diff)
	}
}

// TestAFiefIsPlacedOnlyWithItsChange checks that a change that is undone enqueues no
// job, and that events outside a transaction are refused.
func TestAFiefIsPlacedOnlyWithItsChange(t *testing.T) {
	t.Parallel()
	f := newPlacedFixture(t)
	f.proposeOnAccount(t)
	f.work(t)
	err := f.store.InTx(t.Context(), func(ctx context.Context) error {
		noErr(t, "approving", f.fiefs.Approve(ctx, "f1", terms(fiefs.ModeApproveEach)))
		return errDown
	})
	if !errors.Is(err, errDown) {
		t.Fatalf("the change = %v, want it undone", err)
	}
	if placed := f.work(t); len(placed) != 0 {
		t.Errorf("an undone change placed %v", placed)
	}
	o := fiefPlacing{next: nowhere{}, insert: f.outbox.insert}
	if err := o.Enqueue(t.Context(), []fiefsapp.Event{{Kind: "fief.approve", Fief: "f1"}}); !errors.Is(err, ErrNoChangeTx) {
		t.Errorf("Enqueue outside a change = %v, want ErrNoChangeTx", err)
	}
}

// nowhere is an outbox that drops everything.
type nowhere struct{}

func (nowhere) Enqueue(context.Context, []fiefsapp.Event) error { return nil }

// TestKeepInStep checks that the step runs again after a failure and logs that it fails
// and that it works again, once each, and nothing while the model is pending.
func TestKeepInStep(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	log := newRecorded()
	results := []error{errModelPending, errDown, errDown, nil, nil}
	runs := 0
	keepInStep(ctx, time.Microsecond, time.Microsecond, "a copy", func(context.Context) error {
		if runs == len(results) {
			cancel()
			return nil
		}
		runs++
		return results[runs-1]
	}, slog.New(log))
	if got := log.all(); len(got) != 2 {
		t.Errorf("log = %q, want one failure and one recovery", got)
	}
}

// TestFiefPlacementIsAJobOfItsOwn checks that the job is one River takes, on a queue of
// its own, that it fails while the core has no SpiceDB's key, and that with the policy
// there is nothing to keep in step.
func TestFiefPlacementIsAJobOfItsOwn(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	f := fiefAccess{log: quiet()}
	az := gatedAuthorization(gateFor(t, &out))
	job := fiefAccessJob(f, az)
	noErr(t, "registering", job.Register(river.NewWorkers()))
	if got := (placeFiefArgs{}).InsertOpts().Queue; got != job.Queue {
		t.Errorf("the job is inserted on %q and worked on %q", got, job.Queue)
	}
	w := &fiefPlacer{access: f, az: az}
	if err := w.Work(t.Context(), &river.Job[placeFiefArgs]{}); !errors.Is(err, errSpiceDBKeyPending) {
		t.Errorf("Work without the key = %v, want errSpiceDBKeyPending", err)
	}
	f.run(t.Context(), authorization{}) // returns: a step would read a store that isn't there
}

// TestWhatEndedIsOverWhileThePluginsAreUnknown checks that a fief that ended while the core
// can't read the installed plugins loses its agent in SpiceDB, by its job and by the
// repair, that a leased one keeps what SpiceDB has and a new one gets no agent, and that
// only the repair after the plugins are known says that all is in step.
func TestWhatEndedIsOverWhileThePluginsAreUnknown(t *testing.T) {
	t.Parallel()
	f := newPlacedFixture(t)
	approve := func(id fiefs.ID) {
		t.Helper()
		noErr(t, "approving", f.fiefs.Approve(t.Context(), id, terms(fiefs.ModeApproveEach)))
	}
	s, err := f.az.spicedbSyncer()
	noErr(t, "the syncer", err)
	place := func(id fiefs.ID, want error) {
		t.Helper()
		if got := f.access.place(t.Context(), s, id); !errors.Is(got, want) {
			t.Errorf("placing %s = %v, want %v", id, got, want)
		}
	}
	const account, agent, followed, follows = "account@account:account-1", "agent@agent:agent-1", "1 fief", "1 follower"
	for _, id := range []fiefs.ID{"ended", "missed", "leased"} {
		f.proposeOf(t, id, "agent-1", "sleeve-1")
		approve(id)
		place(id, nil)
	}
	f.agents.unsynced = true
	_, err = f.fiefs.VoidApprovals(t.Context(), []fiefs.ID{"ended"})
	noErr(t, "voiding", err)
	place("ended", nil)
	f.wantHeld(t, "ended, by its job", "ended", account, followed)
	_, err = f.fiefs.VoidApprovals(t.Context(), []fiefs.ID{"missed"})
	noErr(t, "voiding", err)
	f.proposeOf(t, "new", "agent-1", "sleeve-1")
	if err := f.fiefs.Approve(t.Context(), "new", terms(fiefs.ModeApproveEach)); !errors.Is(err, viewsapp.ErrPluginsUnknown) {
		t.Errorf("approving with the plugins unknown = %v, want it to say so", err)
	}
	f.agents.unsynced = false
	approve("new")
	f.agents.unsynced = true
	place("new", viewsapp.ErrPluginsUnknown)
	if err := f.access.repair(t.Context(), f.az); !errors.Is(err, viewsapp.ErrPluginsUnknown) {
		t.Errorf("the repair with the plugins unknown = %v, want it to say so", err)
	}
	f.wantHeld(t, "ended, by the repair", "missed", account, followed)
	f.wantHeld(t, "leased", "leased", account, agent, followed, follows)
	f.wantHeld(t, "approved meanwhile", "new", account, followed, follows)
	f.agents.unsynced = false
	noErr(t, "repairing", f.access.repair(t.Context(), f.az))
	f.wantHeld(t, "the plugins known", "new", account, agent, followed, follows)
}

// TestAProposedFiefFollowsNoVersion checks that a version left on a proposed fief's row, as
// a kill by an older core leaves it, is read as none.
func TestAProposedFiefFollowsNoVersion(t *testing.T) {
	t.Parallel()
	f := newPlacedFixture(t)
	f.proposeOnAccount(t)
	_, err := f.pool.Exec(t.Context(), "UPDATE fiefs.fief SET thesis_version = 3, thesis_sha256 = repeat('0a', 32) WHERE fief_id = 'f1'")
	noErr(t, "leaving a version", err)
	got, err := f.store.AccessOf(t.Context(), "f1")
	if err != nil || got.Version != 0 || len(got.Followed) != 0 {
		t.Errorf("AccessOf = %+v, %v; want no version", got, err)
	}
	f.work(t)
	f.wantHeld(t, "proposed", "f1")
}

// TestAReinstalledAgentInheritsNoFief checks that an agent whose plugin is uninstalled
// loses its fief at once, that one installed later under its name doesn't get it, also
// when nothing saw the first go or SpiceDB was down then, and that the owner's next
// approval gives it to the new one. While the plugins aren't known nothing is changed.
func TestAReinstalledAgentInheritsNoFief(t *testing.T) {
	t.Parallel()
	f := newPlacedFixture(t)
	first := f.agents.records
	f.proposeOnAccount(t)
	noErr(t, "approving", f.fiefs.Approve(t.Context(), "f1", terms(fiefs.ModeApproveEach)))
	f.work(t)
	leased := func(step string, want bool) {
		t.Helper()
		if got := slices.Contains(f.model.held, "fief:f1#agent@agent:agent-1"); got != want {
			t.Errorf("%s: the agent has the fief = %v, want %v", step, got, want)
		}
	}
	leased("approved", true)
	uninstalled := f.access.onUninstall(t.Context(), f.az)
	f.agents.unsynced = true
	uninstalled("agent-1")
	leased("the plugins unknown", true)
	f.agents.unsynced, f.agents.records = false, nil
	f.model.err = errDown
	uninstalled("agent-1")
	f.model.err = nil
	leased("uninstalled while SpiceDB was down", true)
	f.agents.records = []views.PluginRecord{{Instance: "agent-1", UID: "uid-two", Running: "made-up/agent:1"}}
	noErr(t, "repairing", f.access.repair(t.Context(), f.az))
	leased("another installed under its name", false)
	f.agents.records = first
	noErr(t, "repairing", f.access.repair(t.Context(), f.az))
	leased("the first one still there", true)
	f.agents.records = []views.PluginRecord{{Instance: "agent-1", UID: "uid-one", Running: "made-up/agent:1", Deleting: true}}
	uninstalled("agent-1")
	leased("being uninstalled", false)
	f.agents.records = []views.PluginRecord{{Instance: "agent-1", UID: "uid-two", Running: "made-up/agent:1"}}
	_, err := f.fiefs.VoidApprovals(t.Context(), []fiefs.ID{"f1"})
	noErr(t, "removing the passkey", err)
	noErr(t, "approving again", f.fiefs.Approve(t.Context(), "f1", terms(fiefs.ModeApproveEach)))
	f.work(t)
	leased("approved again", true)
}

// TestAReactivatedFiefIsItsAgentsOfNow checks that approving a suspended fief again leases it
// to the plugin installed then, and that it stays suspended while that can't be told.
func TestAReactivatedFiefIsItsAgentsOfNow(t *testing.T) {
	t.Parallel()
	f := newPlacedFixture(t)
	f.open(t, "f1", "2000", fiefs.ModeApproveEach)
	_, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"}, ownerSessionID)
	noErr(t, "killing", err)
	noErr(t, "clearing", f.clear(t, fiefsapp.Scope{Agent: "agent-1"}, newApproval()))
	f.agents.records[0].UID = "uid-two"
	again := &fiefs.Reactivation{Approval: newApproval(), Mode: fiefs.ModeApproveEach}
	f.agents.unsynced = true
	if _, err = f.ledger.Reapprove(t.Context(), "f1", again); !errors.Is(err, viewsapp.ErrPluginsUnknown) {
		t.Errorf("Reapprove with the plugins unknown = %v, want it to say so", err)
	}
	f.agents.unsynced = false
	uid := func() string {
		t.Helper()
		a, readErr := f.store.AccessOf(t.Context(), "f1")
		noErr(t, "reading", readErr)
		return a.AgentUID
	}
	if got := uid(); got != "uid-one" {
		t.Errorf("the suspended fief is leased to %q, want uid-one", got)
	}
	_, err = f.ledger.Reapprove(t.Context(), "f1", again)
	noErr(t, "approving again", err)
	if got := uid(); got != "uid-two" {
		t.Errorf("the reactivated fief is leased to %q, want uid-two", got)
	}
}

// TestNoFiefIsLeasedToNobody checks that an approval of a fief, and one again after a stop,
// is refused while its agent isn't installed, is being uninstalled or can't be told, also
// when nothing was wired to tell it, so that no fief holds money without an agent. The
// approval stays unused: it does what it says once the agent is there.
func TestNoFiefIsLeasedToNobody(t *testing.T) {
	t.Parallel()
	f := newPlacedFixture(t)
	installed := f.agents.records
	refused := func(step string, state fiefs.State, do func(*fiefsapp.Fiefs) error) {
		t.Helper()
		f.agents.records = nil
		if err := do(f.fiefs); !errors.Is(err, fiefsapp.ErrAgentNotInstalled) {
			t.Errorf("%s without the agent = %v, want ErrAgentNotInstalled", step, err)
		}
		f.agents.records = []views.PluginRecord{{Instance: "agent-1", UID: "uid-one", Running: "made-up/agent:1", Deleting: true}}
		if err := do(f.fiefs); !errors.Is(err, fiefsapp.ErrAgentNotInstalled) {
			t.Errorf("%s while the agent is uninstalled = %v, want ErrAgentNotInstalled", step, err)
		}
		f.agents.records = installed
		if err := do(f.fiefs.WithAgentInstalls(nil)); !errors.Is(err, fiefsapp.ErrAgentUnknown) {
			t.Errorf("%s with nothing to ask = %v, want ErrAgentUnknown", step, err)
		}
		if got := f.get(t, "f1").Fief.State; got != state {
			t.Fatalf("%s refused left the fief %s, want %s", step, got, state)
		}
		noErr(t, step, do(f.fiefs))
	}
	f.proposeOnAccount(t)
	rules := f.rules(t, func(*fiefs.RuleSpec) {})
	first := terms(fiefs.ModeApproveEach)
	refused("approving", fiefs.StateProposed, func(s *fiefsapp.Fiefs) error { return s.ApproveWithRules(t.Context(), "f1", first, rules) })
	noErr(t, "activating", f.fiefs.Activate(t.Context(), "f1"))
	_, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"}, ownerSessionID)
	noErr(t, "killing", err)
	noErr(t, "clearing", f.clear(t, fiefsapp.Scope{Agent: "agent-1"}, newApproval()))
	again := &fiefs.Reactivation{Approval: newApproval(), Mode: fiefs.ModeApproveEach}
	refused("approving again", fiefs.StateSuspended, func(s *fiefsapp.Fiefs) error {
		_, againErr := executionapp.New(f.store, executionpg.New(joined(f.pool)), f.sources, s, f.sources, f.outbox).Reapprove(t.Context(), "f1", again)
		return againErr //nolint:wrapcheck // the test wants the error itself
	})
}

// nothingKept is an Auditor that keeps nothing.
type nothingKept struct{}

func (nothingKept) RecordChange(context.Context, *thesisapp.Change) error { return nil }

// saves has the owner save the version after base of the fiefs' thesis, as the core's theses do.
func (f *placedFixture) saves(t *testing.T, base int, within error) error {
	t.Helper()
	theses := thesispg.New(joined(f.pool))
	told := (&access{authorization: f.az, fiefs: f.access}).tellingEdits(nothingKept{}, f.outbox.insert)
	return theses.Save(t.Context(), fiefThesis, base, f.at, draftSaying(t, fmt.Sprintf("Demand lasts, as version %d says.", base+1)), func(ctx context.Context) error { //nolint:wrapcheck // the test reads the store's own error
		if err := told.RecordChange(ctx, &thesisapp.Change{Thesis: fiefThesis, Version: base + 1, Edited: base > 0}); err != nil {
			return err
		}
		return within
	})
}

// TestAnEditReachesTheFiefsOfItsThesis edits a thesis under a leased fief, one that is over and
// one that is only proposed: the leased one's agent may read the new version and no other from
// then on, the versions before it stay for whoever may read the fief's thesis, and the fiefs that
// don't follow it get nothing of what came after them.
func TestAnEditReachesTheFiefsOfItsThesis(t *testing.T) {
	t.Parallel()
	f := newPlacedFixture(t)
	later := func() { f.at = f.at.Add(time.Hour) }
	noErr(t, "saving the thesis", f.saves(t, 0, nil))
	later()
	f.proposeOnAccount(t)
	f.proposeOf(t, "over", "agent-1", "sleeve-1")
	f.proposeOf(t, "proposed", "agent-1", "sleeve-1")
	for _, id := range []fiefs.ID{"f1", "over"} {
		noErr(t, "approving", f.fiefs.Approve(t.Context(), id, terms(fiefs.ModeApproveEach)))
	}
	later()
	noErr(t, "closing", f.fiefs.Expire(t.Context(), "over"))
	f.work(t)
	later()
	if err := f.saves(t, 1, errDown); !errors.Is(err, errDown) || len(f.work(t)) > 0 {
		t.Errorf("an edit that is undone: %v, want errDown and no job", err)
	}
	const account, agent = "account@account:account-1", "agent@agent:agent-1"
	f.wantHeld(t, "before the edit", "f1", account, agent, "1 fief", "1 follower")
	for base := range 2 {
		noErr(t, "editing", f.saves(t, base+1, nil))
		later()
	}
	if placed := slices.Compact(f.work(t)); !slices.Equal(placed, []string{"f1"}) {
		t.Errorf("the edits placed %q, want f1 alone", placed)
	}
	noErr(t, "repairing", f.access.repair(t.Context(), f.az))
	f.wantHeld(t, "after the edits", "f1", account, agent, "1 fief", "2 fief", "3 fief", "3 follower")
	f.wantHeld(t, "after the edits", "over", account, "1 fief")
	f.wantHeld(t, "after the edits", "proposed")
	f.wantViewed(t, "after the edits", []string{account, "1 fief", "2 fief"})
	_, err := f.fiefs.VoidApprovals(t.Context(), []fiefs.ID{"f1"})
	noErr(t, "voiding", err)
	later()
	noErr(t, "editing", f.saves(t, 3, nil))
	f.work(t)
	f.wantHeld(t, "proposed again", "f1", account, "1 fief", "2 fief", "3 fief")
}

// TestWithThePolicyAnEditTellsNobody checks that a core over the grants table enqueues nothing.
func TestWithThePolicyAnEditTellsNobody(t *testing.T) {
	t.Parallel()
	f := newPlacedFixture(t)
	noErr(t, "saving the thesis", f.saves(t, 0, nil))
	f.proposeOnAccount(t)
	noErr(t, "approving", f.fiefs.Approve(t.Context(), "f1", terms(fiefs.ModeApproveEach)))
	f.work(t)
	f.az = authorization{}
	noErr(t, "editing", f.saves(t, 1, nil))
	if placed := jobsOf(t, f.pool); len(placed) > 0 {
		t.Errorf("the edit placed %q, want nothing", placed)
	}
}
