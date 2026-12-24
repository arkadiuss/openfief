package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
)

// taker is an app.ApprovalTaker that a test replaces between approvals.
type taker struct {
	take func(ctx context.Context, approve app.Approve) (identity.ApprovalVerdict, error)
}

func (k *taker) TakeApproval(ctx context.Context, _ *identity.ApprovalRequest, approve app.Approve) (identity.ApprovalVerdict, error) {
	return k.take(ctx, approve)
}

// takes is a taker's part that applies item.
func takes(item *identity.ApprovalItem) func(context.Context, app.Approve) (identity.ApprovalVerdict, error) {
	return func(ctx context.Context, approve app.Approve) (identity.ApprovalVerdict, error) {
		return identity.ApprovalVerdict{Outcome: identity.ApprovalTaken}, approve(ctx, item)
	}
}

// says is a taker's part that writes something of its own, a request for
// another subject, and answers v and err.
func (f *approvalFixture) says(v identity.ApprovalVerdict, err error) func(context.Context, app.Approve) (identity.ApprovalVerdict, error) {
	return func(ctx context.Context, _ app.Approve) (identity.ApprovalVerdict, error) {
		if _, askErr := f.approvals.Request(ctx, changeItem("takers-own", "b"), authStart().Add(lifetime)); askErr != nil {
			return identity.ApprovalVerdict{}, wrap(askErr)
		}
		return v, err
	}
}

// takerWrote reports whether what says wrote is kept.
func (f *approvalFixture) takerWrote(t *testing.T) bool {
	t.Helper()
	_, err := f.store.PendingApproval(t.Context(), kindChange, "takers-own")
	return err == nil
}

// newTakenFixture is an approvalFixture whose approvals of kindChange k takes.
func newTakenFixture(t *testing.T) (*approvalFixture, *taker) {
	t.Helper()
	k := &taker{}
	f := newApprovalFixture(t)
	f.serve(app.ApprovalKinds{kindChange: {Lifetime: lifetime, Taker: k, Ender: f.ended}})
	return f, k
}

// TestTakerActsWithTheApproval checks that a taker's approval is given and used
// in one step, with the evidence kept.
func TestTakerActsWithTheApproval(t *testing.T) {
	t.Parallel()
	f, k := newTakenFixture(t)
	item := changeItem("subject-1", "b")
	id := f.request(t, item)
	k.take = takes(item)
	got := f.approve(t, id)
	if got.State != identity.ApprovalUsed || got.Signature == nil {
		t.Fatalf("approved = %+v, want it used", got)
	}
	if err := webauthn.VerifyApproval(&got.Request, got.Signature); err != nil {
		t.Errorf("VerifyApproval: %v", err)
	}
	f.wantUse(t, "it again", id, item, identity.ErrNotApproved)
	f.wantEntries(t, id, "system approval_requested ok", "owner approval_approved ok", "system approval_used ok")
}

// TestApprovalNotTakenIsGivenAgain checks that an approval that isn't taken,
// because of a rule or a failure, leaves the request open with nothing of the
// signature kept: the old one is never accepted, in its own ceremony or in a
// new one, and a new one is.
func TestApprovalNotTakenIsGivenAgain(t *testing.T) {
	t.Parallel()
	noQuote := identity.ApprovalVerdict{Outcome: identity.ApprovalNotTaken, Rule: "price.band", Reason: "no_quote"}
	for _, tt := range []struct {
		name    string
		verdict identity.ApprovalVerdict
		fails   error
		shown   *identity.ApprovalVerdict
		entries []string
	}{
		{"a rule can't be checked", noQuote, nil, &noQuote, []string{"owner approval_not_taken refused"}},
		{"the taker fails", identity.ApprovalVerdict{}, errChange, nil, []string{"owner approval_not_taken refused"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f, k := newTakenFixture(t)
			item := changeItem("subject-1", "b")
			id := f.request(t, item)
			k.take = f.says(tt.verdict, tt.fails)
			old := f.sign(t, id)
			done, err := f.auth.FinishApproval(t.Context(), local, f.token, old.CeremonyID, old.Credential)
			if !errors.Is(err, tt.fails) || !cmp.Equal(done.NotTaken, tt.shown) {
				t.Fatalf("FinishApproval = %+v, %v; want %v", done, err, tt.fails)
			}
			f.wantListed(t, id)
			if stored, readErr := f.store.Approval(t.Context(), id); readErr != nil || stored.Signature != nil || f.takerWrote(t) {
				t.Errorf("the request holds %+v, %v, and the taker's writes are kept: %t", stored, readErr, f.takerWrote(t))
			}

			k.take = takes(item)
			f.approveAgain(t, id, old)
			f.wantEntries(t, id, append(append([]string{"system approval_requested ok"}, tt.entries...),
				"owner approval_approved refused", "owner approval_approved ok", "system approval_used ok")...)
		})
	}
}

