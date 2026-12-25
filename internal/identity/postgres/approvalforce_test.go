package postgres_test

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/postgres"
)

// soon is how long what waits for nobody may take on a busy machine: far less
// than anything in these tests hangs for.
const soon = 10 * time.Second

// ownerActs are what the owner must always be able to do, and what an approval
// being used as they do it comes to.
func ownerActs(w *approvalWorld) map[string]struct {
	do     func(ctx context.Context) error
	useErr error
	state  identity.ApprovalState
} {
	return map[string]struct {
		do     func(ctx context.Context) error
		useErr error
		state  identity.ApprovalState
	}{
		"removing the passkey": {w.removeSigner, identity.ErrNotApproved, identity.ApprovalWithdrawn},
		"signing out and taking the approvals back": {func(ctx context.Context) error {
			_, err := w.auth.SignOutEverywhere(ctx, localUI, w.session, true)
			return wrap(err)
		}, identity.ErrNotApproved, identity.ApprovalWithdrawn},
		"signing out": {func(ctx context.Context) error {
			_, err := w.auth.SignOutEverywhere(ctx, localUI, w.session, false)
			return wrap(err)
		}, nil, identity.ApprovalUsed},
		"signing in": {func(ctx context.Context) error {
			_, err := w.auth.Login(ctx, w.auth.Passkey(), localUI, w.loginProof(ctx))
			return wrap(err)
		}, nil, identity.ApprovalUsed},
	}
}

// loginProof returns the device's answer to a sign-in, empty when it can't.
func (w *approvalWorld) loginProof(ctx context.Context) app.Proof {
	st, err := w.auth.BeginLogin(ctx, localUI)
	if err != nil {
		return app.Proof{}
	}
	cred, err := w.dev.Get(st.Options, localUI)
	if err != nil {
		return app.Proof{}
	}
	return app.Proof{CeremonyID: st.CeremonyID, Credential: cred}
}

// TestOwnerWaitsForNoUse has a consumer hang inside the change it uses an approval
// for, while the owner shuts a passkey or every session out, or signs in: that
// goes through at once. When the consumer comes back after all, its change commits
// only if the approval still stands.
func TestOwnerWaitsForNoUse(t *testing.T) {
	t.Parallel()
	for name := range ownerActs(nil) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			w.addPasskey(t)
			act, item := ownerActs(w)[name], testItem("subject-1", "b")
			id := w.approved(t, item)
			inside, hang, used := make(chan struct{}), make(chan struct{}), make(chan error, 1)
			release := sync.OnceFunc(func() { close(hang) })
			defer release()
			go func() {
				used <- w.approvals.Use(t.Context(), id, item, func(ctx context.Context) error {
					close(inside)
					<-hang
					return w.apply(ctx)
				})
			}()
			<-inside
			w.within(t, name, act.do)
			release()
			if err := <-used; !errors.Is(err, act.useErr) || (act.useErr == nil && err != nil) {
				t.Errorf("Use = %v, want %v", err, act.useErr)
			}
			w.withdrawVoid(t)
			w.wantState(t, id, act.state)
			if n := w.lines(t, "applied"); (n == 1) != (act.useErr == nil) {
				t.Errorf("%d changes made", n)
			}
		})
	}
}

// within checks that do goes through soon.
func (*approvalWorld) within(t *testing.T, what string, do func(ctx context.Context) error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), soon)
	defer cancel()
	if err := do(ctx); err != nil {
		t.Errorf("%s within %v: %v", what, soon, err)
	}
}

