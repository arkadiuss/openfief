---
title: Given a kill of each scope and a change that gives a fief authority, when both run at the same moment, then the change is refused or the kill finds what it gave
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-24T00:14:14.310Z'
id: SCEN-fiefs-global-kill-stands
type: scenario
---
Given a kill of an agent, a sleeve or everything, when an approval, an activation, a reapproval, an intent or a routing is held open while the kill begins, then the kill waits and stops the fief; when the change begins once the kill is recorded and no fief is stopped yet, then it is refused. While the kill stands each of them and waking the agent is refused, another agent's fief of another sleeve is held up by the global kill alone, and the owner's sell-all is routed, filled and settled; clearing it needs the owner's approval, leaves the fief suspended until it is reapproved and leaves an overlapping kill standing. Given two kills of one scope, when the owner clears the first, then it is refused and both stand; when they clear the second, both end; and a repeat of that clear leaves a third standing. Given a kill whose record commits after a later one's, when the owner clears the later one, then the late one still stands.

Amounts and instruments are synthetic.