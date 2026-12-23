---
title: Given a fief's budget after any sequence of operations, when it is recorded and restored, then it behaves the same, and a damaged one is refused
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T11:55:43.905Z'
id: SCEN-fiefs-budget-stored-whole
type: scenario
---
Given budgets after random sequences of reservations, fills, sales, releases and lease changes, when each is recorded and restored, then the restored one is recorded the same and carries on within the same invariants; a record with a negative amount, another currency, or a reservation, holding or fill that is there twice is refused; and an intent sent to a stored fief whose reserved total was changed by hand fails and is not stored.

Amounts and instruments are synthetic.