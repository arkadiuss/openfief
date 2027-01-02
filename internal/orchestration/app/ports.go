// Package app holds the orchestration context's use cases (docs/DESIGN.md
// D-260): taking in what happened to a fief, deciding whether its agent wakes now,
// and running the wakes it recorded, over ports for everything around it.
//
// What keeps one agent from being woken twice, with any number of replicas:
// every decision on a fief is made holding its row, one wake at a time is open per
// fief, a wake is started by whoever moves it from recorded to running, and one
// whose core crashed is stopped before it is ended.
package app

import (
	"context"
	"errors"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/thesis"
)

var (
	// ErrUnknownWake reports a wake ID with no wake.
	ErrUnknownWake = errors.New("unknown wake")
	// ErrNotKnown reports that whether an agent may be woken isn't known. Nothing was
	// woken, and it is looked at again.
	ErrNotKnown = errors.New("whether the agent may be woken isn't known")
	// ErrWakeStopped is how a runner refuses to start a wake that was stopped.
	ErrWakeStopped = errors.New("the wake was stopped")
	// ErrNoCalendar reports a trading calendar that can't be read, so that when an agent
	// wakes isn't known.
	ErrNoCalendar = errors.New("the trading calendar can't be read")
	// ErrUnreadable reports a fief whose stored records make no sense, so that reading them
	// again gives nothing else (Fiefs.View). Any other error may pass.
	ErrUnreadable = errors.New("the fief's records can't be read")
	// ErrInvalidSetup reports a service built without what it needs.
	ErrInvalidSetup = errors.New("orchestration lacks what it needs")
)

// WakeID identifies one wake. A later one of a fief has a higher ID.
type WakeID int64

// WakeName is what the wake's agent calls it by. It is random and says nothing of any other
// wake, as a WakeID would: how many there are of all agents.
type WakeName string

// EventID identifies an event as the store keeps it.
type EventID int64

// Wake is one waking of a fief's agent, as the store keeps it.
type Wake struct {
	ID WakeID
	// Name is given by the store as the wake is recorded.
	Name  WakeName
	Fief  fiefs.ID
	Agent fiefsapp.AgentID
	Cause orchestration.Cause
	// Due is when a scheduled wake was due, zero for another.
	Due time.Time
	// NoPrices says that a scheduled wake started though the prices of the day it was due
	// on hadn't arrived. The agent is told so.
	NoPrices bool
	State    orchestration.WakeState
	// Failure is why a failed wake failed, and Block what was in the way of one that
	// never started, or was stopped, for it.
	Failure orchestration.Failure
	Block   orchestration.Block
	// Overdue is when an open wake should have gone on to its next state.
	Overdue time.Time
	// Try counts the wakes for the same thing, from 1, while none reaches the agent
	// (orchestration.Attempt), and For is when that happened: when the first of them was
	// due, or was recorded for events. GivenUp says that it isn't tried again though it
	// reached nobody.
	Try     int
	For     time.Time
	GivenUp bool
	// Awake is when the runner said that the agent was awake, zero when it never did.
	Awake time.Time
	// Recorded, Started and Ended are when it got to each state, zero for one it
	// hasn't been in.
	Recorded, Started, Ended time.Time
	// StopSince is since when a running wake is to be stopped, zero for one that isn't, and
	// StopFor how it ends then, whatever the agent does meanwhile.
	StopSince time.Time
	StopFor   End
	// Events are what the agent is told of in it, oldest first, MaxEventsPerWake at most.
	Events []orchestration.Event
	// Reviewed says that its agent wrote a review in it (D-298).
	Reviewed bool
}

// StoredEvent is an event no wake has taken yet.
type StoredEvent struct {
	ID    EventID
	Event orchestration.Event
	// Held says that it goes with the next wake and causes none itself.
	Held bool
}

// Followed is what orchestration keeps of a fief.
type Followed struct {
	Fief fiefs.ID
	// Began is when its agent could first be woken, as once the fief is active, and
	// zero until then.
	Began time.Time
	// Schedule is the one the owner set, nil for the thesis's default.
	Schedule *orchestration.Schedule
	// EventWakes is the day's cap the owner set, nil for the default.
	EventWakes *int
	// PriceMove is the percentage of a price move that wakes the agent, nil for none (D-304).
	PriceMove *kernel.Decimal
	// Through is until when scheduled wakes are dealt with, zero until the fief began.
	Through time.Time
	// Owed is when a scheduled wake was due that waited while the owner changed the
	// schedule, zero when none does.
	Owed time.Time
	// Planned is when the next scheduled wake is due, or was due that no agent was reached
	// for since (orchestration.Reached), zero while that isn't known.
	Planned time.Time
}

