package agenttools

import (
	"context"
	"fmt"
	"sync"
	"time"
)

const (
	// callsPerSecond is how many calls an agent may make a second for as long as it likes, and
	// callsAtOnce how many it may make at once after a pause: more than a wake needs that reads
	// 400 days of a hundred instruments and sends 50 intents.
	callsPerSecond = 10
	callsAtOnce    = 300
	// callsTogether is how many of an agent's calls the core works on at the same time. The
	// others wait, so that one agent can't take every connection to the database.
	callsTogether = 4
)

// callLimits bound the calls of each install of an agent, reads included, before any of them
// reaches the database. How many intents it may send is a rule of its fief (D-242).
type callLimits struct {
	now func() time.Time
	mu  *sync.Mutex
	of  map[Caller]*callLimit
}

// callLimit is that of one install.
type callLimit struct {
	// paid is when the calls made so far are made up for, at callsPerSecond.
	paid    time.Time
	running chan struct{}
}

func newCallLimits(now func() time.Time) callLimits {
	return callLimits{now: now, mu: &sync.Mutex{}, of: map[Caller]*callLimit{}}
}

// count counts a call of the caller and returns its limit, or nil when it is over the rate, which
// isn't counted.
func (l callLimits) count(c Caller) *callLimit {
	l.mu.Lock()
	defer l.mu.Unlock()
	of, ok := l.of[c]
	if !ok {
		of = &callLimit{running: make(chan struct{}, callsTogether)}
		l.of[c] = of
	}
	const each = time.Second / callsPerSecond
	now := l.now()
	paid := of.paid
	if paid.Before(now) {
		paid = now
	}
	if paid = paid.Add(each); paid.Sub(now) > callsAtOnce*each {
		return nil
	}
	of.paid = paid
	return of
}

// take counts a call and waits for its place, which the func it returns gives back. It fails with
// ErrTooMany over the rate, and when ctx ends first.
func (l callLimits) take(ctx context.Context, c Caller) (func(), error) {
	of := l.count(c)
	if of == nil {
		return nil, ErrTooMany
	}
	select {
	case of.running <- struct{}{}:
		return func() { <-of.running }, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("waiting for the agent's other calls: %w", ctx.Err())
	}
}