// approveAgain checks that the signature of old is not accepted for id, in its
// own ceremony or in a new one, and that a new signature is.
func (f *approvalFixture) approveAgain(t *testing.T, id identity.ApprovalID, old app.Proof) {
	t.Helper()
	_, err := f.finish(t, old)
	wantErr(t, "the old ceremony again", err, app.ErrCeremony)
	_, err = f.finish(t, app.Proof{CeremonyID: f.sign(t, id).CeremonyID, Credential: old.Credential})
	wantErr(t, "the old signature in a new ceremony", err, app.ErrAuthenticationFailed)
	got := f.approve(t, id)
	if got.State != identity.ApprovalUsed {
		t.Errorf("approved again = %+v", got)
	}
	if verifyErr := webauthn.VerifyApproval(&got.Request, got.Signature); verifyErr != nil {
		t.Errorf("VerifyApproval of the second signature: %v", verifyErr)
	}
}

// TestApprovalRefusedByARule checks that a rule that denies ends the request:
// neither approved nor denied by the owner, with what the taker wrote kept.
func TestApprovalRefusedByARule(t *testing.T) {
	t.Parallel()
	f, k := newTakenFixture(t)
	item := changeItem("subject-1", "b")
	id := f.request(t, item)
	k.take = f.says(identity.ApprovalVerdict{Outcome: identity.ApprovalRuledOut, Rule: "price.band"}, nil)
	got := f.approve(t, id)
	if got.State != identity.ApprovalRefused || got.RefusedBy != "price.band" || got.Signature != nil || !got.DecidedAt.IsZero() {
		t.Errorf("refused = %+v", got)
	}
	if !f.takerWrote(t) {
		t.Error("what the taker wrote with its refusal is gone")
	}
	_, err := f.begin(t, local, f.token, id)
	wantErr(t, "beginning again", err, app.ErrApprovalNotOpen)
	f.wantUse(t, "it", id, item, identity.ErrNotApproved)
	f.wantEntries(t, id, "system approval_requested ok", "owner approval_not_taken refused", "system approval_refused ok")
}

