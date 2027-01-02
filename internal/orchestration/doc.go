// Package orchestration is the orchestration context: when a fief's agent
// wakes (docs/DESIGN.md D-260, GR-7). It holds the rules as pure functions over
// values:
//
//   - A fief's Schedule: weekly for a long-term thesis and after every trading
//     day's close for a short-term one, unless the owner set another
//     (DefaultSchedule), and which close it is due at (Schedule.Next,
//     Schedule.LastDue).
//   - The events that wake an agent (EventKind.Wakes) and the day's cap on the
//     wakes they cause (DefaultEventWakes, Cause.Capped).
//   - Whether the agent may be woken at all (Authority.Readiness): never while
//     agents are switched off (D-212), a kill stands (D-275), the fief isn't
//     active (D-239) or permissions aren't SpiceDB's (D-261), and never while
//     any of these isn't known.
//   - What happens now (Decide): a wake starts, or events wait or are held for
//     the next wake.
//   - The Review an agent writes of its fief in a wake (D-298), and its limits
//     (Review.Check).
//
// Nothing here starts an agent.
package orchestration
