---
title: Given a kill of each scope and a change that gives a fief authority, when both run at the same moment, then the second waits for the first and the fief is left without authority
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T17:22:14.524Z'
id: SCEN-fiefs-global-kill-stands
type: scenario
---
Given a kill of an agent, a sleeve or everything, when an approval, an activation, a reapproval, an intent or a routing is held open while the kill begins, then the kill waits and finds the fief; when the kill is held open while the change begins, then the change waits and is refused. While the kill stands each of them and waking the agent is refused, another agent's fief of another sleeve is held up by the global kill alone, and the owner's sell-all is routed, filled and settled; clearing it needs the owner's approval, leaves the fief suspended until it is reapproved and leaves an overlapping kill standing; and a kill that couldn't suspend a fief can't be cleared before it did.

Amounts and instruments are synthetic.