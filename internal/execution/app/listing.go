package app

import (
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
)

// ListedIntent is an intent as a list names it: only what says which it is and
// where it stands, so that one whose other values can't be read is listed all
// the same.
type ListedIntent struct {
	ID          execution.IntentID
	State       execution.State
	SubmittedAt time.Time
}
