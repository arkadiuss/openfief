---
title: Given a fief whose lease, gains, shortfall and settings change, when its history is read, then each flow and each decision is a row
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T11:55:54.041Z'
id: SCEN-fiefs-flows-and-decisions-kept
type: scenario
---
Given a fief that sweeps a gain, compounds another, has its lease raised and lowered and is re-approved with a top-up, when its rows are read, then each flow is there with its amount, those that moved money with the values the valuer gave, the lease is what its flows add up to, and each decision is there with its approval; a lease change the fief can't be valued around is refused, while a fill is booked and says so.

Amounts and instruments are synthetic.