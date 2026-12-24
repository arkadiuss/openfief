---
title: Given a fief whose lease, gains, shortfall and settings change, when its history is read, then each flow and each decision is a row
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T15:17:17.252Z'
id: SCEN-fiefs-flows-and-decisions-kept
type: scenario
---
Given a fief that sweeps a gain, compounds another, has its lease raised and lowered and is re-approved with a top-up, when its rows are read, then each flow is there with its amount, those that moved money with the value before and after and the peak the domain scaled, the lease is what its flows add up to, and each decision is there with its approval. Given a fief that can't be valued, when a sale sweeps a gain, then the fill is booked and the sweep is listed as waiting for its value, a lease change and a narrowed drawdown limit are refused, and the sweep gets its value once, the oldest first, from a peak no lower than the last.

Amounts and instruments are synthetic.