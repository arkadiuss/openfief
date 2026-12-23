---
title: Given a source or the outbox that fails, when a change is made, then nothing of it is stored, and exits still work
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T15:44:06.336Z'
id: SCEN-execution-ledger-fails-closed
type: scenario
---
Given a rule source, market data or fees that can't be read, when an intent is submitted, then it is refused and nothing is stored; given an outbox that refuses an event, when an intent, a fill, a kill or a mode change is made, then no row of any table changes; and given any source down, a kill, a fill and a confirmed cancel still go through, and a fill past its reservation with the fees unreadable is booked with that as its breach.

Amounts and instruments are synthetic.