// End is how a wake ends.
type End struct {
	State   orchestration.WakeState
	Failure orchestration.Failure
	Block   orchestration.Block
}

// Store keeps the fiefs' schedules, their events and their wakes.
type Store interface {
	FiefStore
	EventStore
	WakeStore
	NameStore
	RepeatStore
	FailureStore
	OldStore
	ReviewStore
	// Now returns the store's clock, which is one for all replicas. The cap's days go by
	// it.
	Now(ctx context.Context) (time.Time, error)
	// InTx runs fn in one transaction, which every store and port on the same database
	// joins through the context it hands on.
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// OldStore forgets what was kept long enough, most at once, and returns how many it was.
type OldStore interface {
	// ForgetEvents deletes the events whose last wake ended before the time as done. One
	// that is still to be told, or was set aside, stays.
	ForgetEvents(ctx context.Context, before time.Time, most int) (int, error)
	// ForgetWakes deletes the wakes that ended before the time.
	ForgetWakes(ctx context.Context, before time.Time, most int) (int, error)
}

// FiefStore keeps when each fief's agent wakes.
type FiefStore interface {
	// Follow returns the fief as orchestration keeps it, from now on if it didn't yet.
	// It holds nothing.
	Follow(ctx context.Context, fief fiefs.ID) (Followed, error)
	// Lock is Follow, holding the fief until the transaction ends. An event can still
	// arrive.
	Lock(ctx context.Context, fief fiefs.ID) (Followed, error)
	// Begin stores that the fief's agent can be woken since at, with nothing due before.
	Begin(ctx context.Context, fief fiefs.ID, at time.Time) error
	// SetSchedule and SetEventWakes store what the owner set, and PassDue until when
	// scheduled wakes are dealt with, an owed one from before too, which changes nothing of a
	// fief that hasn't begun. Owed is the wake still owed under the last schedule, zero for none.
	SetSchedule(ctx context.Context, fief fiefs.ID, s orchestration.Schedule, owed, now time.Time) error
	SetEventWakes(ctx context.Context, fief fiefs.ID, eventWakes int) error
	PassDue(ctx context.Context, fief fiefs.ID, through time.Time) error
	// SetPriceMove stores the price move the owner set, nil for none, and in place of the
	// ones before the days whose closes it passes over, which Passed returns.
	SetPriceMove(ctx context.Context, fief fiefs.ID, percent *kernel.Decimal, passed map[Instrument]kernel.Date) error
	Passed(ctx context.Context, fief fiefs.ID) (map[Instrument]kernel.Date, error)
	// Plan stores when the next scheduled wake is due, and Reached that one planned until then
	// is done with, or skipped for something known.
	Plan(ctx context.Context, fief fiefs.ID, at time.Time) error
	Reached(ctx context.Context, fief fiefs.ID, until time.Time) error
}

// EventStore keeps what happened to the fiefs.
type EventStore interface {
	// AddEvent stores an event of a fief that is followed, and says whether it wasn't
	// stored before.
	AddEvent(ctx context.Context, e orchestration.Event, at time.Time) (bool, error)
	// Untaken returns the fief's events that wait for a wake or are held, oldest first.
	Untaken(ctx context.Context, fief fiefs.ID) ([]StoredEvent, error)
	// Hold holds the events.
	Hold(ctx context.Context, ids []EventID) error
}

// WakeStore keeps the wakes.
type WakeStore interface {
	// Record stores a new wake, which takes the events, and returns its ID.
	Record(ctx context.Context, w *Wake, events []EventID) (WakeID, error)
	// Start moves a recorded wake that isn't overdue at `at` to running, and says whether it
	// did: one of several callers.
	Start(ctx context.Context, id WakeID, at, overdue time.Time) (bool, error)
	// Postpone moves when a recorded wake is overdue, and says whether it did: false
	// for one that has started or ended.
	Postpone(ctx context.Context, id WakeID, overdue time.Time) (bool, error)
	// AskStop stores that a running wake is to be stopped, and how it ends as the first
	// caller says, and says whether to ask for it: not when that was done after before.
	AskStop(ctx context.Context, id WakeID, how End, at, before time.Time) (bool, error)
	// EndWake ends a wake that is in state was, and says whether it did. The events of
	// one that isn't done are held, for the next wake, or set aside once
	// orchestration.MaxFailedTellings wakes failed with them (orchestration.BlamesEvents).
	EndWake(ctx context.Context, id WakeID, was orchestration.WakeState, end End, at time.Time) (bool, error)
	// Wake returns a wake, or ErrUnknownWake.
	Wake(ctx context.Context, id WakeID) (Wake, error)
	// OpenWake returns the fief's wake that hasn't ended, nil when there is none.
	OpenWake(ctx context.Context, fief fiefs.ID) (*Wake, error)
	// WithOpenWake returns the fiefs that have one.
	WithOpenWake(ctx context.Context) ([]fiefs.ID, error)
	// CappedWakes counts the fief's wakes recorded on the day that count against its cap.
	// One that ended and reached no agent doesn't.
	CappedWakes(ctx context.Context, fief fiefs.ID, day orchestration.Day) (int, error)
	// Wakes returns the fief's latest wakes, newest first.
	Wakes(ctx context.Context, fief fiefs.ID, limit int) ([]Wake, error)
}

// NameStore finds a wake by what its agent calls it.
type NameStore interface {
	// NamedWake returns the wake of the agent with the name, or ErrUnknownWake, also for one
	// of another agent's and for text that is no name.
	NamedWake(ctx context.Context, agent fiefsapp.AgentID, name WakeName) (Wake, error)
}

// RepeatStore keeps what decides whether a wake is tried again (orchestration.Attempt).
type RepeatStore interface {
	// Heard stores that the running wake's agent was awake at the time, unless that is
	// stored.
	Heard(ctx context.Context, id WakeID, at time.Time) error
	// GiveUp stores that the wake isn't tried again.
	GiveUp(ctx context.Context, id WakeID) error
}

// FailureStore finds what of the wakes the owner has to know.
type FailureStore interface {
	// FailingFiefs returns the fiefs with that many failed wakes
	// (orchestration.BlamesEvents) since the last one that was done.
	FailingFiefs(ctx context.Context, inARow int) ([]Failing, error)
	// UnstoppedWakes returns the running wakes first asked to stop at or before the time.
	UnstoppedWakes(ctx context.Context, before time.Time) ([]Unstopped, error)
	// SetAsideEvents returns the fiefs with events that were set aside.
	SetAsideEvents(ctx context.Context) ([]SetAside, error)
	// UnreachedFiefs returns the fiefs with that many wakes that reached no agent
	// (orchestration.Unheard) since the last one that did.
	UnreachedFiefs(ctx context.Context, inARow int) ([]Unreached, error)
}

// FiefView is what orchestration reads of a fief.
type FiefView struct {
	Agent fiefsapp.AgentID
	State fiefs.State
	// ActiveSince is when an active fief last became so.
	ActiveSince time.Time
	// Horizon is that of the thesis the fief follows.
	Horizon thesis.Horizon
	// Leased is whether the agent installed now is the one an active fief is leased to, and
	// Granted whether SpiceDB lets it act on the fief. Of any other fief neither is asked.
	Leased, Granted orchestration.Answer
}

// Fiefs reads the fiefs.
type Fiefs interface {
	// Followable returns the fiefs that are active or suspended.
	Followable(ctx context.Context) ([]fiefs.ID, error)
	// View fails while it can't tell all of that, and not because a fief isn't its agent's.
	View(ctx context.Context, fief fiefs.ID) (FiefView, error)
}

// Kills says whether a kill stands over an agent: *fiefsapp.Fiefs. That says nothing of a
// kill that was raised and cleared between two questions. So whoever raises a kill also
// sends an orchestration.EventKill to every fief it reaches (Wakes.Receive): the event tells
// the agent's wake of it when the kill stands no more. It is sent once the kill stands, in a
// transaction after the one that recorded it, and never in that one: a kill succeeds whatever
// happens to its events, and waits for nothing here. From the recording on the kill itself
// keeps agents asleep, refuses their calls and has the gateway refuse their intents. The
// sender tries until the event is stored, and lets nobody clear the kill before that. A wake
// that started in between is stopped when the event arrives.
type Kills interface {
	// CheckWake fails with fiefsapp.ErrKilled while one does (D-275), and with
	// anything else when that isn't known.
	CheckWake(ctx context.Context, agent fiefsapp.AgentID) error
}

// Switches say whether agents run at all.
type Switches interface {
	// AgentsOn is true only while the one switch and the Agents toggle under it are
	// both on (D-212).
	AgentsOn(ctx context.Context) (bool, error)
	// PermissionsEnforced is true only for a core on SpiceDB (D-261).
	PermissionsEnforced(ctx context.Context) (bool, error)
}

// TradingCalendar knows the sessions of the market a fief trades on. For a fief
// with instruments on several, a trading day closes with the last of them.
type TradingCalendar interface {
	// Sessions returns the last session that closed at or before from and every later
	// one that closes until `until`, as far as it knows them.
	Sessions(ctx context.Context, fief fiefs.ID, from, until time.Time) (orchestration.Calendar, error)
}

// Prices knows whether the market data a fief's agent decides on is there.
type Prices interface {
	// Arrived says whether the prices of the trading day that closed then have arrived, for
	// everything the fief holds or may trade.
	Arrived(ctx context.Context, fief fiefs.ID, closed time.Time) (bool, error)
}

// Runner really wakes agents. That a fief never has two agents awake, and that one stops
// when it has to, rests on what an implementation keeps to (runnertest breaks each):
//
//   - A stopped wake never starts. Stop is final: a Run of the same wake after it, on any
//     replica and after any restart, starts nothing and fails with ErrWakeStopped. A core
//     that was paused between moving a wake to running and calling Run would otherwise
//     start an agent for a wake that ended long ago, beside the next one.
//   - Stop stops the wake it is given, by its ID, and no other of the same fief. One that
//     comes late, from a replica that was paused, would otherwise stop the next wake.
//   - Run returns soon after its context ends, whatever the agent does. It ends when the
//     wake's time is up or the core shuts down. A Run that doesn't return holds one of the
//     few places for awake agents, on that replica, for good.
//   - The core gives its jobs longer than Limits.Stop, plus the time to store the end, to
//     finish when it shuts down (its grace period, not the runner's own). A core killed
//     before that leaves the wake running until it is overdue, and the fief waits.
type Runner interface {
	// Run wakes the agent with what w says and returns once the agent has ended the
	// wake, with nil only if it did so itself. Else, as when it was stopped or once ctx
	// ends, it returns an error. It calls awake once the agent has started and has what w
	// says, and not before: a wake that fails without it couldn't start, is held neither
	// against the agent nor against its events, and is tried again as another wake. awake
	// stores that, so it is called at once and takes a few seconds at most. It may be
	// called again.
	Run(ctx context.Context, w *Wake, awake func()) error
	// Stop returns once nothing of the wake runs any more, also on another replica or
	// left by one that crashed, and nothing of it can start. For a wake that doesn't
	// run it just succeeds. When it can't make sure of that it fails, and is asked again.
	Stop(ctx context.Context, w *Wake) error
}

// Queue asks for work on any replica, in the transaction the context carries: it is
// asked for exactly when what it is about is stored.
type Queue interface {
	// Consider asks for Wakes.Consider, unless a look at the fief waits already.
	Consider(ctx context.Context, fief fiefs.ID) error
	// Stop asks for Wakes.Stop, which may take long, apart from the looks.
	Stop(ctx context.Context, id WakeID) error
	// Run asks for Wakes.Run.
	Run(ctx context.Context, id WakeID) error
}

// ChangeKind is what a Change is of.
type ChangeKind string

// The kinds of change, a closed set.
const (
	ChangeWake       ChangeKind = "wake"
	ChangeSchedule   ChangeKind = "schedule"
	ChangeEventWakes ChangeKind = "event_wakes"
	ChangeReview     ChangeKind = "review"
	ChangePriceMove  ChangeKind = "price_move"
)

// Change is a change for the audit log (D-211): IDs and kinds, never a text or an
// amount.
type Change struct {
	Kind ChangeKind
	Fief fiefs.ID
	// Wake, Cause, State, Failure and Block are of a wake that got to a new state.
	Wake    WakeID
	Cause   orchestration.Cause
	State   orchestration.WakeState
	Failure orchestration.Failure
	Block   orchestration.Block
	// ThesisVersion is that of a review that was written, whose text a Change never has.
	ThesisVersion int
	// Session is the owner's behind a setting.
	Session string
	At      time.Time
}

// Auditor appends the entry of a change to the audit log, inside the transaction
// that stores it. A change whose entry can't be written is not made.
type Auditor interface {
	RecordChange(ctx context.Context, c *Change) error
}
