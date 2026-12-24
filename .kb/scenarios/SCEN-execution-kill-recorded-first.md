---
title: Given a kill whose caller has gone and one of whose fiefs is held, when it runs, then it stands, stops the others and is finished later
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the second review of the budget ledger, 2026-12-24
  recorded_at: '2026-12-24T01:25:11.843Z'
id: SCEN-execution-kill-recorded-first
type: scenario
---
Given two agents that each lease from two sleeves, when everything, a sleeve or an agent is killed and the caller's context ends at once, then the kill can be read from outside before any fief is stopped, and every approval in the scope is voided, every active fief suspended and their intents released, with nothing outside it changed. Given a fief whose row another transaction holds, when its scope is killed, then the others are stopped and their orders told first, the kill stands unfinished, no intent of the held fief is routed, and resuming it stops the fief once the row is free. Given an approval, an activation, a reapproval, an intent or a routing that read no kill and is held open longer than the kill waits, when the kill gives up on it, then a fill of another fief was booked meanwhile, the kill is unfinished and can't be cleared, what the change gave can't be used, and resuming the kill takes it back. Given a slow replica, when the owner cleared the kill and approved the fief again, then it leaves the fief active, wherever it was with the kill. Given submissions for one held fief that wait on every connection of the core's pool, when everything is killed, then the kill is recorded, the other fief is stopped and the held one once it is free. Given a caller that waits, over the first fief told, for the second to be stopped, when both are killed, then the second is stopped and told after it.

Amounts and instruments are synthetic.