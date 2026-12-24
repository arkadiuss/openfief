---
title: Given a source or the outbox that fails, when a change is made, then nothing of it is stored, and exits still work
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-23T23:32:33.802Z'
id: SCEN-execution-ledger-fails-closed
type: scenario
---
Given a rule source, market data or fees that can't be read, when an intent is submitted, then it is refused and nothing is stored; given an outbox that refuses an event, when an intent, a fill or a mode change is made, then no row of any table changes, and a kill stands, stops what it can and is unfinished; given rules that change, or eleven seconds that pass, between the reading and the transaction, when an intent is submitted, approved or routed, then it is refused and nothing is written; and given any source down, a kill, a fill and a confirmed cancel still go through, and a fill past its reservation with the fees unreadable is booked with that as its breach.

Amounts and instruments are synthetic.