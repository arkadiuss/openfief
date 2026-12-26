package app_test

import (
	"bytes"
	"cmp"
	"context"
	"maps"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

func (m *memAuthStore) AddApproval(_ context.Context, a *identity.Approval) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.approvals[a.Request.ID] = *a
	return nil
}

func (m *memAuthStore) Approval(_ context.Context, id identity.ApprovalID) (identity.Approval, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.approvals[id]
	if !ok {
		return identity.Approval{}, app.ErrUnknownApproval
	}
	return a, nil
}

func (m *memAuthStore) HoldApproval(ctx context.Context, id identity.ApprovalID) (identity.Approval, error) {
	return m.Approval(ctx, id)
}

func (m *memAuthStore) ApprovalEntered(_ context.Context, a *identity.Approval) (bool, error) {
	key := identity.Passkey{CredentialID: a.Signature.CredentialID}
	return slices.ContainsFunc(m.entries(), func(e identity.AuditEntry) bool {
		return e.Action == identity.ActionApprovalApproved && e.Outcome == identity.OutcomeOK && e.Actor.ID == string(a.DecidedIn) &&
			slices.Contains(e.Refs, identity.Ref{Kind: identity.RefApproval, ID: string(a.Request.ID)}) &&
			slices.Contains(e.Refs, identity.Ref{Kind: identity.RefPasskey, ID: key.ID()})
	}), nil
}

func (m *memAuthStore) PendingApproval(_ context.Context, kind identity.ApprovalKind, subject string) (identity.Approval, error) {
	found := m.approvalsWhere(func(a *identity.Approval) bool {
		return a.State.Pending() && a.Request.Item.Kind == kind && a.Request.Item.Subject == subject
	})
	if len(found) == 0 {
		return identity.Approval{}, app.ErrUnknownApproval
	}
	return found[0], nil
}

func (m *memAuthStore) MoveApproval(_ context.Context, was identity.ApprovalState, next *identity.Approval) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if a, ok := m.approvals[next.Request.ID]; !ok || a.State != was {
		return app.ErrApprovalMoved
	}
	if next.State == identity.ApprovalApproved {
		m.rounds[next.Request.ID] = m.round
	}
	m.approvals[next.Request.ID] = *next
	return nil
}

func (m *memAuthStore) PendingApprovals(_ context.Context, at time.Time, after identity.ApprovalCursor, limit int) ([]identity.ApprovalSummary, error) {
	found := m.approvalsWhere(func(a *identity.Approval) bool {
		return a.State.Pending() && !a.Request.ExpiredAt(at) && a.Request.Cursor().Compare(after) > 0
	})
	out := make([]identity.ApprovalSummary, 0, limit)
	for i := range found[:min(limit, len(found))] {
		out = append(out, found[i].Summary())
	}
	return out, nil
}

func (m *memAuthStore) CountPendingApprovals(_ context.Context, kind identity.ApprovalKind, at time.Time) (int, error) {
	return len(m.approvalsWhere(func(a *identity.Approval) bool {
		return a.State.Pending() && !a.Request.ExpiredAt(at) && a.Request.Item.Kind == kind
	})), nil
}

func (m *memAuthStore) CountApprovalRequests(_ context.Context, kind identity.ApprovalKind, subject string, since time.Time) (int, error) {
	return len(m.approvalsWhere(func(a *identity.Approval) bool {
		return a.Request.Item.Kind == kind && a.Request.Item.Subject == subject && a.Request.RequestedAt.After(since)
	})), nil
}

func (m *memAuthStore) ApprovalStands(ctx context.Context, id identity.ApprovalID) (bool, error) {
	a, err := m.Approval(ctx, id)
	return err == nil && m.stands(&a), err
}

func (m *memAuthStore) HoldSigner(ctx context.Context, id identity.ApprovalID) error {
	a, err := m.Approval(ctx, id)
	if err != nil || a.State != identity.ApprovalUsed {
		return app.ErrUnknownPasskey
	}
	if err := m.HoldPasskey(ctx, a.Signature.CredentialID); err != nil {
		return err
	}
	if back, err := m.TakenBack(ctx, id); err != nil || back {
		return app.ErrTakenBack
	}
	return nil
}

func (m *memAuthStore) VoidApprovals(context.Context) ([]identity.Approval, error) {
	pending := m.approvalsWhere(func(a *identity.Approval) bool {
		return !m.held[a.Request.ID] && (a.State == identity.ApprovalApproved || (a.State == identity.ApprovalOpen && m.voided[a.Request.ID]))
	})
	return slices.DeleteFunc(pending, func(a identity.Approval) bool { return a.State == identity.ApprovalApproved && m.stands(&a) }), nil
}

func (m *memAuthStore) UsedApprovals(_ context.Context, credentialID []byte) ([]identity.ApprovalSummary, error) {
	return m.usedWhere(func(a *identity.Approval) bool { return bytes.Equal(a.Signature.CredentialID, credentialID) }), nil
}

func (m *memAuthStore) UsedInEndedRound(context.Context) ([]identity.ApprovalSummary, error) {
	return m.usedWhere(func(a *identity.Approval) bool { return m.rounds[a.Request.ID] == m.round-1 }), nil
}

func (m *memAuthStore) TakenBack(_ context.Context, id identity.ApprovalID) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.rounds[id] != m.round, nil
}

// usedWhere returns the used approvals keep picks whose end isn't owed.
func (m *memAuthStore) usedWhere(keep func(*identity.Approval) bool) []identity.ApprovalSummary {
	used := m.approvalsWhere(func(a *identity.Approval) bool {
		_, owed := m.owed[a.Request.ID]
		return a.State == identity.ApprovalUsed && !owed && keep(a)
	})
	out := make([]identity.ApprovalSummary, 0, len(used))
	for i := range used {
		out = append(out, used[i].Summary())
	}
	return out
}