// TestOwnerWaitsForNoTaker checks the same while a taker hangs in the moment the
// owner approves, long before its time is up. Its approval is taken only when
// the passkey and the session it came from are still there.
func TestOwnerWaitsForNoTaker(t *testing.T) {
	t.Parallel()
	for name, wantErr := range map[string]error{
		"removing the passkey": app.ErrAuthenticationFailed,
		"signing out":          app.ErrInvalidSession,
		"signing out and taking the approvals back": app.ErrInvalidSession,
		"signing in": nil,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			w.addPasskey(t)
			w.serve(t, app.ApprovalKinds{"test.order": {Lifetime: time.Hour, Taker: w, TakerTimeout: 30 * time.Second, Ender: w}})
			item, inside, hang := orderItem(), make(chan struct{}), make(chan struct{})
			release := sync.OnceFunc(func() { close(hang) })
			defer release()
			id := w.request(t, item)
			w.take = w.takes(item, func() error { close(inside); <-hang; return nil })
			proof, finished := w.sign(t, id), make(chan error, 1)
			go func() { finished <- w.finish(t.Context(), proof) }()
			<-inside
			w.within(t, name, ownerActs(w)[name].do)
			release()
			if err := <-finished; !errors.Is(err, wantErr) || (wantErr == nil && err != nil) {
				t.Errorf("FinishApproval = %v, want %v", err, wantErr)
			}
			if wantErr == nil {
				w.wantApplied(t, id, identity.ApprovalUsed, 1)
				return
			}
			w.wantApplied(t, id, identity.ApprovalOpen, 0)
		})
	}
}

// TestHeldApprovalDelaysNoOther has a consumer hang with one approval of the
// passkey that is removed, or of the owner who takes every one back: the others
// are withdrawn and let go of at once.
func TestHeldApprovalDelaysNoOther(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"removing the passkey", "signing out and taking the approvals back"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			w.addPasskey(t)
			item := testItem("subject-1", "b")
			held, free := w.approved(t, item), w.approved(t, testItem("subject-2", "b"))
			release := w.holding(t, `SELECT FROM identity.approvals WHERE id = '`+string(held)+`' FOR UPDATE`)
			defer release()
			w.within(t, name, ownerActs(w)[name].do)
			w.wantLetGo(t, free, identity.ApprovalWithdrawn, 1)
			w.wantState(t, held, identity.ApprovalApproved)
			release()
			if err := w.approvals.Use(t.Context(), held, item, w.apply); !errors.Is(err, identity.ErrNotApproved) {
				t.Errorf("Use = %v, want %v", err, identity.ErrNotApproved)
			}
			w.withdrawVoid(t)
			w.wantState(t, held, identity.ApprovalWithdrawn)
		})
	}
}

// TestWaitingDecisionHoldsNoSession has the owner's denial or withdrawal wait for
// a consumer that holds the approval: signing out everywhere doesn't wait for it,
// and the decision of the session that is gone is not stored.
func TestWaitingDecisionHoldsNoSession(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		approved bool
		decide   func(ctx context.Context, w *approvalWorld, id identity.ApprovalID) error
		state    identity.ApprovalState
	}{
		"a denial": {false, func(ctx context.Context, w *approvalWorld, id identity.ApprovalID) error {
			_, err := w.auth.DenyApproval(ctx, localUI, w.session, id)
			return wrap(err)
		}, identity.ApprovalOpen},
		"a withdrawal": {true, func(ctx context.Context, w *approvalWorld, id identity.ApprovalID) error {
			_, err := w.auth.WithdrawApproval(ctx, localUI, w.session, id)
			return wrap(err)
		}, identity.ApprovalApproved},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			id := w.request(t, testItem("subject-1", "b"))
			if tt.approved {
				id = w.approved(t, testItem("subject-2", "b"))
			}
			release := w.holding(t, `SELECT FROM identity.approvals FOR UPDATE`)
			defer release()
			decided := make(chan error, 1)
			go func() { decided <- tt.decide(t.Context(), w, id) }()
			w.awaitBlocked(t)
			w.within(t, "signing out", ownerActs(w)["signing out"].do)
			release()
			if err := <-decided; !errors.Is(err, app.ErrInvalidSession) {
				t.Errorf("%s = %v, want %v", name, err, app.ErrInvalidSession)
			}
			w.wantState(t, id, tt.state)
		})
	}
}

