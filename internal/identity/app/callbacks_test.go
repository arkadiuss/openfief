package app_test

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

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
// nor more of one kind than half of it, and all go through.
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
		n.check(t, string(kind), 2)
	}
	if left := f.settle(t); len(left) != 0 || len(f.store.allOwed()) != 0 {
		t.Errorf("SettleEnds left %+v, and %d are owed", left, len(f.store.allOwed()))
	}
}

// TestHungKindLeavesRoomForAnother checks that a kind whose taker never returns
// has its approvals refused, and that another kind's calls still run.
func TestHungKindLeavesRoomForAnother(t *testing.T) {
	t.Parallel()
	var (
		f    = newApprovalFixture(t)
		hang = make(chan struct{})
		k    = &taker{take: func(context.Context, app.Approve) (identity.ApprovalVerdict, error) {
			<-hang
			return identity.ApprovalVerdict{}, errChange
		}}
	)
	t.Cleanup(func() { close(hang) })
	f.serve(app.ApprovalKinds{
		kindChange: {Lifetime: lifetime, Taker: k, TakerTimeout: 10 * time.Millisecond},
		kindTold:   {Lifetime: lifetime, Ender: f.ended},
	})
	for _, subject := range []string{"subject-1", "subject-2", "subject-3"} {
		id := f.request(t, changeItem(subject, "b"))
		_, err := f.finish(t, f.sign(t, id))
		wantErr(t, "FinishApproval", err, app.ErrTakerTimeout)
		f.wantNotTaken(t, id)
	}
	told := changeItem("subject-9", "b")
	told.Kind = kindTold
	id := f.request(t, told)
	_, err := f.auth.DenyApproval(t.Context(), local, f.token, id)
	must(t, "DenyApproval", err)
	f.wantTold(t, string(id)+" denied")
}
