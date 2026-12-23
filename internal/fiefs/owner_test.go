package fiefs_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// ownerSession is a synthetic session's ID.
const ownerSession = "0011223344aabbcc"

// owner returns the owner acting in the synthetic session.
func owner(t *testing.T) fiefs.OwnerActor {
	t.Helper()
	o, err := fiefs.NewOwnerActor(ownerSession)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

// TestNewOwnerActor checks that the owner is named by a session's ID, which the
// audit entry then carries (D-250), and that no ID, or one of another
// shape, names nobody.
func TestNewOwnerActor(t *testing.T) {
	t.Parallel()
	if got := owner(t).Session(); got != ownerSession {
		t.Errorf("Session() = %s; want %s", got, ownerSession)
	}
	for name, id := range map[string]string{
		"no ID": "", "an agent's ID": "agent-1", "a fief's ID": "fief-1", "too short": ownerSession[1:],
		"too long": ownerSession + "0", "upper case": strings.ToUpper(ownerSession), "not hex": strings.Repeat("g", len(ownerSession)),
	} {
		if _, err := fiefs.NewOwnerActor(id); !errors.Is(err, fiefs.ErrOwnerNeeded) {
			t.Errorf("%s: err = %v; want ErrOwnerNeeded", name, err)
		}
	}
}

// TestOnlyTheOwnerRevokesAndCloses checks that a revoke and a close with no
// owner are refused, and change nothing, and that neither needs a passkey
// approval.
func TestOnlyTheOwnerRevokesAndCloses(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(*fiefs.Fief, fiefs.OwnerActor) (fiefs.Fief, error){
		"revoke": (*fiefs.Fief).Revoke, "close": (*fiefs.Fief).Close,
	} {
		f := fiefIn(t, fiefs.StateActive)
		if _, err := end(f, fiefs.OwnerActor{}); !errors.Is(err, fiefs.ErrOwnerNeeded) || f.State != fiefs.StateActive {
			t.Errorf("%s with no owner: %s, %v; want ErrOwnerNeeded", name, f.State, err)
		}
		if ended, err := end(f, owner(t)); err != nil || !ended.State.Final() {
			t.Errorf("%s by the owner = %s, %v", name, ended.State, err)
		}
	}
}
