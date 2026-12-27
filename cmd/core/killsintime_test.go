package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/killing"
)

// cancelsWithin is how long after the core has a signed kill the cancels of all that is open at the
// broker by then may be sent (D-233).
const cancelsWithin = 5 * time.Second

// timedBroker notes when it is first asked to cancel each order.
type timedBroker struct {
	executionapp.Broker

	mu     sync.Mutex
	asked  map[execution.ClientRef]time.Time
	listed func()
}

func (b *timedBroker) Cancel(ctx context.Context, account ledger.AccountID, r execution.ClientRef) error {
	b.mu.Lock()
	if b.asked[r].IsZero() {
		b.asked[r] = time.Now()
	}
	b.mu.Unlock()
	return b.Broker.Cancel(ctx, account, r) //nolint:wrapcheck // as the broker itself
}

// OpenOrders calls listed once, after the list is read.
func (b *timedBroker) OpenOrders(ctx context.Context, account ledger.AccountID) ([]execution.ReportedOrder, error) {
	orders, err := b.Broker.OpenOrders(ctx, account)
	b.mu.Lock()
	do := b.listed
	b.listed = nil
	b.mu.Unlock()
	if do != nil {
		do()
	}
	return orders, err //nolint:wrapcheck // as the broker itself
}

// onceListed has do called after the next list of open orders is read.
func (b *timedBroker) onceListed(do func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.listed = do
}

// wantAsked fails the test unless the cancel of each order was first asked for within d of began.
func (b *timedBroker) wantAsked(t *testing.T, began time.Time, d time.Duration, refs ...execution.ClientRef) {
	t.Helper()
	b.mu.Lock()
	defer b.mu.Unlock()
	var last time.Duration
	for _, r := range refs {
		at := b.asked[r]
		if at.IsZero() {
			t.Errorf("no cancel of %s was asked for", r)
			continue
		}
		last = max(last, at.Sub(began))
	}
	t.Logf("the last of %d cancels was sent after %s", len(refs), last.Round(time.Millisecond))
	if last > d {
		t.Errorf("the last cancel was sent after %s, want at most %s", last, d)
	}
}

// newTimedFixture returns a gateway with a small pool, over a broker that notes the cancels.
func newTimedFixture(t *testing.T) (*gatewayFixture, *timedBroker) {
	t.Helper()
	f := newGatewayFixtureOn(t, newLedgerFixtureOf(t, func(cfg *pgxpool.Config) { cfg.MaxConns = fewConns }))
	b := &timedBroker{Broker: f.brokers, asked: map[execution.ClientRef]time.Time{}}
	f.through = b
	f.restart(t, gatewayParams())
	return f, b
}

// severalFiefs opens fiefs with orders open at the broker and one not sent yet each, and returns the
// references of the open ones and the intents of the others.
func (f *gatewayFixture) severalFiefs(t *testing.T, ids ...fiefs.ID) (sent []execution.ClientRef, unsent []string) { //nolint:nonamedreturns // they say which is which
	t.Helper()
	const each = 3
	sent, unsent = make([]execution.ClientRef, 0, each*len(ids)), make([]string, 0, len(ids))
	for _, id := range ids {
		f.trading(t, id)
		for n := range each {
			intent := fmt.Sprintf("%s-sent-%d", id, n)
			noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, id, intent, execution.SideBuy, 1)))
			sent = append(sent, ref(id, intent))
		}
	}
	for _, id := range ids {
		intent := string(id) + "-unsent"
		f.routed(t, id, intent, execution.SideBuy, 1)
		unsent = append(unsent, intent)
	}
	f.wantBroker(t, len(sent), len(sent))
	return sent, unsent
}

