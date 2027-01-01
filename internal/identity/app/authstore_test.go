package app_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// memSession is one session in memAuthStore.
type memSession struct {
	session identity.Session
	hash    []byte
}

// memCode is one enrollment code in memAuthStore.
type memCode struct {
	code identity.EnrollmentCode
	hash []byte
}

// memAuthStore is an in-memory app.AuthStore.
type memAuthStore struct {
	mu         sync.Mutex
	owner      *identity.Owner
	passkeys   []identity.Passkey
	ceremonies map[string]identity.Ceremony
	codes      map[identity.EnrollmentCodeID]memCode
	sessions   map[identity.SessionID]memSession
	audit      []identity.AuditEntry
	added      []identity.AddedPasskey
	// forgetOnUse makes UsePasskey find no passkey, as when it was removed
	// after its signature was checked.
	forgetOnUse bool
	// useFail, when set, is what storing a passkey's use returns.
	useFail error
	// auditFail, when set, is what AppendAudit returns instead of writing.
	auditFail error
	// auditGate, when set, holds every AppendAudit until it is closed.
	auditGate chan struct{}
	// beforeCommit, when set, runs before each transaction commits.
	beforeCommit func()
	grants       []identity.Grant
	cutover      bool
	// viewers are the people besides the owner.
	viewers []identity.Person
	// approvals are the approvals by ID (approvalstore_test.go).
	approvals map[identity.ApprovalID]identity.Approval
	// round is the round of approvals, and rounds when each was given.
	round  int
	rounds map[identity.ApprovalID]int
	// voided are the requests that were open as the last round ended.
	voided map[identity.ApprovalID]bool
	// held are the approvals another transaction holds.
	held map[identity.ApprovalID]bool
	// owed are the owed ends of approvals.
	owed map[identity.ApprovalID]memOwed
}

func newMemAuthStore() *memAuthStore {
	return &memAuthStore{
		ceremonies: map[string]identity.Ceremony{},
		codes:      map[identity.EnrollmentCodeID]memCode{},
		sessions:   map[identity.SessionID]memSession{},
		approvals:  map[identity.ApprovalID]identity.Approval{},
		owed:       map[identity.ApprovalID]memOwed{},
		rounds:     map[identity.ApprovalID]int{},
		held:       map[identity.ApprovalID]bool{},
	}
}

func (m *memAuthStore) Owner(context.Context) (identity.Owner, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.owner == nil {
		return identity.Owner{}, app.ErrNoOwner
	}
	return *m.owner, nil
}

func (m *memAuthStore) EnsureOwner(_ context.Context, candidate identity.Owner) (identity.Owner, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.owner == nil {
		m.owner = &candidate
	}
	return *m.owner, nil
}

func (m *memAuthStore) SavePasskey(_ context.Context, p *identity.Passkey) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.passkeys {
		if m.passkeys[i].SameCredential(p) {
			return fmt.Errorf("%w: %s", errDuplicate, p.ID())
		}
	}
	m.passkeys = append(m.passkeys, *p)
	return nil
}

func (m *memAuthStore) SaveAddedPasskey(_ context.Context, a *identity.AddedPasskey) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.added = append(m.added, *a)
	return nil
}

func (m *memAuthStore) AddedPasskeys(context.Context) ([]identity.AddedPasskey, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.added), nil
}

func (m *memAuthStore) Passkeys(context.Context) ([]identity.Passkey, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.DeleteFunc(slices.Clone(m.passkeys), func(p identity.Passkey) bool { return !p.DisabledAt.IsZero() }), nil
}

func (m *memAuthStore) DeletePasskey(_ context.Context, id []byte, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := slices.IndexFunc(m.passkeys, func(p identity.Passkey) bool { return bytes.Equal(p.CredentialID, id) })
	switch {
	case i < 0:
		return app.ErrUnknownPasskey
	case m.passkeys[i].Person() != identity.OwnerPersonID:
		return app.ErrUnknownPasskey
	case len(m.passkeys) == 1:
		return app.ErrLastPasskey
	}
	m.passkeys = slices.Delete(m.passkeys, i, i+1)
	for sid := range m.sessions {
		s := m.sessions[sid]
		if s.session.SignedInBy(id) && s.session.RevokedAt.IsZero() {
			s.session.RevokedAt = at
			m.sessions[sid] = s
		}
	}
	return nil
}

