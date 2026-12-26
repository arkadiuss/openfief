package approvals

import (
	"fmt"
	"time"
)

// The kind of approval that clears a kill, and its content's format.
const (
	KindKillClear   = "kill.clear"
	FormatKillClear = "kill.clear.v1"
)

// The kinds of scope a kill has.
const (
	KillOfEverything = "global"
	KillOfSleeve     = "sleeve"
	KillOfAgent      = "agent"
)

// KillClear is a kill as the owner clears it (D-275): what it reaches, which one it is and
// since when it stands. It ends that kill with the earlier ones of the same scope that still
// stood when it began, and no later one.
type KillClear struct {
	// Scope is one of the kinds of scope.
	Scope string `json:"scope"`
	// ID is the agent's or the sleeve's, quoted (Quote), since a kill takes any: one that no
	// fief can have must not leave a kill that can't be cleared. It is quoted nothing for
	// everything.
	ID string `json:"idQuoted"`
	// Kill is the kill's own number.
	Kill int64 `json:"kill"`
	// Since is when it was recorded, in UTC to the microsecond.
	Since string `json:"since"`
}

// check fails with ErrContent unless every part of k is well formed.
func (k *KillClear) check() error {
	id, err := Unquote(k.ID)
	if err != nil {
		return err
	}
	switch k.Scope {
	case KillOfEverything:
		if id != "" {
			return fmt.Errorf("%w: a kill of everything names one thing", ErrContent)
		}
	case KillOfSleeve, KillOfAgent:
		if id == "" {
			return fmt.Errorf("%w: a kill names nothing", ErrContent)
		}
	default:
		return fmt.Errorf("%w: a kill has another scope", ErrContent)
	}
	if k.Kill < 1 {
		return fmt.Errorf("%w: a kill has no number", ErrContent)
	}
	_, err = ReadMoment(k.Since)
	return err
}

// moment is how a content writes a time to the microsecond.
const moment = "2006-01-02T15:04:05.000000Z"

// WriteMoment returns at in the one form a content has it in, in UTC to the microsecond.
func WriteMoment(at time.Time) string { return at.UTC().Format(moment) }

// ReadMoment reads what WriteMoment wrote, and fails with ErrContent for anything else.
func ReadMoment(s string) (time.Time, error) {
	at, err := time.Parse(moment, s)
	if err != nil || at.IsZero() || WriteMoment(at) != s {
		return time.Time{}, fmt.Errorf("%w: a time isn't written as one", ErrContent)
	}
	return at, nil
}
