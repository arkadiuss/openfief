package app

import (
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// ListedIntent is an intent as a list names it: only what says which it is and
// where it stands, so that one whose other values can't be read is listed all
// the same.
type ListedIntent struct {
	ID          execution.IntentID
	State       execution.State
	SubmittedAt time.Time
}

// SentQuery asks for the intents that an install of the fief's agent sent, and no other's: another
// install is another agent (D-307).
type SentQuery struct {
	Fief    fiefs.ID
	Install string
	// Only asks for that one alone, unless it is empty.
	Only execution.IntentID
	// Open asks for those alone that may still be filled.
	Open bool
	// After is the intent that comes just before them, empty for the latest ones.
	After execution.IntentID
	// Limit is how many at most.
	Limit int
}
