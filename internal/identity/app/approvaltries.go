package app

import (
	"context"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

const (
	// tryGrace is how long a context's part whose time is up has to return.
	tryGrace = time.Second
	// maxHung is how many tries of one kind may hang at once (hungTries).
	maxHung = 2
)

// try is one call of the part a context has in an approval, an ApprovalTaker or
// an ApprovalEnder, in a transaction of its own that one goroutine owns from its
// start to its end. Whoever waits for it only stops waiting: nothing else ever
// touches that transaction.
type try struct {
	id   identity.ApprovalID
	kind identity.ApprovalKind
	done chan error
	// Guarded by hungTries.mu: over once the goroutine is, given up once nobody
	// waits any more, and settled once the part returned in time.
	over, givenUp, settled bool
}

func newTry(id identity.ApprovalID, kind identity.ApprovalKind) *try {
	return &try{id: id, kind: kind, done: make(chan error, 1)}
}

// hungTries are the tries that outlived their limit and still run. Each keeps a
// goroutine and a database connection, so there are few: the same approval isn't
// tried again meanwhile, nor any of a kind that has maxHung.
type hungTries struct {
	mu    sync.Mutex
	tries map[identity.ApprovalID]*try
}

func newHungTries() *hungTries {
	return &hungTries{tries: map[identity.ApprovalID]*try{}}
}

// has reports whether the approval id, of kind, can't be tried now.
func (h *hungTries) has(id identity.ApprovalID, kind identity.ApprovalKind) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := 0
	for _, t := range h.tries {
		if t.kind == kind {
			n++
		}
	}
	return h.tries[id] != nil || n >= maxHung
}

// await waits for t and returns how it went, or false when it still ran a grace after limit, or
// after ctx was over: then t counts as hung until it returns. A try that settled
// in time is waited for until it committed or not, so its answer is never lost.
func (h *hungTries) await(ctx context.Context, t *try, limit time.Duration) (bool, error) {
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
	if h.giveUp(t) {
		return false, nil
	}
	return true, <-t.done
}

// giveUp counts t as hung, unless it settled or is over.
func (h *hungTries) giveUp(t *try) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if t.settled || t.over {
		return false
	}
	t.givenUp = true
	h.tries[t.id] = t
	return true
}

// settle reports whether what t did may be kept: not once it was given up,
// since whoever waited said then that it wasn't.
func (h *hungTries) settle(t *try) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	t.settled = !t.givenUp
	return t.settled
}

// returned notes that t is over, hung or not.
func (h *hungTries) returned(t *try) {
	h.mu.Lock()
	defer h.mu.Unlock()
	t.over = true
	if h.tries[t.id] == t {
		delete(h.tries, t.id)
	}
}
