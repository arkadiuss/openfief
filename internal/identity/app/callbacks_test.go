package app_test

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// inFlight counts the calls of takers and enders that run at once, and how many
// did at most.
type inFlight struct{ now, most atomic.Int32 }

// enter counts a call until what it returns is called.
func (n *inFlight) enter() func() {
	for now, most := n.now.Add(1), n.most.Load(); now > most && !n.most.CompareAndSwap(most, now); most = n.most.Load() {
		continue
	}
	return func() { n.now.Add(-1) }
}

// check checks that no more than limit calls of what ran at once.
func (n *inFlight) check(t *testing.T, what string, limit int32) {
	t.Helper()
	if most := n.most.Load(); most > limit {
		t.Errorf("%d calls of %s ran at once, want at most %d", most, what, limit)
	}
}

// slowRules returns the rules of a kind whose taker and ender are slow, and are
// counted in all and ofKind as they run.
func slowRules(all, ofKind *inFlight) app.ApprovalRules {
	slow := func() {
		defer all.enter()()
		defer ofKind.enter()()
		<-time.After(20 * time.Millisecond)
	}
	return app.ApprovalRules{
		Lifetime: lifetime,
		Ender:    enderFunc(func(context.Context) error { slow(); return nil }),
		Taker: &taker{take: func(context.Context, app.Approve) (identity.ApprovalVerdict, error) {
			slow()
			return identity.ApprovalVerdict{Outcome: identity.ApprovalNotTaken, Rule: "price.band", Reason: "no_quote"}, nil
		}},
	}
}

// requestOf asks for an approval of kind for subject, which expires at until, or
// after the kind's lifetime.
func (f *approvalFixture) requestOf(t *testing.T, kind identity.ApprovalKind, subject string, until time.Time) identity.ApprovalID {
	t.Helper()
	item := changeItem(subject, "b")
	item.Kind = kind
	r, err := f.approvals.Request(t.Context(), item, until)
	must(t, "Request", err)
	return r.ID
}

// TestCallbacksInFlightAreBounded has the owner deny many requests at once, and
// approve one, while the job lets go of others that expired, all in contexts that
// are slow but return in time. Never do more run at once than the process's bound,
// nor so many of one kind that another has none left, and all go through.
func TestCallbacksInFlightAreBounded(t *testing.T) {
	t.Parallel()
	const each = 6
	var (
		f      = newApprovalFixture(t)
		all    inFlight
		byKind = map[identity.ApprovalKind]*inFlight{kindChange: {}, kindTold: {}, "test.other": {}}
		kinds  = app.ApprovalKinds{}
		calls  sync.WaitGroup
	)
	for kind, n := range byKind {
		kinds[kind] = slowRules(&all, n)
	}
	f.serve(kinds)
	denied := make([]identity.ApprovalID, 0, each*len(kinds))
	for kind := range kinds {
		for i := range each {
			denied = append(denied, f.requestOf(t, kind, "denied-"+strconv.Itoa(i), time.Time{}))
			f.requestOf(t, kind, "expired-"+strconv.Itoa(i), f.clock.now().Add(time.Minute))
		}
	}
	f.clock.set(f.clock.now().Add(time.Minute))
	proof := f.sign(t, f.requestOf(t, kindChange, "approved", time.Time{}))
	_, err := f.approvals.ExpireDue(t.Context())
	must(t, "ExpireDue", err)
	call := func(what string, do func() error) {
		calls.Go(func() {
			if err := do(); err != nil {
				t.Errorf("%s: %v", what, err)
			}
		})
	}
	for _, id := range denied {
		call("DenyApproval", func() error { _, err := f.auth.DenyApproval(t.Context(), local, f.token, id); return wrap(err) })
	}
	call("FinishApproval", func() error { _, err := f.finish(t, proof); return err })
	call("SettleEnds", func() error { _, err := f.approvals.SettleEnds(t.Context()); return wrap(err) })
	calls.Wait()
	all.check(t, "all kinds", 4)
	for kind, n := range byKind {
		n.check(t, string(kind), 2) // of four, one is kept for each of the other two
	}
	if left := f.settle(t); len(left) != 0 || len(f.store.allOwed()) != 0 {
		t.Errorf("SettleEnds left %+v, and %d are owed", left, len(f.store.allOwed()))
	}
}