func (m *memAuthStore) EndApprovalRound(context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.round++
	m.voided = map[identity.ApprovalID]bool{}
	for id := range m.approvals {
		m.voided[id] = m.approvals[id].State == identity.ApprovalOpen
	}
	return nil
}

// stands reports whether the passkey that signed a works, in a's round.
func (m *memAuthStore) stands(a *identity.Approval) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.rounds[a.Request.ID] == m.round && slices.ContainsFunc(m.passkeys, func(p identity.Passkey) bool {
		return bytes.Equal(p.CredentialID, a.Signature.CredentialID) && p.DisabledAt.IsZero()
	})
}

func (m *memAuthStore) DueApprovals(_ context.Context, at time.Time, after identity.ApprovalCursor, limit int) ([]identity.Approval, error) {
	due := m.approvalsWhere(func(a *identity.Approval) bool {
		return a.State.Pending() && a.Request.ExpiredAt(at) && a.Request.Cursor().Compare(after) > 0
	})
	return due[:min(limit, len(due))], nil
}

// approvalsWhere returns the approvals keep picks, by expiry.
func (m *memAuthStore) approvalsWhere(keep func(*identity.Approval) bool) []identity.Approval {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []identity.Approval
	for id := range m.approvals {
		if a := m.approvals[id]; keep(&a) {
			out = append(out, a)
		}
	}
	slices.SortFunc(out, func(a, b identity.Approval) int {
		return a.Request.Cursor().Compare(b.Request.Cursor())
	})
	return out
}

// memOwed is an owed end and its next try.
type memOwed struct {
	identity.OwedEnd

	next time.Time
}

func (m *memAuthStore) OweEnd(_ context.Context, id identity.ApprovalID, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.owed[id] = memOwed{OwedEnd: identity.OwedEnd{ID: id, Since: at}, next: at}
	return nil
}

func (m *memAuthStore) OwedEnds(_ context.Context, at time.Time, limit int) ([]identity.OwedEnd, error) {
	due := slices.DeleteFunc(m.allOwed(), func(o memOwed) bool { return o.next.After(at) })
	out := make([]identity.OwedEnd, 0, limit)
	for _, o := range due[:min(limit, len(due))] {
		out = append(out, o.OwedEnd)
	}
	return out, nil
}

func (m *memAuthStore) OwedEndsOf(ctx context.Context, kind identity.ApprovalKind, subject string) ([]identity.ApprovalID, error) {
	var out []identity.ApprovalID
	for _, o := range m.allOwed() {
		if a, err := m.Approval(ctx, o.ID); err == nil && a.Request.Item.Kind == kind && a.Request.Item.Subject == subject {
			out = append(out, o.ID)
		}
	}
	return out, nil
}

func (m *memAuthStore) EndingSubjects(ctx context.Context, kind identity.ApprovalKind, since, _ time.Time) ([]string, error) {
	var out []string
	for _, o := range m.allOwed() {
		if a, err := m.Approval(ctx, o.ID); err == nil && a.Request.Item.Kind == kind && o.Since.After(since) {
			out = append(out, a.Request.Item.Subject)
		}
	}
	return out, nil
}

func (m *memAuthStore) ClaimEnd(_ context.Context, owed *identity.OwedEnd, next time.Time) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.owed[owed.ID]
	if !ok || o.Attempts != owed.Attempts {
		return false, nil
	}
	o.Attempts++
	o.next = next
	m.owed[owed.ID] = o
	return true, nil
}

// LimitTransaction does nothing: this store has no locks to give back.
func (*memAuthStore) LimitTransaction(context.Context, time.Duration) error { return nil }

func (m *memAuthStore) SettleEnd(_ context.Context, id identity.ApprovalID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.owed[id]; !ok {
		return app.ErrEndSettled
	}
	delete(m.owed, id)
	return nil
}

// allOwed returns the owed ends, those tried least first.
func (m *memAuthStore) allOwed() []memOwed {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.SortedFunc(maps.Values(m.owed), func(a, b memOwed) int {
		return cmp.Or(cmp.Compare(a.Attempts, b.Attempts), a.next.Compare(b.next), cmp.Compare(a.ID, b.ID))
	})
}

func (m *memAuthStore) UsePasskey(ctx context.Context, was, used *identity.Passkey) error {
	keys, err := m.Passkeys(ctx)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(keys, func(k identity.Passkey) bool { return k.SameCredential(was) && k.SignCount == was.SignCount }) {
		return app.ErrUnknownPasskey
	}
	return m.storeUse(used)
}

func (m *memAuthStore) HoldPasskey(ctx context.Context, id []byte) error {
	keys, err := m.Passkeys(ctx)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(keys, func(k identity.Passkey) bool { return bytes.Equal(k.CredentialID, id) }) {
		return app.ErrUnknownPasskey
	}
	return nil
}

func (m *memAuthStore) HoldSession(ctx context.Context, id identity.SessionID) error {
	s, _, err := m.Session(ctx, id)
	if err != nil {
		return err
	}
	if !s.RevokedAt.IsZero() {
		return app.ErrUnknownSession
	}
	return nil
}

// Enqueue makes the store the app.EntryQueue of the approvals: the entry is in
// the log at once.
func (m *memAuthStore) Enqueue(ctx context.Context, e *identity.AuditEntry) error {
	return m.AppendAudit(ctx, e)
}
