package identity

import "time"

const (
	// endPause is the pause after the first try to have a context let go of
	// what it holds for an ended approval, and maxEndPause the longest. Each
	// pause is twice the one before.
	endPause    = time.Minute
	maxEndPause = time.Hour
	// endOverdue is how long a context may take to let go before it is said out
	// loud.
	endOverdue = 15 * time.Minute
)

// OwedEnd is an approval that ended while the context that asked for it has not
// yet let go of what it holds for it, such as an order's reservation. The end
// stands whatever that context does.
type OwedEnd struct {
	ID ApprovalID
	// Since is when the approval ended.
	Since time.Time
	// Attempts is how often the context was asked to let go.
	Attempts int
}

// Pause returns how long after an attempt the next one comes, when this one
// fails: a minute after the first, then twice as long each time, up to an hour.
func (o *OwedEnd) Pause() time.Duration {
	pause := endPause
	for range o.Attempts {
		if pause *= 2; pause >= maxEndPause {
			return maxEndPause
		}
	}
	return pause
}

// Overdue reports whether at now the end has been owed for so long that whoever
// runs the core should hear of it.
func (o *OwedEnd) Overdue(now time.Time) bool { return now.Sub(o.Since) >= endOverdue }
