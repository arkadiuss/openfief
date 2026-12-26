package spicedb_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	"google.golang.org/grpc"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/spicedb"
)

// TestReconcileKeepsWhatAnotherProcessEnded checks that a grant which another process
// ended, relationship and row, after this one read the grants, isn't written back, and
// that a reconcile with nothing to write reads the grants once.
func TestReconcileKeepsWhatAnotherProcessEnded(t *testing.T) {
	t.Parallel()
	f := &fake{}
	s := spicedb.NewSyncer(f)
	grant := identity.Grant{Holder: identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: "ui"}, Target: identity.Household()}
	loads := 0
	load := func(context.Context) (spicedb.Desired, error) {
		loads++
		if loads > 1 {
			return spicedb.Desired{}, nil // ended since, and SpiceDB told
		}
		return spicedb.Desired{Grants: []identity.Grant{grant}}, nil
	}
	if err := s.Reconcile(t.Context(), load); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if slices.ContainsFunc(f.tuples, func(tu spicedb.Tuple) bool { return tu.Subject == "view_plugin:ui" }) {
		t.Errorf("SpiceDB holds %v, want no grant", f.tuples)
	}
	loads = 1
	if err := s.Reconcile(t.Context(), load); err != nil || loads != 2 {
		t.Errorf("a second Reconcile = %v after %d loads, want one", err, loads-1)
	}
}

// crossing is SpiceDB as one process sees it, where something else happens before its
// first write lands, and that write then fails with err if there is one.
type crossing struct {
	*fake

	before func()
	err    error
}

func (c *crossing) WriteRelationships(ctx context.Context, in *v1.WriteRelationshipsRequest, opts ...grpc.CallOption) (*v1.WriteRelationshipsResponse, error) {
	if before := c.before; before != nil {
		c.before = nil
		before()
		if c.err != nil {
			return nil, c.err
		}
	}
	return c.fake.WriteRelationships(ctx, in, opts...)
}

// loader loads what the table holds.
type loader func(context.Context) (spicedb.Desired, error)

// changing loads first, once, and then what the table holds since, after.
func changing(first, after spicedb.Desired) loader {
	loads := 0
	return func(context.Context) (spicedb.Desired, error) {
		loads++
		if loads == 1 {
			return first, nil
		}
		return after, nil
	}
}

// cross reconciles f from outer, and between its reads and its first write lets another
// process reconcile it from inner.
func cross(t *testing.T, f *fake, outer, inner loader) {
	t.Helper()
	c := &crossing{fake: f}
	c.before = func() {
		if err := spicedb.NewSyncer(f).Reconcile(t.Context(), inner); err != nil {
			t.Errorf("the other process's Reconcile: %v", err)
		}
	}
	if err := spicedb.NewSyncer(c).Reconcile(t.Context(), outer); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if c.before != nil {
		t.Fatal("the writes didn't cross")
	}
}

// TestTwoReconcilesThatCross checks that when the writes of two processes cross, one of
// data older than the other's, SpiceDB holds the newer data in the end, whichever write
// lands last. The grant they differ in ended, or had ended with its relationship still
// there and was given again: reading the table once more after the write is all that helps.
func TestTwoReconcilesThatCross(t *testing.T) {
	t.Parallel()
	reader := spicedb.Tuple{Resource: "household:home", Relation: "reader", Subject: "view_plugin:ui"}
	given := spicedb.Desired{Grants: []identity.Grant{{Holder: identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: "ui"}, Target: identity.Household()}}}
	for name, tt := range map[string]struct {
		older, newer spicedb.Desired
		olderLast    bool
	}{
		"the grant ended, the older write last":           {given, spicedb.Desired{}, true},
		"the grant ended, the newer write last":           {given, spicedb.Desired{}, false},
		"the grant was given again, the older write last": {spicedb.Desired{}, given, true},
		"the grant was given again, the newer write last": {spicedb.Desired{}, given, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := &fake{}
			if len(tt.older.Grants) == 0 {
				f.tuples = []spicedb.Tuple{reader}
			}
			outer, inner := changing(tt.older, tt.newer), changing(tt.newer, tt.newer)
			if !tt.olderLast {
				outer, inner = inner, outer
			}
			cross(t, f, outer, inner)
			if got, want := f.has(reader), len(tt.newer.Grants) > 0; got != want {
				t.Errorf("SpiceDB holds the grant = %v, want %v", got, want)
			}
		})
	}
}