// TestDecisionGivesUp has a consumer hold the approvals and never let go: what the
// owner decides on one fails soon, and gives its connection back, one of the few
// the owner's side has.
func TestDecisionGivesUp(t *testing.T) {
	t.Parallel()
	for name, decide := range map[string]func(ctx context.Context, w *approvalWorld, open, approved identity.ApprovalID, proof app.Proof) error{
		"a denial": func(ctx context.Context, w *approvalWorld, open, _ identity.ApprovalID, _ app.Proof) error {
			_, err := w.auth.DenyApproval(ctx, localUI, w.session, open)
			return wrap(err)
		},
		"a withdrawal": func(ctx context.Context, w *approvalWorld, _, approved identity.ApprovalID, _ app.Proof) error {
			_, err := w.auth.WithdrawApproval(ctx, localUI, w.session, approved)
			return wrap(err)
		},
		"an approval": func(ctx context.Context, w *approvalWorld, _, _ identity.ApprovalID, proof app.Proof) error {
			return w.finish(ctx, proof)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			approved, open := w.approved(t, testItem("subject-1", "b")), w.request(t, testItem("subject-2", "b"))
			proof := w.sign(t, open)
			defer w.holding(t, `SELECT FROM identity.approvals FOR UPDATE`)()
			ctx, cancel := context.WithTimeout(t.Context(), 3*soon)
			defer cancel()
			if err := decide(ctx, w, open, approved, proof); err == nil {
				t.Errorf("%s went through while a consumer holds the approval", name)
			}
			if ctx.Err() != nil {
				t.Errorf("%s waited until its caller gave up", name)
			}
		})
	}
}

// TestCallbacksLeaveThePoolToTheOwner has takers and enders of three kinds hang,
// as many as are asked, over a pool of a few connections: the passkey is still
// removed at once.
func TestCallbacksLeaveThePoolToTheOwner(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	w.addPasskey(t)
	w.onPool(t, func(cfg *pgxpool.Config) { cfg.MaxConns = 6 })
	hang := make(chan struct{})
	release := sync.OnceFunc(func() { close(hang) })
	kinds := app.ApprovalKinds{}
	for _, kind := range []identity.ApprovalKind{"test.one", "test.two", "test.three"} {
		kinds[kind] = app.ApprovalRules{Lifetime: time.Hour, Taker: w, TakerTimeout: 30 * time.Second, Ender: w, EnderTimeout: 30 * time.Second}
	}
	w.serve(t, kinds)
	w.take = func(context.Context, app.Approve) (identity.ApprovalVerdict, error) {
		<-hang
		return identity.ApprovalVerdict{}, errConsumer
	}
	w.letGo = func(context.Context, *identity.Approval) error { <-hang; return errConsumer }
	ctx, cancel := context.WithCancel(t.Context())
	var calls sync.WaitGroup
	defer calls.Wait()
	defer release()
	defer cancel()
	for kind := range kinds {
		for _, subject := range []string{"subject-1", "subject-2"} {
			taken, denied := orderItem(), orderItem()
			taken.Kind, taken.Subject = kind, subject
			denied.Kind, denied.Subject = kind, subject+"-denied"
			proof, id := w.sign(t, w.request(t, taken)), w.request(t, denied)
			calls.Go(func() { _ = w.finish(ctx, proof) })                                //nolint:errcheck // they all fail, which others test
			calls.Go(func() { _, _ = w.auth.DenyApproval(ctx, localUI, w.session, id) }) //nolint:errcheck // so are its denials
		}
	}
	w.awaitHeld(t, 3) // one of each kind
	w.within(t, "removing the passkey", w.removeSigner)
	w.awaitHeldAtMost(t, 3) // each call that is still being refused holds one for a moment
}

