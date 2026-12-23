package app_test

import (
	"context"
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

func (m *memAuthStore) ApprovedApprovals(_ context.Context, at time.Time) ([]identity.Approval, error) {
	return m.approvalsWhere(func(a *identity.Approval) bool {
		return a.State == identity.ApprovalApproved && !a.Request.ExpiredAt(at)
	}), nil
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

func (m *memAuthStore) UsePasskey(ctx context.Context, was, used *identity.Passkey) error {
	keys, err := m.Passkeys(ctx)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(keys, func(k identity.Passkey) bool { return k.SameCredential(was) && k.SignCount == was.SignCount }) {
		return app.ErrUnknownPasskey
	}
	return m.UpdatePasskeyUse(ctx, used)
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
