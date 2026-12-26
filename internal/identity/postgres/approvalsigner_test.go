package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/postgres"
)

// TestHoldSigner checks whose passkey is held for a context that acts on an approval: that of
// a used one while it works. While it is held a removal of it waits, and once it is gone
// there is nothing to act on (D-276).
func TestHoldSigner(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	item := testItem("subject-1", "b")
	id := w.approved(t, item)
	for name, unused := range map[string]identity.ApprovalID{"not used": id, "unknown": "none"} {
		if err := w.approvals.HoldSigner(t.Context(), unused); !errors.Is(err, app.ErrUnknownPasskey) {
			t.Errorf("HoldSigner of an approval %s = %v, want %v", name, err, app.ErrUnknownPasskey)
		}
	}
	must(t, "Use", w.approvals.Use(t.Context(), id, item, func(context.Context) error { return nil }))
	removed := make(chan error, 1)
	must(t, "holding it", postgres.NewApprovals(w.db).Atomically(t.Context(), func(ctx context.Context) error {
		if err := w.approvals.HoldSigner(ctx, id); err != nil {
			return wrap(err)
		}
		go w.removesPasskeys(context.WithoutCancel(ctx), removed)
		return w.holdsUpAnother(ctx, t)
	}))
	must(t, "removing it", <-removed)
	if err := w.approvals.HoldSigner(t.Context(), id); !errors.Is(err, app.ErrUnknownPasskey) {
		t.Errorf("HoldSigner once the passkey is gone = %v, want %v", err, app.ErrUnknownPasskey)
	}
}

// removesPasskeys deletes every passkey in a transaction of its own and sends how that went.
func (w *approvalWorld) removesPasskeys(ctx context.Context, done chan<- error) {
	_, err := w.db.Pool.Exec(ctx, `DELETE FROM identity.passkeys`)
	done <- err
}

// holdsUpAnother returns once another transaction waits for the one ctx carries.
func (w *approvalWorld) holdsUpAnother(ctx context.Context, t *testing.T) error {
	t.Helper()
	var holder int32
	if err := w.db.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&holder); err != nil {
		return wrap(err)
	}
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
		var waits bool
		err := w.db.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT FROM pg_locks w JOIN pg_locks h USING (transactionid) WHERE NOT w.granted AND h.granted AND h.pid = $1)`, holder).Scan(&waits)
		if err != nil || waits {
			return wrap(err)
		}
	}
	t.Error("the removal doesn't wait")
	return nil
}

// TestTakingBackAgainstAHeldRequest has the owner sign out everywhere and take the approvals
// back while another transaction holds an open request: it waits for nobody, and that request
// can't be approved any more, though it is still open, and is ended once it is free (D-276).
func TestTakingBackAgainstAHeldRequest(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	id := w.request(t, testItem("subject-1", "b"))
	release := w.holding(t, `SELECT FROM identity.approvals FOR NO KEY UPDATE`)
	out, err := w.auth.SignOutEverywhere(t.Context(), localUI, w.session, true)
	if err != nil || out.Approvals != 0 {
		t.Errorf("SignOutEverywhere = %+v, %v; want nothing ended yet", out, err)
	}
	w.wantState(t, id, identity.ApprovalOpen)
	release()
	w.signsInAgain(t)
	proof := w.sign(t, id)
	if err = w.finish(t.Context(), proof); !errors.Is(err, identity.ErrNotApproved) {
		t.Errorf("approving it afterwards = %v, want %v", err, identity.ErrNotApproved)
	}
	w.wantState(t, id, identity.ApprovalOpen)
	w.withdrawVoid(t)
	w.wantState(t, id, identity.ApprovalWithdrawn)
	again := w.approved(t, testItem("subject-1", "b"))
	if err = w.approvals.Use(t.Context(), again, testItem("subject-1", "b"), w.apply); err != nil {
		t.Errorf("one asked for since: %v", err)
	}
}

// signsInAgain signs the owner in with their passkey.
func (w *approvalWorld) signsInAgain(t *testing.T) {
	t.Helper()
	s, err := w.auth.Login(t.Context(), w.auth.Passkey(), localUI, w.loginProof(t.Context()))
	must(t, "signing in again", err)
	w.session = s.Token
}
