---
title: Given fiefs being activated and reapproved, when everything is killed at the same moment, then none is active and nothing is reserved
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T12:36:57.826Z'
id: SCEN-fiefs-global-kill-stands
type: scenario
---
Given approved fiefs being activated, suspended ones being reapproved and an intent for each, when a global kill runs at the same moment, then no fief is active and no reservation is open afterwards; every further activation, reapproval, intent and routing is refused until the owner clears the kill, which leaves every fief suspended; and a kill that couldn't suspend a fief can't be cleared before it did.

Amounts and instruments are synthetic.