---
title: Given a sleeve with cash for one of six proposed fiefs, when all are approved at once, then one is
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-23T23:32:35.369Z'
id: SCEN-fiefs-sleeve-cash
type: scenario
---
Given a sleeve with 8,000 PLN and six proposed fiefs of 5,000 PLN each, when the owner approves all six at once, then exactly one is approved; a raised lease past the cash is refused, a lowered one never is, and an approval is refused while the cash can't be read. Given two fiefs whose leases are more than the sleeve's cash, when one is reactivated with a top-up, then it is refused, and without one it isn't. Given a gain compounded while an approval reads the cash, when that takes the leases past it, then the approval is refused, and one that never sees them stand still is refused and can be tried again.

Amounts and instruments are synthetic.