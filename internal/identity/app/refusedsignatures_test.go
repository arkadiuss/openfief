package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// refusedSigning begins a signature, and finishes the one of what is handed in.
type refusedSigning struct {
	begin  func(t *testing.T, f *authFixture, token string) (ceremony string, credential []byte)
	finish func(ctx context.Context, a *app.Auth, h *handedIn) error
	action identity.AuditAction
	refs   []identity.Ref
}

// errNoAuditWrite is a log that takes nothing.
var errNoAuditWrite = errors.New("the log is down")

func refusedSignings() map[string]refusedSigning {
	return map[string]refusedSigning{
		"a kill": {
			begin: func(t *testing.T, f *authFixture, token string) (string, []byte) {
				t.Helper()
				return f.begunKill(t, f.dev, token, killOfAgent())
			},
			finish: func(ctx context.Context, a *app.Auth, h *handedIn) error {
				_, err := a.FinishKill(ctx, h.origin, h.token, h.id, h.cred)
				return err //nolint:wrapcheck // the test reads the use case's own error
			},
			action: identity.ActionKillSigned,
			refs:   []identity.Ref{{Kind: identity.RefAgent, ID: killOfAgent().ID}},
		},
		"a sale": {
			begin: func(t *testing.T, f *authFixture, token string) (string, []byte) {
				t.Helper()
				return f.begunSale(t, f.dev, token, "fief-1")
			},
			finish: func(ctx context.Context, a *app.Auth, h *handedIn) error {
				_, err := a.FinishSale(ctx, h.origin, h.token, h.id, h.cred)
				return err //nolint:wrapcheck // the test reads the use case's own error
			},
			action: identity.ActionSaleSigned,
			refs:   []identity.Ref{{Kind: identity.RefFief, ID: "fief-1"}},
		},
		"a revocation": {
			begin: func(t *testing.T, f *authFixture, token string) (string, []byte) {
				t.Helper()
				return f.begunRevocation(t, f.dev, token, "fief-1")
			},
			finish: func(ctx context.Context, a *app.Auth, h *handedIn) error {
				_, err := a.FinishRevocation(ctx, h.origin, h.token, h.id, h.cred)
				return err //nolint:wrapcheck // the test reads the use case's own error
			},
			action: identity.ActionRevocationSigned,
			refs:   []identity.Ref{{Kind: identity.RefFief, ID: "fief-1"}},
		},
	}
}

// entriesOf returns the log's entries of action, once everything written after an
// answer is written.
func (f *authFixture) entriesOf(t *testing.T, action identity.AuditAction) []identity.AuditEntry {
	t.Helper()
	must(t, "DrainAudit", f.auth.DrainAudit(t.Context()))
	var out []identity.AuditEntry
	for i := range f.store.audit {
		if f.store.audit[i].Action == action {
			out = append(out, f.store.audit[i])
		}
	}
	return out
}

// wayRefused is a way to hand in a signature that is refused, and whether the
// refusal is entered.
type wayRefused struct {
	change  func(t *testing.T, f *authFixture, h *handedIn)
	entered bool
}

func waysRefused() map[string]wayRefused {
	return map[string]wayRefused{
		"no signature":                            {func(_ *testing.T, _ *authFixture, h *handedIn) { h.cred = nil }, true},
		"the passkey removed":                     {func(_ *testing.T, f *authFixture, _ *handedIn) { f.store.passkeys = nil }, true},
		"the passkey removed while it is checked": {func(_ *testing.T, f *authFixture, _ *handedIn) { f.store.forgetOnUse = true }, true},
		"an unknown ceremony":                     {func(_ *testing.T, _ *authFixture, h *handedIn) { h.id = "0" }, false},
		"no session":                              {func(_ *testing.T, _ *authFixture, h *handedIn) { h.token = "" }, false},
	}
}

