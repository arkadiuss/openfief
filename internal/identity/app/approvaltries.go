package app

import (
	"context"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// tryGrace is how long a context's part whose time is up has to return.
const tryGrace = time.Second

const (
	// poolShare is which part of a pool the calls may hold: one in so many.
	poolShare = 4
	// kindShare is which part of the calls one kind may have, and so the least
	// calls that leave room for another.
	kindShare = 2
)

// Callbacks bounds how many calls of the parts the contexts have in approvals,
// ApprovalTakers and ApprovalEnders, run at once in transactions of their own,
// and so how many database connections they hold, whatever they do. It counts
// each from its start until it returned, hung or not, on the owner's side and the
// job's together: a process has one, given to WithApprovalKinds and to every
// NewApprovals. No kind gets more than half, so one whose part hangs leaves
// room for another.
//
// It doesn't count what a context does in its own transaction, such as the
// change of Approvals.Use: that connection is the context's.
type Callbacks struct {
	limit, perKind int

	mu    sync.Mutex
	tries map[identity.ApprovalID]*try
	// changed is closed, and made anew, when a try ends or is given up.
	changed chan struct{}
}

// NewCallbacks returns a bound of limit calls at once, at least one.
func NewCallbacks(limit int) *Callbacks {
	limit = max(limit, 1)
	return &Callbacks{limit: limit, perKind: max(limit/kindShare, 1), tries: map[identity.ApprovalID]*try{}, changed: make(chan struct{})}
}

// CallbacksOf returns the bound for a pool of conns database connections: a
// quarter of them, and at least two, so that one kind isn't all of it.
func CallbacksOf(conns int) *Callbacks { return NewCallbacks(max(conns/poolShare, kindShare)) }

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
	full := func(in func(*try) bool) bool {
		all, ofKind := 0, 0
		for _, t := range c.tries {
			if in(t) {
				all++
				if t.kind == kind {
					ofKind++
				}
			}
		}
		return all >= c.limit || ofKind >= c.perKind
	}
	same := c.tries[id]
	switch {
	case full(func(t *try) bool { return t.givenUp }) || (same != nil && same.givenUp):
		return roomNone
	case full(func(*try) bool { return true }) || same != nil:
		return roomLater
	}
	return roomFree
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

// giveUp counts t as hung, unless it settled or is over.
func (c *Callbacks) giveUp(t *try) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if t.settled || t.over {
		return false
	}
	t.givenUp = true
	c.tell()
	return true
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
