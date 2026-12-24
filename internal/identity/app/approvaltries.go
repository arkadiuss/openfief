package app

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// tryGrace is how long a context's part whose time is up has to return.
const tryGrace = time.Second

const (
	// poolShare is which part of a pool the calls may hold: one in so many.
	poolShare = 4
	// minCalls is how many calls may run at once at least.
	minCalls = 2
)

// Callbacks bounds how many calls of the parts the contexts have in approvals,
// ApprovalTakers and ApprovalEnders, run at once in transactions of their own,
// and so how many database connections they hold, whatever they do. It counts
// each from its start until it returned, hung or not, on the owner's side and the
// job's together: a process has one, given to WithApprovalKinds and to every
// NewApprovals.
//
// Each kind served has one of the calls to itself, and all share the rest. So
// however many calls of other kinds hang, one of this kind still runs. That takes as
// many calls as kinds, which CallbacksOf sees to.
//
// It doesn't count what a context does in its own transaction, such as the
// change of Approvals.Use: that connection is the context's.
type Callbacks struct {
	limit, kinds int
	full         func(FullCallbacks)

	mu    sync.Mutex
	tries map[identity.ApprovalID]*try
	// changed is closed, and made anew, when a try ends or is given up.
	changed chan struct{}
}

// FullCallbacks says that calls that hang leave no room for another of Kind.
type FullCallbacks struct {
	Kind identity.ApprovalKind
	// Hung is how many calls hang, of any kind, and Limit how many may run at once.
	Hung, Limit int
}

// NewCallbacks returns a bound of limit calls at once, at least one, for so many
// kinds. full, when it isn't nil, hears of each call that hangs and leaves its kind
// no room: until one returns, that kind's approvals are refused and its ends stay
// owed.
func NewCallbacks(limit, kinds int, full func(FullCallbacks)) *Callbacks {
	return &Callbacks{limit: max(limit, 1), kinds: kinds, full: full, tries: map[identity.ApprovalID]*try{}, changed: make(chan struct{})}
}

// ErrTooFewConnections reports a pool too small to keep each kind of approval a
// call and the rest of the core a connection.
var ErrTooFewConnections = errors.New("the core's pool has too few connections for its kinds of approval")

// CallbacksOf returns the bound for a pool of conns database connections: a
// quarter of them, or as many as there are kinds or two when that is more, but
// always one less than the pool has. It fails with an error wrapping
// ErrTooFewConnections when that leaves a kind without a call of its own.
func CallbacksOf(conns, kinds int, full func(FullCallbacks)) (*Callbacks, error) {
	if kinds > 0 && conns <= kinds {
		return nil, fmt.Errorf("%w: %d for %d kinds", ErrTooFewConnections, conns, kinds)
	}
	return NewCallbacks(min(max(conns/poolShare, kinds, minCalls), conns-1), kinds, full), nil
}

// Limit returns how many calls may run at once.
func (c *Callbacks) Limit() int { return c.limit }

// try is one call of the part a context has in an approval, an ApprovalTaker or
// an ApprovalEnder, in a transaction of its own that one goroutine owns from its
// start to its end. Whoever waits for it only stops waiting: nothing else ever
// touches that transaction.
type try struct {
	id   identity.ApprovalID
	kind identity.ApprovalKind
	done chan error
	// Guarded by Callbacks.mu: over once the goroutine is, given up once nobody
	// waits any more, and settled once the part returned in time.
	over, givenUp, settled bool
}

// room is what a start found.
type room int

const (
	roomFree room = iota
	// roomLater: calls that somebody still waits for are in the way.
	roomLater
	// roomNone: calls that hang are in the way, and nobody can say how long.
	roomNone
)

// start returns the call for the approval id, of kind, once there is room for
// it, or false when there is none within wait, or only once a call that hangs
// returns. There is one call at a time for an approval. Whoever starts one opens its
// transaction afterwards, and holds no other connection meanwhile.
func (c *Callbacks) start(ctx context.Context, id identity.ApprovalID, kind identity.ApprovalKind, wait time.Duration) (*try, bool) {
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	for {
		t, found, changed := c.enter(id, kind)
		if found != roomLater {
			return t, found == roomFree
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return nil, false
		}
	}
}

// enter counts a call for the approval id, of kind, if there is room, and
// otherwise returns what tells of a change.
func (c *Callbacks) enter(id identity.ApprovalID, kind identity.ApprovalKind) (*try, room, <-chan struct{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if found := c.roomFor(id, kind); found != roomFree {
		return nil, found, c.changed
	}
	t := &try{id: id, kind: kind, done: make(chan error, 1)}
	c.tries[id] = t
	return t, roomFree, nil
}

// roomFor says whether there is room for a call for the approval id, of kind.
// The caller holds c.mu.
func (c *Callbacks) roomFor(id identity.ApprovalID, kind identity.ApprovalKind) room {
	same := c.tries[id]
	switch {
	case c.taken(kind, true) || (same != nil && same.givenUp):
		return roomNone
	case c.taken(kind, false) || same != nil:
		return roomLater
	}
	return roomFree
}

// taken reports whether the calls that run, or only those of them that hang, leave
// no room for one of kind. A kind that has one may have another only if that leaves
// one for each kind that has none. The caller holds c.mu.
func (c *Callbacks) taken(kind identity.ApprovalKind, hung bool) bool {
	all, ofKind := 0, map[identity.ApprovalKind]int{}
	for _, t := range c.tries {
		if t.givenUp || !hung {
			all++
			ofKind[t.kind]++
		}
	}
	if ofKind[kind] > 0 {
		all += max(c.kinds-len(ofKind), 0)
	}
	return all >= c.limit
}

// tell wakes every start that waits. The caller holds c.mu.
func (c *Callbacks) tell() {
	close(c.changed)
	c.changed = make(chan struct{})
}

// await waits for t and returns how it went, or false when it still ran a grace after limit, or
// after ctx was over: then t counts as hung until it returns. A try that settled
// in time is waited for until it committed or not, so its answer is never lost.
func (c *Callbacks) await(ctx context.Context, t *try, limit time.Duration) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	select {
	case err := <-t.done:
		return true, err
	case <-ctx.Done():
	}
	select { // one that heeds ctx is about to return
	case err := <-t.done:
		return true, err
	case <-time.After(tryGrace):
	}
	if c.giveUp(t) {
		return false, nil
	}
	return true, <-t.done
}

// giveUp counts t as hung, unless it settled or is over, and says so when that
// leaves its kind no room.
func (c *Callbacks) giveUp(t *try) bool {
	hung, full := c.countHung(t)
	if full && c.full != nil {
		c.full(FullCallbacks{Kind: t.kind, Hung: hung, Limit: c.limit})
	}
	return hung > 0
}

// countHung counts t as hung, unless it settled or is over, and returns how many
// calls hang then, none if t doesn't, and whether they leave its kind no room.
func (c *Callbacks) countHung(t *try) (int, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if t.settled || t.over {
		return 0, false
	}
	t.givenUp = true
	c.tell()
	hung := 0
	for _, other := range c.tries {
		if other.givenUp {
			hung++
		}
	}
	return hung, c.taken(t.kind, true)
}

// settle reports whether what t did may be kept: not once it was given up,
// since whoever waited said then that it wasn't.
func (c *Callbacks) settle(t *try) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	t.settled = !t.givenUp
	return t.settled
}

// returned notes that t is over, hung or not.
func (c *Callbacks) returned(t *try) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t.over = true
	delete(c.tries, t.id)
	c.tell()
}
