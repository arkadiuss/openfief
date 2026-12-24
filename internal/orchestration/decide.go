package orchestration

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// DefaultEventWakes is how many wakes a day events may cause, unless the owner set
// another number (D-260).
const DefaultEventWakes = 3

// ErrInvalidCap reports a cap below zero.
var ErrInvalidCap = errors.New("a day's cap on event wakes is zero or more")

// MaxEventsPerWake is how many events one wake tells the agent of. What is over it is
// held for the next wake.
const MaxEventsPerWake = 50

// MaxFailedTellings is how many wakes may fail with an event before it is set aside: no
// later wake takes it, since it may be what breaks the agent.
const MaxFailedTellings = 3

// CheckCap fails with ErrInvalidCap for a cap that is none. Zero lets no event
// wake the agent.
func CheckCap(eventWakes int) error {
	if eventWakes < 0 {
		return ErrInvalidCap
	}
	return nil
}

// Answer is a yes or no that may not be known, as when what holds it can't be
// reached. The zero value is unknown.
type Answer string

// The answers, a closed set.
const (
	Unknown Answer = ""
	Yes     Answer = "yes"
	No      Answer = "no"
)

// Authority is what decides whether an agent may be woken at all, as read just
// now. Its zero value is nothing known.
type Authority struct {
	// AgentsOn is whether both the one switch and the Agents toggle under it are on
	// (D-212).
	AgentsOn Answer
	// Permitted is whether the core enforces an agent's permissions, which only
	// SpiceDB does (D-261).
	Permitted Answer
	// Killed is whether a kill stands over the agent (D-275).
	Killed Answer
	// State is the fief's state, empty while it isn't known.
	State fiefs.State
}

// Block is why an agent can't be woken.
type Block string

// The blocks, a closed set. BlockNone is that nothing is in the way, BlockUnknown
// that something isn't known: nothing is woken, and nothing is given up either.
const (
	BlockNone          Block = ""
	BlockUnknown       Block = "unknown"
	BlockAgentsOff     Block = "agents_off"
	BlockNoPermissions Block = "no_permissions"
	BlockKill          Block = "kill"
	BlockFiefNotActive Block = "fief_not_active"
)

// StopsRunning says whether an agent that already runs is stopped once the block is
// known, and its calls are refused from then on: nothing calls a model while agents are
// off (D-212) or their permissions aren't enforced (D-261), and a kill ends what it
// covers. A suspension stops nobody: the agent is told of it, and its intents are refused.
func (b Block) StopsRunning() bool {
	switch b {
	case BlockAgentsOff, BlockNoPermissions, BlockKill:
		return true
	case BlockNone, BlockUnknown, BlockFiefNotActive:
	}
	return false
}

// Readiness returns why the agent can't be woken, BlockNone when it can. What is
// known to be in the way counts before what isn't known.
func (a Authority) Readiness() Block {
	switch {
	case a.AgentsOn == No:
		return BlockAgentsOff
	case a.Permitted == No:
		return BlockNoPermissions
	case a.Killed == Yes:
		return BlockKill
	case a.State != "" && a.State != fiefs.StateActive:
		return BlockFiefNotActive
	case a.AgentsOn == Yes && a.Permitted == Yes && a.Killed == No && a.State == fiefs.StateActive:
		return BlockNone
	}
	return BlockUnknown
}

// Cause is why a wake was started.
type Cause string

// The causes, a closed set.
const (
	CauseSchedule Cause = "schedule"
	CauseEvent    Cause = "event"
	CauseFeedback Cause = "owner_feedback"
)

// Capped says whether a wake of the cause counts against the day's cap: scheduled
// wakes and the owner's feedback don't.
func (c Cause) Capped() bool { return c == CauseEvent }