func (m *memAuthStore) SaveCeremony(_ context.Context, c *identity.Ceremony) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ceremonies[c.ID] = *c
	return nil
}

func (m *memAuthStore) TakeCeremony(_ context.Context, id string) (identity.Ceremony, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.ceremonies[id]
	if !ok {
		return identity.Ceremony{}, app.ErrUnknownCeremony
	}
	delete(m.ceremonies, id)
	return c, nil
}

func (m *memAuthStore) SaveEnrollmentCode(_ context.Context, c *identity.EnrollmentCode, hash []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.codes[c.ID] = memCode{code: *c, hash: slices.Clone(hash)}
	return nil
}

func (m *memAuthStore) EnrollmentCode(_ context.Context, id identity.EnrollmentCodeID) (identity.EnrollmentCode, []byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.codes[id]
	if !ok {
		return identity.EnrollmentCode{}, nil, app.ErrUnknownEnrollmentCode
	}
	return c.code, c.hash, nil
}

func (m *memAuthStore) UseEnrollmentCode(_ context.Context, id identity.EnrollmentCodeID, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.codes[id]
	if !ok || !c.code.UsedAt.IsZero() || !c.code.CancelledAt.IsZero() {
		return identity.ErrEnrollmentCodeUsed
	}
	if !at.Before(c.code.ExpiresAt) {
		return identity.ErrEnrollmentCodeExpired
	}
	c.code.UsedAt = at
	m.codes[id] = c
	return nil
}

func (m *memAuthStore) PendingCodes(_ context.Context, now time.Time) ([]identity.EnrollmentCode, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []identity.EnrollmentCode
	for id := range m.codes {
		code := m.codes[id].code
		if code.Pending(now) {
			out = append(out, code)
		}
	}
	slices.SortFunc(out, func(a, b identity.EnrollmentCode) int { return a.CreatedAt.Compare(b.CreatedAt) })
	return out, nil
}

func (m *memAuthStore) CancelEnrollmentCode(_ context.Context, id identity.EnrollmentCodeID, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.codes[id]
	if !ok || !c.code.Pending(at) {
		return app.ErrUnknownEnrollmentCode
	}
	c.code.CancelledAt = at
	m.codes[id] = c
	return nil
}

func (m *memAuthStore) SaveSession(_ context.Context, s *identity.Session, hash []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[s.ID] = memSession{session: *s, hash: slices.Clone(hash)}
	return nil
}

func (m *memAuthStore) Session(_ context.Context, id identity.SessionID) (identity.Session, []byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[id]
	if !ok {
		return identity.Session{}, nil, app.ErrUnknownSession
	}
	return s.session, s.hash, nil
}

func (m *memAuthStore) TouchSession(_ context.Context, id identity.SessionID, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.sessions[id]
	s.session.LastSeenAt = at
	m.sessions[id] = s
	return nil
}

func (m *memAuthStore) RevokeSession(_ context.Context, id identity.SessionID, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[id]
	if !ok {
		return app.ErrUnknownSession
	}
	if s.session.RevokedAt.IsZero() {
		s.session.RevokedAt = at
	}
	m.sessions[id] = s
	return nil
}

func (m *memAuthStore) RevokeSessions(_ context.Context, at time.Time) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for id := range m.sessions {
		s := m.sessions[id]
		if s.session.RevokedAt.IsZero() {
			s.session.RevokedAt = at
			m.sessions[id] = s
			n++
		}
	}
	return n, nil
}

func (m *memAuthStore) PasskeyCheckSession(_ context.Context, id identity.SessionID, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[id]
	if !ok {
		return app.ErrUnknownSession
	}
	if at.After(s.session.PasskeyCheckedAt) {
		s.session.PasskeyCheckedAt = at
	}
	m.sessions[id] = s
	return nil
}

