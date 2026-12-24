package identity_test

import (
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// TestOwedEndPause checks that the pause between tries doubles from a minute and
// stops at an hour, however often it failed.
func TestOwedEndPause(t *testing.T) {
	t.Parallel()
	for attempts, want := range map[int]time.Duration{
		0: time.Minute, 1: 2 * time.Minute, 2: 4 * time.Minute, 5: 32 * time.Minute, 6: time.Hour, 7: time.Hour, 1 << 20: time.Hour,
	} {
		if got := (&identity.OwedEnd{Attempts: attempts}).Pause(); got != want {
			t.Errorf("Pause after %d attempts = %s, want %s", attempts, got, want)
		}
	}
}

// TestOwedEndOverdue checks the moment an owed end is said out loud.
func TestOwedEndOverdue(t *testing.T) {
	t.Parallel()
	since := time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)
	owed := identity.OwedEnd{Since: since}
	for after, want := range map[time.Duration]bool{0: false, 15*time.Minute - 1: false, 15 * time.Minute: true} {
		if got := owed.Overdue(since.Add(after)); got != want {
			t.Errorf("Overdue after %s = %t, want %t", after, got, want)
		}
	}
}
