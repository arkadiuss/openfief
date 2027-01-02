package app

import (
	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// WakeCounts are what became of the intents an agent sent in one wake (D-298).
type WakeCounts struct {
	// Wake is the wake's number (Submission.Wake).
	Wake int64
	// Allowed are those the rules let through, Denied those a rule denied, when they were sent or when
	// they were about to be routed, and Unreadable those whose decision is gone.
	Allowed, Denied, Unreadable int
}

// Happened names what became of a fief's intents in a span of time, each list the latest first.
type Happened struct {
	// Denied are the intents a rule denied in it.
	Denied []execution.IntentID
	// Ended are those that stopped waiting or being at the broker in it: filled whole, cancelled or
	// given up. A denied one isn't among them.
	Ended []execution.IntentID
	// Filled are the fills booked in it.
	Filled []SpanFill
}

// SpanFill names a fill of an intent's order.
type SpanFill struct {
	Intent execution.IntentID
	Fill   fiefs.FillID
}