// onPool has the consumers of w, and the calls to their takers and enders, run on a
// pool of their own from now on, which set changes. Serve the kinds again after it.
func (w *approvalWorld) onPool(t *testing.T, set func(*pgxpool.Config)) {
	t.Helper()
	cfg := w.db.Config()
	set(cfg)
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatalf("connecting: %v", err)
	}
	t.Cleanup(pool.Close)
	w.db = consumerDB{pool}
}

// TestHungUsesLeaveTheOwnerIn has as many consumers hang in the change they use an
// approval for as the core's pool has connections: the owner's side has its own, so
// the owner still signs in, removes the passkey or signs out everywhere.
func TestHungUsesLeaveTheOwnerIn(t *testing.T) {
	t.Parallel()
	const conns = 4
	for name := range ownerActs(nil) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			w.addPasskey(t)
			ids := map[identity.ApprovalID]*identity.ApprovalItem{}
			for i := range conns {
				item := testItem("subject-"+strconv.Itoa(i), "b")
				ids[w.approved(t, item)] = item
			}
			w.onPool(t, func(cfg *pgxpool.Config) { cfg.MaxConns = conns })
			w.serve(t, app.ApprovalKinds{"test.change": {Lifetime: time.Hour, Ender: w}})
			hang := make(chan struct{})
			var uses sync.WaitGroup
			defer uses.Wait()
			defer close(hang)
			for id, item := range ids {
				uses.Go(func() {
					_ = w.approvals.Use(t.Context(), id, item, func(context.Context) error { <-hang; return errConsumer }) //nolint:errcheck // each fails
				})
			}
			w.awaitHeld(t, conns)
			w.within(t, name, ownerActs(w)[name].do)
		})
	}
}

// TestConsumerThatChecksAtOnce has a consumer do what the contract forbids: with
// SET CONSTRAINTS ALL IMMEDIATE it has the check of its commit run in the middle of
// its change, which locks the passkey, and then it hangs. The database ends its
// transaction, so the owner waits for no longer than that, and nothing it did stays.
func TestConsumerThatChecksAtOnce(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		joined bool // the consumer opened the transaction itself
	}{"in a transaction of Use's": {false}, "in the consumer's own": {true}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			w.addPasskey(t)
			w.serve(t, app.ApprovalKinds{"test.change": {Lifetime: time.Hour, UseTimeout: time.Second}})
			item := testItem("subject-1", "b")
			id := w.approved(t, item)
			inside, hang, used := make(chan struct{}), make(chan struct{}), make(chan error, 1)
			release := sync.OnceFunc(func() { close(hang) })
			defer release()
			stuck := func(ctx context.Context) error {
				err := errors.Join(w.apply(ctx), w.sql(ctx, `SET CONSTRAINTS ALL IMMEDIATE`))
				close(inside)
				<-hang
				return err
			}
			use := func(ctx context.Context) error {
				if !tt.joined {
					return wrap(w.approvals.Use(ctx, id, item, stuck))
				}
				return wrap(pgx.BeginFunc(ctx, w.db, func(tx pgx.Tx) error {
					joined := w.db.Join(ctx, tx)
					if err := w.approvals.Use(joined, id, item, func(context.Context) error { return nil }); err != nil {
						return wrap(err)
					}
					return stuck(joined)
				}))
			}
			go func() { used <- use(t.Context()) }()
			<-inside
			w.within(t, "removing the passkey", w.removeSigner)
			release()
			if err := <-used; err == nil {
				t.Error("the change was kept, with its passkey gone")
			}
			w.withdrawVoid(t)
			w.wantApplied(t, id, identity.ApprovalWithdrawn, 0)
		})
	}
}

