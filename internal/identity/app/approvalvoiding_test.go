package app_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// TestRemovedPasskeyTakesBackWhatItsUsedApprovalsDid checks that the context whose used
// approval may not have been acted on takes it back once the passkey that signed it is
// removed, and no other; that the passkey goes also when that context can't, which is then
// asked again; and that the approval stays used (D-276).
func TestRemovedPasskeyTakesBackWhatItsUsedApprovalsDid(t *testing.T) {
	t.Parallel()
	const kindStands = identity.ApprovalKind("test.stands")
	f, voided := newApprovalFixture(t), &enders{stuck: func(string) bool { return true }}
	f.serve(app.ApprovalKinds{kindChange: {Lifetime: lifetime, Ender: f.ended, Voider: voided}, kindStands: {Lifetime: lifetime, Ender: f.ended}})
	stands := changeItem("subject-1", "b")
	stands.Kind = kindStands
	use := func(item *identity.ApprovalItem) identity.ApprovalID {
		id := f.request(t, item)
		f.approve(t, id)
		f.wantUse(t, "it", id, item, nil)
		return id
	}
	used, _ := use(changeItem("subject-1", "b")), use(stands)
	removed := (&identity.Passkey{CredentialID: f.dev.CredentialID()}).ID()
	second, _, err := f.addPasskey(t, f.token)
	must(t, "adding a passkey", err)
	session, err := f.login(t, second, local)
	must(t, "signing in with it", err)
	f.dev, f.token = second, session.Token
	use(changeItem("subject-2", "b"))

	_, err = f.auth.RemovePasskey(t.Context(), local, f.token, removed)
	must(t, "removing it when the context can't take it back", err)
	if keys, keysErr := f.store.Passkeys(t.Context()); keysErr != nil || len(keys) != 1 {
		t.Errorf("%d passkeys, %v; want the other one", len(keys), keysErr)
	}
	voided.stuck = nil
	f.clock.set(f.clock.now().Add(time.Minute))
	for range 2 { // the second time nothing is owed
		if failed, settleErr := f.approvals.SettleEnds(t.Context()); settleErr != nil || len(failed) != 0 {
			t.Errorf("SettleEnds left %d, %v; want none", len(failed), settleErr)
		}
	}
	if want := string(used) + " used"; len(voided.told) != 1 || voided.told[0] != want {
		t.Errorf("the contexts took back %q, want %q alone", voided.told, want)
	}
	f.wantTold(t)
	f.wantState(t, used, identity.ApprovalUsed)
}

// TestRemovalOwesOnlyWhatWasntActedOn checks that the removal of a passkey asks a kind once
// which of its used approvals may not have been acted on, and has those alone taken back, and
// that one which can't tell has all of them taken back.
func TestRemovalOwesOnlyWhatWasntActedOn(t *testing.T) {
	t.Parallel()
	for name, fails := range map[string]error{"told": nil, "not told": errDown} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f, voided := newApprovalFixture(t), &enders{}
			var (
				unacted []identity.ApprovalID
				asked   int
			)
			f.serve(app.ApprovalKinds{kindChange: {Lifetime: lifetime, Ender: f.ended, Voider: voided, Unacted: func(context.Context) ([]identity.ApprovalID, error) {
				asked++
				return unacted, fails
			}}})
			subjects := []string{"subject-1", "subject-2", "subject-3"}
			used := make([]string, 0, len(subjects))
			for _, subject := range subjects {
				item := changeItem(subject, "b")
				id := f.request(t, item)
				f.approve(t, id)
				f.wantUse(t, "it", id, item, nil)
				used = append(used, string(id)+" used")
				if subject == "subject-2" {
					unacted = append(unacted, id)
				}
			}
			removed := (&identity.Passkey{CredentialID: f.dev.CredentialID()}).ID()
			second, _, err := f.addPasskey(t, f.token)
			must(t, "adding a passkey", err)
			session, err := f.login(t, second, local)
			must(t, "signing in with it", err)
			_, err = f.auth.RemovePasskey(t.Context(), local, session.Token, removed)
			must(t, "removing the first", err)
			want := used
			if fails == nil {
				want = used[1:2]
			}
			if got := slices.Sorted(slices.Values(voided.told)); asked != 1 || !slices.Equal(got, slices.Sorted(slices.Values(want))) {
				t.Errorf("asked %d times, and took back %q, want %q", asked, got, want)
			}
		})
	}
}

// TestTakingBackVoidsWhatUsedApprovalsDid checks that the contexts whose used approvals may not
// have been acted on take them back once the owner signs out everywhere and takes the approvals
// back, each once however often the owner does it, and that signing out alone leaves them
// (D-276).
func TestTakingBackVoidsWhatUsedApprovalsDid(t *testing.T) {
	t.Parallel()
	f, voided := newApprovalFixture(t), &enders{}
	f.serve(app.ApprovalKinds{kindChange: {Lifetime: lifetime, Ender: f.ended, Voider: voided}})
	item := changeItem("subject-1", "b")
	id := f.request(t, item)
	f.approve(t, id)
	f.wantUse(t, "it", id, item, nil)
	for _, withdraw := range []bool{false, true, true} {
		out, err := f.auth.SignOutEverywhere(t.Context(), local, f.token, withdraw)
		if err != nil || out.Approvals != 0 {
			t.Fatalf("signing out: %+v, %v; want no approval that wasn't used", out, err)
		}
		if err = f.approvals.HoldSigner(t.Context(), id); errors.Is(err, app.ErrTakenBack) != withdraw {
			t.Errorf("HoldSigner after signing out with %t: %v", withdraw, err)
		}
		if back, backErr := f.approvals.TakenBack(t.Context(), id); backErr != nil || back != withdraw {
			t.Errorf("TakenBack = %t, %v; want %t", back, backErr, withdraw)
		}
		if want := map[bool]int{true: 1}[withdraw]; len(voided.told) != want {
			t.Errorf("the contexts took back %q, want %d", voided.told, want)
		}
		again, err := f.login(t, f.dev, local)
		must(t, "signing in again", err)
		f.token = again.Token
	}
	f.wantState(t, id, identity.ApprovalUsed)
}