// errDuplicate reports a passkey stored twice.
var errDuplicate = errors.New("duplicate passkey")

// demoMarker is a fixed app.DemoMarker.
type demoMarker bool

func (d demoMarker) DemoMarked(context.Context) (bool, error) { return bool(d), nil }

// snapshot is what Atomically restores when its function fails.
type snapshot struct {
	owner      *identity.Owner
	passkeys   []identity.Passkey
	ceremonies map[string]identity.Ceremony
	codes      map[identity.EnrollmentCodeID]memCode
	sessions   map[identity.SessionID]memSession
	audit      []identity.AuditEntry
	grants     []identity.Grant
	cutover    bool
	viewers    []identity.Person
	approvals  map[identity.ApprovalID]identity.Approval
	owed       map[identity.ApprovalID]memOwed
	added      []identity.AddedPasskey
}

// Atomically runs fn and, when it fails, puts every table back as it was
// before, like a rolled back transaction.
func (m *memAuthStore) Atomically(ctx context.Context, fn func(ctx context.Context) error) error {
	m.mu.Lock()
	before := snapshot{
		owner: m.owner, passkeys: slices.Clone(m.passkeys), ceremonies: maps.Clone(m.ceremonies),
		codes: maps.Clone(m.codes), sessions: maps.Clone(m.sessions), audit: slices.Clone(m.audit),
		grants: slices.Clone(m.grants), cutover: m.cutover, viewers: slices.Clone(m.viewers), added: slices.Clone(m.added),
		approvals: maps.Clone(m.approvals), owed: maps.Clone(m.owed),
	}
	m.mu.Unlock()
	err := fn(ctx)
	if err == nil && m.beforeCommit != nil {
		m.beforeCommit()
	}
	if err != nil {
		m.mu.Lock()
		m.owner, m.passkeys, m.ceremonies, m.codes, m.sessions, m.audit =
			before.owner, before.passkeys, before.ceremonies, before.codes, before.sessions, before.audit
		m.grants, m.cutover, m.viewers, m.approvals, m.owed, m.added = before.grants, before.cutover, before.viewers, before.approvals, before.owed, before.added
		m.mu.Unlock()
	}
	return err
}

func (m *memAuthStore) AppendAudit(_ context.Context, e *identity.AuditEntry) error {
	if m.auditGate != nil {
		<-m.auditGate
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.auditFail != nil {
		return m.auditFail
	}
	if err := e.Validate(); err != nil {
		return fmt.Errorf("fake store: %w", err)
	}
	stored := *e
	stored.Seq = int64(len(m.audit)) + 1
	m.audit = append(m.audit, stored)
	return nil
}

func (m *memAuthStore) AuditEntries(_ context.Context, f *identity.AuditFilter) (app.AuditPage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var page app.AuditPage
	for i := len(m.audit) - 1; i >= 0; i-- {
		if !f.Matches(&m.audit[i]) {
			continue
		}
		if len(page.Entries) == f.PageSize() {
			page.Next = page.Entries[len(page.Entries)-1].Seq
			break
		}
		page.Entries = append(page.Entries, m.audit[i])
	}
	return page, nil
}

// storeUse stores p's use, as UsePasskey does.
func (m *memAuthStore) storeUse(p *identity.Passkey) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.useFail != nil {
		return m.useFail
	}
	for i := range m.passkeys {
		if m.passkeys[i].SameCredential(p) && !m.forgetOnUse {
			m.passkeys[i].SignCount, m.passkeys[i].BackupState, m.passkeys[i].LastUsedAt = p.SignCount, p.BackupState, p.LastUsedAt
			return nil
		}
	}
	return app.ErrUnknownPasskey
}

// entries returns the audit log, oldest first.
func (m *memAuthStore) entries() []identity.AuditEntry {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.audit)
}

// failAudit makes every later AppendAudit fail with err.
func (m *memAuthStore) failAudit(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.auditFail = err
}