// TestShorterLimitStays checks that limiting a transaction never lets it go on for
// longer than it could before.
func TestShorterLimitStays(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	approvals := postgres.NewApprovals(w.db)
	err := approvals.Atomically(t.Context(), func(ctx context.Context) error {
		for _, limit := range []time.Duration{time.Minute, 2 * time.Second, 10 * time.Second} {
			if err := approvals.LimitTransaction(ctx, limit); err != nil {
				return wrap(err)
			}
		}
		var idle, statement string
		err := w.db.QueryRow(ctx, `SELECT current_setting('idle_in_transaction_session_timeout'), current_setting('statement_timeout')`).Scan(&idle, &statement)
		if idle != "2s" || statement != "2s" {
			t.Errorf("the limits are %s idle and %s a statement, want 2s", idle, statement)
		}
		return wrap(err)
	})
	must(t, "Atomically", err)
}

// newerLimits reports whether the server ends a transaction that goes on too long,
// as PostgreSQL does from 17 on.
func newerLimits(t *testing.T, w *approvalWorld) bool {
	t.Helper()
	var yes bool
	err := w.db.QueryRow(t.Context(), `SELECT EXISTS (SELECT FROM pg_settings WHERE name = 'transaction_timeout')`).Scan(&yes)
	must(t, "asking for transaction_timeout", err)
	return yes
}

// TestShorterLimitEndsTheTransaction checks that the last of several limits that is
// sooner counts, though the server's timer already runs for an earlier one: a
// transaction busy with short statements ends by it, and not by the first, nor
// later for a longer one that follows. Before PostgreSQL 17 only one long statement
// is ended so.
func TestShorterLimitEndsTheTransaction(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	statement := `SELECT pg_sleep(0.05)`
	if !newerLimits(t, w) {
		statement = `SELECT pg_sleep(120)`
	}
	approvals := postgres.NewApprovals(w.db)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	began := time.Now()
	err := approvals.Atomically(ctx, func(ctx context.Context) error {
		for _, limit := range []time.Duration{5 * time.Minute, 2 * time.Second, 4 * time.Minute} {
			if err := approvals.LimitTransaction(ctx, limit); err != nil {
				return wrap(err)
			}
		}
		for {
			if _, err := w.db.Exec(ctx, statement); err != nil {
				return wrap(err)
			}
		}
	})
	if took := time.Since(began); err == nil || ctx.Err() != nil || took < time.Second {
		t.Errorf("the transaction ended with %v after %s, want the server to end it after 2s", err, took)
	}
}

// TestLimitCountsFromNow checks that a limit is measured from when it is set: one
// that is a smaller number but would end the transaction later than the limit it
// has already changes nothing. Before PostgreSQL 17 there is none to change.
func TestLimitCountsFromNow(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	want := ""
	if newerLimits(t, w) {
		want = "1min"
	}
	approvals := postgres.NewApprovals(w.db)
	for name, first := range map[string]func(ctx context.Context) error{
		"an earlier call's": func(ctx context.Context) error { return wrap(approvals.LimitTransaction(ctx, time.Minute)) },
		"the connection's": func(ctx context.Context) error {
			_, err := w.db.Exec(ctx, `SELECT set_config(name, '1min', true) FROM pg_settings WHERE name = 'transaction_timeout'`)
			return wrap(err)
		},
	} {
		must(t, "Atomically", approvals.Atomically(t.Context(), func(ctx context.Context) error {
			if err := first(ctx); err != nil {
				return err
			}
			if _, err := w.db.Exec(ctx, `SELECT pg_sleep(0.6)`); err != nil {
				return wrap(err)
			}
			if err := approvals.LimitTransaction(ctx, 59900*time.Millisecond); err != nil {
				return wrap(err)
			}
			var got string
			err := w.db.QueryRow(ctx, `SELECT coalesce(current_setting('transaction_timeout', true), '')`).Scan(&got)
			if got != want {
				t.Errorf("after %s limit of 1min, one of 59.9s that ends later leaves %q, want %q", name, got, want)
			}
			return wrap(err)
		}))
	}
}

