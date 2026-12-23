---
title: Given a sleeve with cash for one of six proposed fiefs, when all are approved at once, then one is
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T16:07:44.240Z'
id: SCEN-fiefs-sleeve-cash
type: scenario
---
Given a sleeve with 8,000 PLN and six proposed fiefs of 5,000 PLN each, when the owner approves all six at once, then exactly one is approved; a raised lease past the cash is refused, a lowered one never is, and an approval is refused while the cash can't be read. Given two fiefs whose leases are more than the sleeve's cash, when one is reactivated with a top-up, then it is refused, and without one it isn't.

Amounts and instruments are synthetic.