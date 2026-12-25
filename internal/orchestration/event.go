package orchestration

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// MaxRefLen is how many bytes an event's reference has at most.
const MaxRefLen = 256

// ErrInvalidEvent reports an event that names no fief, no known kind or not what
// happened, or names it by what isn't a plain ID.
var ErrInvalidEvent = errors.New("invalid event")

// EventKind is what happened that a fief's agent is told of (D-260's table).
type EventKind string

// The kinds of event, a closed set.
const (
	// EventPriceTrigger is a price the agent registered, reached.
	EventPriceTrigger EventKind = "price_trigger"
	// EventNewsTrigger is a typed note of the reader's.
	EventNewsTrigger EventKind = "news_trigger"
	// EventFill is a fill of the fief's.
	EventFill EventKind = "fill"
	// EventApprovalDecided is the owner's decision on one of the fief's intents.
	EventApprovalDecided EventKind = "approval_decided"
	// EventPolicyDenied is an intent a pre-trade rule denied.
	EventPolicyDenied EventKind = "policy_denied"
	// EventActivated is the fief become active, for the first time or again after a
	// suspension. Its reference is the ID of the approval that did it.
	EventActivated EventKind = "fief_activated"
	// EventLeaseBreach is the fief suspended for a breach.
	EventLeaseBreach EventKind = "lease_breach"
	// EventKill is a kill over the fief.
	EventKill EventKind = "kill"
)

// Wakes says whether an event of the kind wakes the agent. A lease breach and a
// kill suspend the fief, so the agent only learns of them when it next wakes. It
// is false for what is no kind.
func (k EventKind) Wakes() bool {
	switch k {
	case EventPriceTrigger, EventNewsTrigger, EventFill, EventApprovalDecided, EventPolicyDenied, EventActivated:
		return true
	case EventLeaseBreach, EventKill:
		return false
	}
	return false
}

// known says whether k is one of the kinds.
func (k EventKind) known() bool { return k.Wakes() || k == EventLeaseBreach || k == EventKill }

// Event is something that happened to a fief that its agent is told of. It is
// known by its fief, kind and Ref, so the same one delivered again is no other.
type Event struct {
	Fief fiefs.ID
	Kind EventKind
	// Ref is the ID of what happened in the context it happened in, such as a fill's
	// execution ID or an approval's: never an amount, a text or a secret (GR-12). It has
	// at most MaxRefLen bytes, all printable ASCII and no space. RefOf makes one of an ID
	// from outside, such as a broker's.
	Ref string
}

// RefOf returns the reference that names id: id itself if it can be one, else its hash,
// which is the same each time. So no ID a broker makes up keeps a sender from telling of
// what it names.
func RefOf(id string) string {
	if id == "" || plainRef(id) {
		return id
	}
	sum := sha256.Sum256([]byte(id))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// plainRef says whether ref is one that can be stored and shown as it is.
func plainRef(ref string) bool {
	return len(ref) <= MaxRefLen && !strings.ContainsFunc(ref, func(r rune) bool { return r <= ' ' || r > '~' })
}

// Check fails with ErrInvalidEvent for an event that can't be told.
func (e Event) Check() error {
	switch {
	case e.Fief == "":
		return fmt.Errorf("%w: it names no fief", ErrInvalidEvent)
	case !e.Kind.known():
		return fmt.Errorf("%w: no such kind", ErrInvalidEvent)
	case strings.TrimSpace(e.Ref) == "":
		return fmt.Errorf("%w: it doesn't say what happened", ErrInvalidEvent)
	case !plainRef(e.Ref):
		return fmt.Errorf("%w: its reference isn't a plain ID", ErrInvalidEvent)
	}
	return nil
}