// TestLimitOutlivesItsSavepoint pins what rolling back to a savepoint does to a limit
// set after it: the settings are the earlier ones again, and from PostgreSQL 17 on the
// server still ends the transaction by the later limit. Before 17 nothing does.
func TestLimitOutlivesItsSavepoint(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	newer := newerLimits(t, w)
	approvals := postgres.NewApprovals(w.db)
	began := time.Now()
	err := approvals.Atomically(t.Context(), func(ctx context.Context) error {
		if err := approvals.LimitTransaction(ctx, 5*time.Minute); err != nil {
			return wrap(err)
		}
		err := approvals.Atomically(ctx, func(ctx context.Context) error {
			return errors.Join(approvals.LimitTransaction(ctx, 2*time.Second), errConsumer)
		})
		if !errors.Is(err, errConsumer) {
			return wrap(err)
		}
		var statement, transaction string
		if err := w.db.QueryRow(ctx, `SELECT current_setting('statement_timeout'), coalesce(current_setting('transaction_timeout', true), '5min')`).Scan(&statement, &transaction); err != nil {
			return wrap(err)
		}
		if statement != "5min" || transaction != "5min" {
			t.Errorf("after the rollback the limits are %s a statement and %s the transaction, want 5min", statement, transaction)
		}
		for time.Since(began) < 6*time.Second {
			if _, err := w.db.Exec(ctx, `SELECT pg_sleep(0.05)`); err != nil {
				return wrap(err)
			}
		}
		return nil
	})
	if ended := err != nil; ended != newer {
		t.Errorf("the transaction ended with %v after %s, want the server to end it: %t", err, time.Since(began), newer)
	}
}

// awaitHeld returns once n connections of w's pool are held.
func (w *approvalWorld) awaitHeld(t *testing.T, n int32) {
	t.Helper()
	for deadline := time.After(30 * time.Second); w.db.Stat().AcquiredConns() < n; {
		select {
		case <-deadline:
			t.Fatalf("only %d connections are held, want %d", w.db.Stat().AcquiredConns(), n)
		case <-time.After(time.Millisecond):
		}
	}
}

// awaitHeldAtMost returns once no more than n connections of w's pool are held.
func (w *approvalWorld) awaitHeldAtMost(t *testing.T, n int32) {
	t.Helper()
	for deadline := time.After(soon); w.db.Stat().AcquiredConns() > n; {
		select {
		case <-deadline:
			t.Fatalf("%d connections are still held, want at most %d", w.db.Stat().AcquiredConns(), n)
		case <-time.After(time.Millisecond):
		}
	}
}

// TestOnlyAnApprovedRequestIsUsed checks that the database lets no request go
// from open to used, and none given in a round that ended move to the one that
// runs, whatever a caller writes.
func TestOnlyAnApprovedRequestIsUsed(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	approved, open := w.approved(t, testItem("subject-1", "b")), w.request(t, testItem("subject-2", "b"))
	if err := w.sql(t.Context(), `UPDATE identity.approval_round SET round = round + 1`); err != nil {
		t.Fatalf("ending the round: %v", err)
	}
	for name, sql := range map[string]string{
		"using an open request": `UPDATE identity.approvals SET (state, decided_at, decided_in, nonce, signed_origin, credential_id, public_key, authenticator_data,
			client_data_json, signature, round, ended_at) = (SELECT 'used', decided_at, decided_in, nonce, signed_origin, credential_id, public_key, authenticator_data,
			client_data_json, signature, (SELECT round FROM identity.approval_round), decided_at FROM identity.approvals WHERE id = '` + string(approved) + `') WHERE id = '` + string(open) + `'`,
		"another round": `UPDATE identity.approvals SET round = (SELECT round FROM identity.approval_round) WHERE id = '` + string(approved) + `'`,
	} {
		if err := w.sql(t.Context(), sql); err == nil {
			t.Errorf("%s was stored", name)
		}
	}
	w.wantState(t, open, identity.ApprovalOpen)
}
