package brokertest

import (
	"context"
	"sync"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Lossy is a connection to any broker that loses the calls to place and cancel a
// test says, as Connection does for its own. It is safe for concurrent use.
type Lossy struct {
	app.Broker

	mu      sync.Mutex
	places  []Fault
	cancels []Fault
	late    []*app.PlaceOrder
}

var _ app.Broker = (*Lossy)(nil)

// FaultNext scripts what goes wrong with the next orders placed, one each:
// LoseReply, LoseRequest or DelayRequest.
func (l *Lossy) FaultNext(faults ...Fault) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.places = append(l.places, faults...)
}

// FaultNextCancel scripts what goes wrong with the next cancels: LoseReply or
// LoseRequest.
func (l *Lossy) FaultNextCancel(faults ...Fault) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.cancels = append(l.cancels, faults...)
}

// Land has the broker get the orders that DelayRequest delayed.
func (l *Lossy) Land(ctx context.Context) {
	l.mu.Lock()
	late := l.late
	l.late = nil
	l.mu.Unlock()
	for _, o := range late {
		// Whether it takes the order is for its events to say.
		_, _ = l.Broker.Place(ctx, o) //nolint:errcheck // see above
	}
}

// Place places the order, unless its fault says otherwise (app.Broker).
func (l *Lossy) Place(ctx context.Context, o *app.PlaceOrder) (execution.BrokerOrderID, error) {
	l.mu.Lock()
	fault := pop(&l.places)
	if fault == DelayRequest {
		l.late = append(l.late, o)
	}
	l.mu.Unlock()
	if fault == LoseRequest || fault == DelayRequest {
		return "", ErrLost
	}
	id, err := l.Broker.Place(ctx, o)
	if fault == LoseReply {
		return "", ErrLost
	}
	return id, err //nolint:wrapcheck // the broker's own answer
}

// Cancel cancels the order, unless its fault says otherwise (app.Broker).
func (l *Lossy) Cancel(ctx context.Context, account ledger.AccountID, ref execution.ClientRef) error {
	l.mu.Lock()
	fault := pop(&l.cancels)
	l.mu.Unlock()
	if fault == LoseRequest {
		return ErrLost
	}
	err := l.Broker.Cancel(ctx, account, ref)
	if fault == LoseReply {
		return ErrLost
	}
	return err //nolint:wrapcheck // the broker's own answer
}
