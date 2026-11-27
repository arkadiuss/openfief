package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"sync"

	"github.com/arkadiuss/openfief/internal/modelrouter"
)

// AskTicketStore keeps the admission tickets of the Ask box's questions
// (D-208), each under the SHA-256 of its value, never the value: what the
// plugin presents is a bearer secret for one question. *postgres.Store
// implements it, so every replica of the core sees the same tickets and
// counts; without one the door keeps them in its process (memoryTickets).
type AskTicketStore interface {
	// IssueAskTicket stores a new ticket under id, and may forget the tickets
	// that expired before t was issued.
	IssueAskTicket(ctx context.Context, id string, t *modelrouter.AskTicket) error
	// UpdateAskTicket hands the ticket under id to change and stores what
	// change returns, as one step that a second update of the same ticket
	// waits for, so two calls at once can't both take its last place. When
	// change fails nothing is stored and its error is returned. A ticket the
	// store doesn't have is an error wrapping modelrouter.ErrNoAskTicket.
	UpdateAskTicket(ctx context.Context, id string, change func(modelrouter.AskTicket) (modelrouter.AskTicket, error)) error
}

// newAskTicket returns a new ticket's value, 128 random bits as text; it is
// stored under askTicketID of it.
func newAskTicket() string { return rand.Text() }

// askTicketID is the ID a ticket's value is stored under: its SHA-256, in
// lower-case hex.
func askTicketID(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// memoryTickets is an AskTicketStore in the core's process: right for one
// replica, which is what the bootstrap install runs. cmd/core gives the door
// the database's instead.
type memoryTickets struct {
	mu      sync.Mutex
	tickets map[string]modelrouter.AskTicket
}

func newMemoryTickets() *memoryTickets {
	return &memoryTickets{tickets: map[string]modelrouter.AskTicket{}}
}

// IssueAskTicket implements AskTicketStore.
func (m *memoryTickets) IssueAskTicket(_ context.Context, id string, t *modelrouter.AskTicket) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k := range m.tickets {
		if m.tickets[k].Expires.Before(t.Issued) {
			delete(m.tickets, k)
		}
	}
	m.tickets[id] = *t
	return nil
}

// UpdateAskTicket implements AskTicketStore.
func (m *memoryTickets) UpdateAskTicket(_ context.Context, id string, change func(modelrouter.AskTicket) (modelrouter.AskTicket, error)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tickets[id]
	if !ok {
		return modelrouter.ErrNoAskTicket
	}
	next, err := change(t)
	if err != nil {
		return err
	}
	m.tickets[id] = next
	return nil
}