// TestAKillCancelsInTimeWithThePoolFull kills several fiefs, one of them locked, while every connection
// of the core's pool is taken: all the cancels are sent in time. What had to wait, the locked fief and
// the intents without an order, is stopped by ResumeKills and CancelOrders, and nothing more is placed.
func TestAKillCancelsInTimeWithThePoolFull(t *testing.T) {
	t.Parallel()
	f, b := newTimedFixture(t)
	ids := []fiefs.ID{"fief-1", "fief-2", "fief-3", "fief-4", "fief-5"}
	sent, unsent := f.severalFiefs(t, ids...)
	unlock := f.holdRow(t, "fief-3")
	free := f.holdEveryConnection(t)
	defer free()
	began := time.Now()
	out, err := f.gateway.Kill(t.Context(), ownerSigned(fiefsapp.Scope{}))
	t.Logf("the kill took %s: %v", time.Since(began).Round(time.Millisecond), err)
	if err == nil || errors.Is(err, fiefsapp.ErrKillUnrecorded) || out.Unbooked == nil {
		t.Errorf("the kill: %v, unbooked %v; want it recorded with the locked fief left, and nothing booked", err, out.Unbooked)
	}
	b.wantAsked(t, began, cancelsWithin, sent...)
	f.wantBroker(t, len(sent), 0)
	unlock()
	free()
	for _, id := range unsent {
		f.want(t, id, "routed")
	}
	noErr(t, "going on with the kill", f.gateway.ResumeKills(t.Context()))
	noErr(t, "going on with the cancels", f.gateway.CancelOrders(t.Context()))
	for _, id := range ids {
		f.wantFief(t, id, fiefs.StateSuspended, fiefs.SuspensionKill)
	}
	f.run(t)
	for _, id := range unsent {
		if got := f.state(t, id); got == "routed" {
			t.Errorf("intent %s is still %q", id, got)
		}
	}
	f.wantBroker(t, len(sent), 0)
}

// TestAKillSweepsWhatReachesTheBrokerLate has an order reach the broker just after the kill read its open
// orders, while the ledger can't list the fief's: only the broker's list has it, and the next sweep finds it
// there long before the kill is over.
func TestAKillSweepsWhatReachesTheBrokerLate(t *testing.T) {
	t.Parallel()
	f, b := newTimedFixture(t)
	f.trading(t, "fief-1")
	f.placingFails(t, f.routed(t, "fief-1", "buy-1", execution.SideBuy, 1), brokertest.DelayRequest)
	f.wantBroker(t, 0, 0)
	f.gatewayStore.hang("Working")
	defer f.holdEveryConnection(t)()
	var landed time.Time
	b.onceListed(func() {
		landed = time.Now()
		f.conn.Land()
	})
	_, err := f.gateway.Kill(t.Context(), ownerSigned(fiefsapp.Scope{}))
	took := time.Since(landed)
	if err == nil {
		t.Error("the kill is done, want its orders unlisted")
	}
	if took < 3*time.Second {
		t.Errorf("the kill was over %s after the order landed, too soon to tell a sweep from its end", took)
	}
	b.wantAsked(t, landed, 2*time.Second, ref("fief-1", "buy-1"))
	f.wantBroker(t, 1, 0)
}

// TestAKillDoesntWaitForThePasskeysRow has something hold the row of the passkey that signed a kill, and
// every connection of the core's pool: the kill goes on, and its cancels are sent in time.
func TestAKillDoesntWaitForThePasskeysRow(t *testing.T) {
	t.Parallel()
	f, b := newTimedFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 1)
	apart, err := pgxpool.NewWithConfig(t.Context(), f.pool.Config())
	noErr(t, "connecting apart", err)
	t.Cleanup(apart.Close)
	owner := ownerOf(t, apart, &authConfig{ApprovalKinds: identityapp.ApprovalKinds{}})
	k := f.switchOver(nil, f.gateway, quiet())
	k.signer = owner.auth
	id, cred := owner.signsKill(t, k, agentOne())
	tx, err := apart.Begin(t.Context())
	noErr(t, "opening a transaction", err)
	defer func() { noErr(t, "letting go", tx.Rollback(context.WithoutCancel(t.Context()))) }()
	_, err = tx.Exec(t.Context(), "SELECT FROM identity.passkeys FOR UPDATE")
	noErr(t, "holding the passkey", err)
	defer f.holdEveryConnection(t)()
	began := time.Now()
	got, err := k.Kill(t.Context(), owner.owns(), id, cred)
	noErr(t, "the kill", err)
	if got.Outcome == views.KillNotRecorded || !slices.ContainsFunc(got.Fiefs, func(o views.KilledFief) bool { return o.State == "suspended" }) {
		t.Errorf("the kill did %+v, want fief-1 suspended", got)
	}
	b.wantAsked(t, began, cancelsWithin/2, ref("fief-1", "buy-1"))
	f.wantBroker(t, 1, 0)
	if _, err := k.Kill(t.Context(), owner.owns(), id, cred); !errors.Is(err, killing.ErrCeremonyOver) {
		t.Errorf("the same signature again: %v, want %v", err, killing.ErrCeremonyOver)
	}
}