// TestHungKindsLeaveRoomForAnother checks that kinds whose takers never return have
// their approvals refused, that the core hears of it once they leave no room, and
// that another kind's calls still run.
func TestHungKindsLeaveRoomForAnother(t *testing.T) {
	t.Parallel()
	const other = identity.ApprovalKind("test.other")
	for name, tt := range map[string]struct {
		hung []identity.ApprovalKind
		// full is who is heard to have no room left.
		full []app.FullCallbacks
	}{
		"one kind": {[]identity.ApprovalKind{kindChange}, []app.FullCallbacks{{Kind: kindChange, Hung: 2, Limit: 4}}},
		"two kinds": {[]identity.ApprovalKind{kindChange, other}, []app.FullCallbacks{
			{Kind: kindChange, Hung: 2, Limit: 4}, {Kind: other, Hung: 3, Limit: 4},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var (
				f    = newApprovalFixture(t)
				hang = make(chan struct{})
				k    = &taker{take: func(context.Context, app.Approve) (identity.ApprovalVerdict, error) {
					<-hang
					return identity.ApprovalVerdict{}, errChange
				}}
				stuck = app.ApprovalRules{Lifetime: lifetime, Taker: k, TakerTimeout: 10 * time.Millisecond}
				full  []app.FullCallbacks
			)
			t.Cleanup(func() { close(hang) })
			f.serveWithin(app.ApprovalKinds{kindChange: stuck, other: stuck, kindTold: {Lifetime: lifetime, Ender: f.ended}},
				app.NewCallbacks(4, 3, func(c app.FullCallbacks) { full = append(full, c) }))
			for _, kind := range tt.hung {
				for _, subject := range []string{"subject-1", "subject-2", "subject-3"} {
					id := f.requestOf(t, kind, subject, time.Time{})
					_, err := f.finish(t, f.sign(t, id))
					wantErr(t, "FinishApproval", err, app.ErrTakerTimeout)
					f.wantNotTaken(t, id)
				}
			}
			id := f.requestOf(t, kindTold, "subject-9", time.Time{})
			_, err := f.auth.DenyApproval(t.Context(), local, f.token, id)
			must(t, "DenyApproval", err)
			f.wantTold(t, string(id)+" denied")
			if diff := cmp.Diff(tt.full, full); diff != "" {
				t.Errorf("heard to be full (-want +got):\n%s", diff)
			}
		})
	}
}

// TestCallbacksOf checks how many calls hang before there is no room for another
// kind, over pools of all sizes: each kind has one to itself and the rest of the core
// a connection, and a pool too small for that is refused.
func TestCallbacksOf(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ conns, kinds, limit int }{{1, 0, 1}, {2, 1, 1}, {4, 0, 2}, {4, 1, 2}, {4, 3, 3}, {16, 3, 4}, {16, 6, 6}, {7, 6, 6}, {4, 4, 0}, {2, 3, 0}, {1, 1, 0}} {
		calls, err := app.CallbacksOf(tt.conns, tt.kinds, nil)
		if tt.limit == 0 {
			wantErr(t, fmt.Sprintf("CallbacksOf(%d connections, %d kinds)", tt.conns, tt.kinds), err, app.ErrTooFewConnections)
			continue
		}
		if err != nil || calls.Limit() != tt.limit {
			t.Errorf("CallbacksOf(%d connections, %d kinds) = %v, %v; want %d calls", tt.conns, tt.kinds, calls, err, tt.limit)
		}
	}
}
