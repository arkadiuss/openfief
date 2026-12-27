package main

import (
	"bytes"
	"context"
	"io"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
)

// lossyConn is a connection to PostgreSQL that breaks once: after the server has answered the commit
// that stores an intent, and before the core has read that.
type lossyConn struct {
	net.Conn

	// lose says that the answer to the next such commit is to get lost, for all connections of a pool.
	lose *atomic.Bool
	// stores is set once the connection's transaction stores an intent, and lost once its commit went out.
	stores, lost atomic.Bool
}

// Write sends p, and breaks the connection if it is that commit.
func (c *lossyConn) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte("INSERT INTO execution.intent ")) {
		c.stores.Store(true)
	}
	n, err := c.Conn.Write(p)
	if err == nil && bytes.Contains(p, []byte("commit\x00")) && c.stores.Load() && c.lose.CompareAndSwap(true, false) {
		c.lost.Store(true)
	}
	return n, err //nolint:wrapcheck // pgx reads a connection's own error
}

// Read waits for the server's answer, and fails instead of handing on one that got lost.
func (c *lossyConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if c.lost.Load() {
		return 0, io.ErrUnexpectedEOF
	}
	return n, err //nolint:wrapcheck // pgx reads a connection's own error
}

// losing has the agent's intents taken over a pool of their own, and returns what loses the answer
// to the next commit of an intent on it.
func (a *awakeAgent) losing(t *testing.T) *atomic.Bool {
	t.Helper()
	lose, cfg := &atomic.Bool{}, a.pool.Config()
	dial := cfg.ConnConfig.DialFunc
	cfg.ConnConfig.DialFunc = func(ctx context.Context, network, addr string) (net.Conn, error) {
		c, err := dial(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		return &lossyConn{Conn: c, lose: lose}, nil
	}
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	over, _, err := buildTrading(t.Context(), pool, a.cfg, a.books, a.changes, a.access, time.Now, quiet())
	noErr(t, "the trading over it", err)
	a.agentIntents().taker = over.intents
	return lose
}

// agentIntents are the order gateway as the agent reaches it.
func (a *awakeAgent) agentIntents() *agentIntents {
	return a.tools.Intents.(*agentIntents) //nolint:errcheck,forcetypeassert // it is one
}

// TestALostCommitIsNoRefusal has the database take an agent's intent and the core never hear of it.
// The agent isn't told that nothing is kept: its call fails as one worth trying again, the same
// intent sent again is told that its ID is taken, and there is one order.
func TestALostCommitIsNoRefusal(t *testing.T) {
	t.Parallel()
	a, ctx := wakesAnAgent(t), t.Context()
	lose, buy := a.losing(t), a.buys(t, "buy-1", demoBank(t))
	lose.Store(true)
	if got, err := a.core.SubmitIntent(ctx, connect.NewRequest(buy)); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("the intent whose commit got lost: %v, %v; want unavailable", got, err)
	}
	if lose.Load() {
		t.Fatal("no commit was lost")
	}
	if got := a.submits(t, buy).GetRefusal(); got != agentv1.IntentRefusal_INTENT_REFUSAL_ID_TAKEN {
		t.Errorf("the same intent again: %s, want its ID taken", got)
	}
	noErr(t, "routing what waits", a.router.RouteWaiting(ctx))
	noErr(t, "a round of the gateway", a.gateway.Run(ctx))
	a.wantOpenOrders(t, 1)
}

// failingTaker takes no intent, and fails with err.
type failingTaker struct{ err error }

func (f failingTaker) Submit(context.Context, *executionapp.Submission) (execution.Intent, error) {
	return execution.Intent{}, f.err
}

// TestOnlyWhatIsKnownIsARefusal has taking an intent fail in ways that say nothing of whether it was
// kept, and in one that does.
func TestOnlyWhatIsKnownIsARefusal(t *testing.T) {
	t.Parallel()
	a := wakesAnAgent(t)
	buy := a.buys(t, "buy-1", demoBank(t))
	for name, tc := range map[string]struct {
		err     error
		refused bool
	}{
		"the time is up":          {err: context.DeadlineExceeded},
		"the connection is lost":  {err: io.ErrUnexpectedEOF},
		"another change holds it": {err: fiefsapp.ErrBusy},
		"it can't be checked":     {err: executionapp.ErrUnavailable, refused: true},
	} {
		a.agentIntents().taker = failingTaker{err: tc.err}
		got, err := a.core.SubmitIntent(t.Context(), connect.NewRequest(buy))
		if tc.refused {
			if err != nil || got.Msg.GetRefusal() != agentv1.IntentRefusal_INTENT_REFUSAL_UNAVAILABLE {
				t.Errorf("%s: %v, %v, want it refused as unavailable", name, got, err)
			}
			continue
		}
		if connect.CodeOf(err) != connect.CodeUnavailable {
			t.Errorf("%s: %v, %v, want the call to be unavailable", name, got, err)
		}
	}
}