// TestAFailedWriteIsNoWrite checks that a reconcile whose write failed says so, though the
// table still holds what it meant to write, and that the next one writes it.
func TestAFailedWriteIsNoWrite(t *testing.T) {
	t.Parallel()
	f := &fake{}
	c := &crossing{fake: f, before: func() {}, err: errSpiceDB}
	s := spicedb.NewSyncer(c)
	load := func(context.Context) (spicedb.Desired, error) {
		return spicedb.Desired{Accounts: []string{"bonds"}}, nil
	}
	if err := s.Reconcile(t.Context(), load); !errors.Is(err, errSpiceDB) || len(f.tuples) != 0 {
		t.Errorf("Reconcile with a failing write = %v, holding %v; want the error", err, f.tuples)
	}
	account := spicedb.Tuple{Resource: "account:bonds", Relation: "household", Subject: "household:home"}
	if err := s.Reconcile(t.Context(), load); err != nil || !f.has(account) {
		t.Errorf("the next Reconcile = %v, holding %v; want the account", err, f.tuples)
	}
}

// TestAReconcileNeverRemovesAGrantGivenMeanwhile checks the order in which a cluster lost
// a grant: a process stores one and writes it between this one's two reads, of the table
// and of SpiceDB, or between those and the write. The grant is there when Reconcile
// returns, and was never deleted, not even briefly. The two processes have a Syncer each,
// so no lock is what keeps it.
func TestAReconcileNeverRemovesAGrantGivenMeanwhile(t *testing.T) {
	t.Parallel()
	for name, beforeWrite := range map[string]bool{"between the two reads": false, "between the reads and the write": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			token := identity.Grant{Holder: identity.GrantHolder{Kind: identity.GrantHolderScriptToken, ID: "00000000000000aa"}, Target: identity.Household()}
			f := &fake{}
			var table spicedb.Desired
			give := func() {
				table.Grants = []identity.Grant{token} // the row first, as every writer does
				if err := spicedb.NewSyncer(f).ProjectGrants(t.Context(), table.Grants); err != nil {
					t.Errorf("the other process's ProjectGrants: %v", err)
				}
			}
			c := &crossing{fake: f, before: func() {}}
			load := func(context.Context) (spicedb.Desired, error) { return table, nil }
			if beforeWrite {
				c.before = give
			} else {
				load = betweenReads(f, &table, give)
			}
			if err := spicedb.NewSyncer(c).Reconcile(t.Context(), load); err != nil {
				t.Fatalf("Reconcile: %v", err)
			}
			wantKept(t, f)
		})
	}
}

// wantKept checks that f holds the token's grant of the household and was never told to
// delete it.
func wantKept(t *testing.T, f *fake) {
	t.Helper()
	const token = "00000000000000aa"
	if !f.has(spicedb.Tuple{Resource: "household:home", Relation: "reader", Subject: "script_token:" + token}) {
		t.Errorf("SpiceDB holds %v, want the grant given meanwhile", f.tuples)
	}
	if deleted(f, token) {
		t.Error("the reconcile deleted a grant in force")
	}
}

// betweenReads loads table and has give happen, once, between that read and those of f,
// whichever of the two comes first.
func betweenReads(f *fake, table *spicedb.Desired, give func()) loader {
	given := false
	return func(context.Context) (spicedb.Desired, error) {
		if given {
			return *table, nil
		}
		given = true
		if f.reads > 0 { // SpiceDB was read before the table
			give()
			return *table, nil
		}
		read := *table
		give()
		return read, nil
	}
}

// deleted reports whether f was ever told to delete a relationship of subject id.
func deleted(f *fake, id string) bool {
	return slices.ContainsFunc(f.writes, func(w *v1.WriteRelationshipsRequest) bool {
		return slices.ContainsFunc(w.GetUpdates(), func(u *v1.RelationshipUpdate) bool {
			return u.GetOperation() == v1.RelationshipUpdate_OPERATION_DELETE && u.GetRelationship().GetSubject().GetObject().GetObjectId() == id
		})
	})
}

// in reads that an account is in sleeve, "" for none.
func in(sleeve string) func(context.Context) (string, error) {
	return func(context.Context) (string, error) { return sleeve, nil }
}

// move is a placement or a removal of an account as the Syncer is told of it.
type move func(*spicedb.Syncer, context.Context, string, func(context.Context) (string, error)) error

// crossMoves has two processes write to f the moves outer and inner of one account, the
// second between what the first reads and its first write, each with what it reads.
func crossMoves(t *testing.T, f *fake, outer, inner move, outerSleeve, innerSleeve func(context.Context) (string, error)) {
	t.Helper()
	c := &crossing{fake: f}
	c.before = func() {
		if err := inner(spicedb.NewSyncer(f), t.Context(), "brokerage", innerSleeve); err != nil {
			t.Errorf("the other process's change: %v", err)
		}
	}
	if err := outer(spicedb.NewSyncer(c), t.Context(), "brokerage", outerSleeve); err != nil {
		t.Fatalf("the change: %v", err)
	}
	if c.before != nil {
		t.Fatal("the writes didn't cross")
	}
}

// moved reads older once, as before a later change was stored, and newer after.
func moved(older, newer string) func(context.Context) (string, error) {
	reads := 0
	return func(context.Context) (string, error) {
		reads++
		if reads == 1 {
			return older, nil
		}
		return newer, nil
	}
}