// wantEntered checks that the log holds the one entry of the refused signature of
// what s names, by the session of id, or none.
func (f *authFixture) wantEntered(t *testing.T, s *refusedSigning, id identity.SessionID, entered bool) {
	t.Helper()
	got := f.entriesOf(t, s.action)
	if !entered {
		if len(got) != 0 {
			t.Errorf("%d entries, want none", len(got))
		}
		return
	}
	if len(got) != 1 || got[0].Outcome != identity.OutcomeRefused || got[0].Actor != (identity.Actor{Kind: identity.ActorOwner, ID: string(id)}) {
		t.Fatalf("the entries are %+v", got)
	}
	if diff := cmp.Diff(s.refs, got[0].Refs); diff != "" {
		t.Errorf("the entry names (-want +got):\n%s", diff)
	}
}

// TestARefusedSignatureIsEntered hands in what doesn't sign a kill, a sale or a
// revocation: each is entered once, naming what it was for, and a call that never
// reaches the signature, without the owner's session or its ceremony, isn't.
func TestARefusedSignatureIsEntered(t *testing.T) {
	t.Parallel()
	for name, signature := range refusedSignings() {
		for way, tt := range waysRefused() {
			t.Run(name+", "+way, func(t *testing.T) {
				t.Parallel()
				f := newAuthFixture(t, demoConfig{})
				dev, owner := f.enroll(t)
				f.dev = dev
				h := handedIn{origin: local, token: owner.Token}
				h.id, h.cred = signature.begin(t, f, owner.Token)
				tt.change(t, f, &h)
				if err := signature.finish(t.Context(), f.auth, &h); err == nil {
					t.Fatal("it was signed")
				}
				f.wantEntered(t, &signature, owner.Session.ID, tt.entered)
			})
		}
	}
}

// TestTheAuditLogNeverHoldsUpARefusedKill has the log take no entry for a while: the
// refusal of a kill is answered all the same, and entered once the log takes it (D-275).
func TestTheAuditLogNeverHoldsUpARefusedKill(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	dev, owner := f.enroll(t)
	id, _ := f.begunKill(t, dev, owner.Token, killOfAgent())
	f.store.auditGate = make(chan struct{})
	answered := make(chan error, 1)
	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		_, err := f.auth.FinishKill(ctx, local, owner.Token, id, nil)
		answered <- err
	}()
	select {
	case err := <-answered:
		if !errors.Is(err, app.ErrKillNotSigned) {
			t.Errorf("FinishKill: %v, want %v", err, app.ErrKillNotSigned)
		}
	case <-time.After(10 * time.Second):
		close(f.store.auditGate)
		t.Fatal("the answer waits for the audit log")
	}
	cancel() // the request ends before its entry is written
	stopped, stop := context.WithCancel(t.Context())
	stop()
	if err := f.auth.DrainAudit(stopped); !errors.Is(err, context.Canceled) {
		t.Errorf("DrainAudit with an entry not yet written: %v, want %v", err, context.Canceled)
	}
	close(f.store.auditGate)
	if got := f.entriesOf(t, identity.ActionKillSigned); len(got) != 1 {
		t.Errorf("%d entries, want 1", len(got))
	}
}

// TestARefusedSignatureStaysRefused fails the log: a sale and a revocation say so beside
// the refusal, and a kill, which has answered, tells what WithUnaudited gave.
func TestARefusedSignatureStaysRefused(t *testing.T) {
	t.Parallel()
	for name, signature := range refusedSignings() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			told := make(chan error, 1)
			f := newAuthFixture(t, demoConfig{}, app.WithUnaudited(func(err error) { told <- err }))
			dev, owner := f.enroll(t)
			f.dev = dev
			h := handedIn{origin: local, token: owner.Token}
			h.id, _ = signature.begin(t, f, owner.Token)
			f.store.failAudit(errNoAuditWrite)
			err := signature.finish(t.Context(), f.auth, &h)
			if err == nil {
				t.Fatal("it was signed")
			}
			must(t, "DrainAudit", f.auth.DrainAudit(t.Context()))
			if signature.action != identity.ActionKillSigned {
				if !errors.Is(err, errNoAuditWrite) {
					t.Errorf("the refusal says %v, want the failed write beside it", err)
				}
				return
			}
			if errors.Is(err, errNoAuditWrite) || len(told) != 1 || !errors.Is(<-told, errNoAuditWrite) {
				t.Errorf("the kill answered %v, and the failed write wasn't told", err)
			}
		})
	}
}