// Situation is a fief as it is when something may wake its agent.
type Situation struct {
	Authority Authority
	// Running says that a wake of the fief is recorded and hasn't ended.
	Running bool
	// Due is when a scheduled wake was due that none was started for, zero when none
	// is.
	Due time.Time
	// Prices is whether the prices of the day Due is on have arrived, and WaitedEnough
	// that the wake waits for them no longer (Limits.Prices).
	Prices       Answer
	WaitedEnough bool
	// Waiting are the kinds of the events no wake has taken yet and that aren't held.
	Waiting []EventKind
	// EventWakes is how many wakes of the day count against Cap.
	EventWakes, Cap int
}

// Decision is what to do about a Situation.
type Decision struct {
	// Wake is the cause of the wake to start, empty for none. It takes the events of the
	// fief that no wake has taken, the held ones too, up to MaxEventsPerWake.
	Wake Cause
	// Hold says that the waiting events are held: they go with the next wake and
	// cause none themselves.
	Hold bool
	// PassDue says that every scheduled wake due until now is dealt with: by the wake
	// that starts, or because it is skipped.
	PassDue bool
	// NoPrices says that a scheduled wake starts though the day's prices haven't arrived.
	NoPrices bool
	// Stop is why the wake that runs is stopped, BlockNone when it goes on.
	Stop Block
}

// Decide returns what a situation calls for:
//
//   - While the agent can't be woken, nothing starts: scheduled wakes are skipped and
//     the events are held, so what piled up starts no agent once a kill is cleared. An
//     agent that runs is stopped when the block does that (Block.StopsRunning).
//   - A kill that came while the agent ran stops it also when the owner has cleared it
//     by now: its event tells of it.
//   - While that isn't known, or while a wake runs, everything waits as it is.
//   - Otherwise one wake starts for everything there is: on the schedule if it is due,
//     else for the owner's feedback, else for events, within the day's cap. Events over
//     the cap are held. A scheduled wake waits for the day's prices, up to a limit, and
//     events still wake the agent meanwhile.
func Decide(s *Situation) (Decision, error) {
	if err := CheckCap(s.Cap); err != nil {
		return Decision{}, fmt.Errorf("deciding on a wake: %w", err)
	}
	switch block := s.Authority.Readiness(); block {
	case BlockNone:
	case BlockUnknown:
		return Decision{}, nil
	case BlockAgentsOff, BlockNoPermissions, BlockKill, BlockFiefNotActive:
		return s.blocked(block), nil
	}
	if s.Running {
		return Decision{Stop: s.killedMeanwhile()}, nil
	}
	return s.wake(), nil
}

// wake returns what an agent that may be woken, and doesn't run, is woken for.
func (s *Situation) wake() Decision {
	if !s.Due.IsZero() && (s.Prices == Yes || s.WaitedEnough) {
		return Decision{Wake: CauseSchedule, PassDue: true, NoPrices: s.Prices != Yes}
	}
	cause := causeOf(s.Waiting)
	if cause.Capped() && s.EventWakes >= s.Cap {
		cause = ""
	}
	return Decision{Wake: cause, Hold: cause == "" && len(s.Waiting) > 0}
}

// blocked returns what the situation calls for while the block is known to be in the way.
func (s *Situation) blocked(block Block) Decision {
	d := Decision{Hold: len(s.Waiting) > 0, PassDue: true}
	if s.Running && block.StopsRunning() {
		d.Stop = block
	} else {
		d.Stop = s.killedMeanwhile()
	}
	return d
}

// killedMeanwhile returns BlockKill for an agent that runs and wasn't told of a kill yet,
// so one that came after its wake began.
func (s *Situation) killedMeanwhile() Block {
	if s.Running && slices.Contains(s.Waiting, EventKill) {
		return BlockKill
	}
	return BlockNone
}

// causeOf returns the cause of a wake for the events, empty when none wakes.
func causeOf(waiting []EventKind) Cause {
	var cause Cause
	for _, k := range waiting {
		if k == EventOwnerFeedback {
			return CauseFeedback
		}
		if k.Wakes() {
			cause = CauseEvent
		}
	}
	return cause
}