// TestTakerThatBreaksItsContract checks that nothing a taker did stays when
// what it says and what it did differ, or it applies something not signed.
func TestTakerThatBreaksItsContract(t *testing.T) {
	t.Parallel()
	item, outside := changeItem("subject-1", "b"), t.Context()
	ruledOut := identity.ApprovalVerdict{Outcome: identity.ApprovalRuledOut, Rule: "price.band"}
	for name, tt := range map[string]struct {
		take func(ctx context.Context, approve app.Approve) (identity.ApprovalVerdict, error)
		want error
	}{
		"another content": {takes(changeItem("subject-1", "c")), identity.ErrApprovalMismatch},
		"taken without approve": {func(context.Context, app.Approve) (identity.ApprovalVerdict, error) {
			return identity.ApprovalVerdict{Outcome: identity.ApprovalTaken}, nil
		}, app.ErrApprovalTaker},
		"approve outside the transaction": {func(_ context.Context, approve app.Approve) (identity.ApprovalVerdict, error) {
			return identity.ApprovalVerdict{Outcome: identity.ApprovalTaken}, approve(outside, item)
		}, app.ErrApprovalTaker},
		"ruled out after approve": {func(ctx context.Context, approve app.Approve) (identity.ApprovalVerdict, error) {
			return ruledOut, approve(ctx, item)
		}, app.ErrApprovalTaker},
		"approve twice": {func(ctx context.Context, approve app.Approve) (identity.ApprovalVerdict, error) {
			return identity.ApprovalVerdict{Outcome: identity.ApprovalTaken}, errors.Join(approve(ctx, item), approve(ctx, item))
		}, app.ErrApprovalNotOpen},
		"a refused approve ignored": {func(ctx context.Context, approve app.Approve) (identity.ApprovalVerdict, error) {
			if approve(ctx, changeItem("subject-1", "c")) == nil {
				return identity.ApprovalVerdict{}, errChange
			}
			return identity.ApprovalVerdict{Outcome: identity.ApprovalTaken}, nil
		}, app.ErrApprovalTaker},
		"no verdict": {func(context.Context, app.Approve) (identity.ApprovalVerdict, error) {
			return identity.ApprovalVerdict{}, nil
		}, app.ErrApprovalTaker},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f, k := newTakenFixture(t)
			id := f.request(t, item)
			k.take = tt.take
			_, err := f.finish(t, f.sign(t, id))
			wantErr(t, "FinishApproval", err, tt.want)
			f.wantListed(t, id)
			f.wantEntries(t, id, "system approval_requested ok", "owner approval_not_taken refused")
		})
	}
}

// TestApproveAfterTheTakerReturned checks that a taker that kept approve can't
// use it once its approval is over.
func TestApproveAfterTheTakerReturned(t *testing.T) {
	t.Parallel()
	f, k := newTakenFixture(t)
	item := changeItem("subject-1", "b")
	id := f.request(t, item)
	var kept func() error
	k.take = func(ctx context.Context, approve app.Approve) (identity.ApprovalVerdict, error) {
		kept = func() error { return approve(ctx, item) }
		return identity.ApprovalVerdict{Outcome: identity.ApprovalNotTaken, Rule: "price.band", Reason: "no_quote"}, nil
	}
	f.approve(t, id)
	wantErr(t, "approve after the taker returned", kept(), app.ErrApprovalTaker)
	f.wantListed(t, id)
}

// TestVoid checks that a kill ends what is pending for its subjects, open or
// approved, and nothing else.
func TestVoid(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	open, approved := f.request(t, changeItem("subject-1", "b")), f.request(t, changeItem("subject-2", "b"))
	used, other := f.request(t, changeItem("subject-3", "b")), f.request(t, changeItem("subject-4", "b"))
	f.approve(t, approved)
	f.approve(t, used)
	f.wantUse(t, "one before the kill", used, changeItem("subject-3", "b"), nil)
	signed := f.sign(t, open)
	subject := func(id string) identity.ApprovalSubject { return identity.ApprovalSubject{Kind: kindChange, ID: id} }
	voided, err := f.approvals.Void(t.Context(), subject("subject-3"), subject("subject-2"), subject("none"), subject("subject-1"), subject("subject-2"))
	if err != nil || len(voided) != 2 || voided[0] != open || voided[1] != approved {
		t.Errorf("Void = %q, %v; want %q and %q", voided, err, open, approved)
	}
	_, err = f.finish(t, signed)
	wantErr(t, "finishing after the kill", err, app.ErrApprovalNotOpen)
	f.wantUse(t, "one approved before the kill", approved, changeItem("subject-2", "b"), identity.ErrNotApproved)
	f.wantState(t, used, identity.ApprovalUsed)
	f.wantListed(t, other)
	f.wantEntries(t, open, "system approval_requested ok", "system approval_withdrawn ok")
}
