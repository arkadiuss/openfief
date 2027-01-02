package app

import (
	"time"

	"github.com/arkadiuss/openfief/internal/orchestration"
)

// ListedWake is a wake as the owner's list of a fief's wakes has it (D-298): from its record, or, once
// that is forgotten, from its review.
type ListedWake struct {
	// ID is the core's number of the wake, which is one sequence for the install and is shown to
	// nobody; Name is what it is named by.
	ID   WakeID
	Name WakeName
	// Began is when it began, or when it was recorded while it never started.
	Began time.Time
	Cause orchestration.Cause
	// Events are the kinds of the events it told its agent of, oldest first. A review keeps them;
	// of a wake without one they are gone once the events are forgotten.
	Events []orchestration.EventKind
	// State, Failure and Block are how it stands or ended, all empty once it is forgotten.
	State   orchestration.WakeState
	Failure orchestration.Failure
	Block   orchestration.Block
	// Reviewed says whether it has a review, and Forgotten that only the review is left of it.
	Reviewed, Forgotten bool
}