// TestTwoMovesThatCross checks that of two moves of one account in two processes whose
// writes cross, the later one stays, whichever write lands last, and that the same holds
// for a placement and a removal: SpiceDB holds the sleeve the portfolio says, or none.
func TestTwoMovesThatCross(t *testing.T) {
	t.Parallel()
	place, remove := move((*spicedb.Syncer).AccountPlaced), move((*spicedb.Syncer).AccountUnplaced)
	for name, tt := range map[string]struct {
		first, second move
		older, newer  string
	}{
		"moved twice":             {place, place, "core", "play"},
		"placed and then removed": {place, remove, "core", ""},
		"removed and then placed": {remove, place, "", "play"},
	} {
		t.Run(name+", the first write last", func(t *testing.T) {
			t.Parallel()
			f := &fake{tuples: []spicedb.Tuple{sleeveOf("bonds")}}
			crossMoves(t, f, tt.first, tt.second, moved(tt.older, tt.newer), in(tt.newer))
			wantSleeve(t, f, tt.newer)
		})
		t.Run(name+", the second write last", func(t *testing.T) {
			t.Parallel()
			f := &fake{tuples: []spicedb.Tuple{sleeveOf("bonds")}}
			crossMoves(t, f, tt.second, tt.first, in(tt.newer), moved(tt.older, tt.newer))
			wantSleeve(t, f, tt.newer)
		})
	}
}

// sleeveOf is the relationship of the account brokerage to sleeve.
func sleeveOf(sleeve string) spicedb.Tuple {
	return spicedb.Tuple{Resource: "account:brokerage", Relation: "sleeve", Subject: "sleeve:" + sleeve}
}

// wantSleeve checks that f holds brokerage in sleeve and in no other, or in none for "".
func wantSleeve(t *testing.T, f *fake, sleeve string) {
	t.Helper()
	for _, s := range []string{"bonds", "core", "play"} {
		if got := f.has(sleeveOf(s)); got != (s == sleeve) {
			t.Errorf("SpiceDB holds the account in %s = %v, want it in %q only", s, got, sleeve)
		}
	}
}

// TestATableThatNeverStopsChanging checks that a reconcile whose every write is older
// than the table by the time it lands says so, and doesn't report success.
func TestATableThatNeverStopsChanging(t *testing.T) {
	t.Parallel()
	loads := 0
	load := func(context.Context) (spicedb.Desired, error) {
		loads++
		return spicedb.Desired{Accounts: []string{"account-" + strconv.Itoa(loads)}}, nil
	}
	if err := spicedb.NewSyncer(&fake{}).Reconcile(t.Context(), load); !errors.Is(err, spicedb.ErrUnsettled) {
		t.Errorf("Reconcile = %v, want ErrUnsettled", err)
	}
}

// TestAWriteWaitsNoLongerThanItsCaller checks that a revocation, and any other write, whose
// caller has a deadline ends with it while a reconcile holds the Syncer's turn, as one that
// reads a locked table does, and that writes go on once that reconcile has ended.
func TestAWriteWaitsNoLongerThanItsCaller(t *testing.T) {
	t.Parallel()
	s := spicedb.NewSyncer(&fake{})
	reading, hung := make(chan struct{}), make(chan error)
	ctx, end := context.WithCancel(t.Context())
	defer end()
	go func() {
		hung <- s.Reconcile(ctx, func(ctx context.Context) (spicedb.Desired, error) {
			close(reading)
			<-ctx.Done()
			return spicedb.Desired{}, ctx.Err()
		})
	}()
	<-reading
	grants := []identity.Grant{{Holder: identity.GrantHolder{Kind: identity.GrantHolderScriptToken, ID: "00000000000000aa"}, Target: identity.Household()}}
	for name, write := range map[string]func(context.Context) error{
		"a revocation": func(ctx context.Context) error { return s.UnprojectGrants(ctx, grants) },
		"a grant":      func(ctx context.Context) error { return s.ProjectGrants(ctx, grants) },
		"a placement":  func(ctx context.Context) error { return s.AccountPlaced(ctx, "bonds", in("core")) },
		"a reconcile":  func(ctx context.Context) error { return s.Reconcile(ctx, fixed(spicedb.Desired{})) },
	} {
		short, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
		done := make(chan error, 1)
		go func() { done <- write(short) }()
		select {
		case err := <-done:
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("%s = %v, want its deadline", name, err)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s waited on after its deadline", name)
		}
		cancel()
	}
	end()
	if err := <-hung; !errors.Is(err, context.Canceled) {
		t.Errorf("the reconcile = %v, want its context's end", err)
	}
	if err := s.UnprojectGrants(t.Context(), grants); err != nil {
		t.Errorf("a revocation after it: %v", err)
	}
}
