---
title: Given an account with cash for one of several approvals and a raise, when all are made at once from two sleeves, then one passes
status: active
origin:
  kind: agent
  ref: Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24
  recorded_at: '2026-12-24T10:02:58.075Z'
id: SCEN-fiefs-account-cash
type: scenario
---
Given an account with 6,000 PLN and a fief of 1,000 PLN, when six fiefs of 5,000 PLN of two sleeves are approved and the first's lease is raised to 6,000 at the same moment, then exactly one passes. Given a fief of 5,000 PLN with an open order, when one of 3,000 is approved with 7,999 PLN in the account, then it is refused; once the order filled for 1,000 and a fee of 1, it is approved with 6,999 PLN and refused with a grosz less. Given an account whose cash can't be read, or whose fiefs change at every reading, when a fief is approved, then it is refused. A lowered lease is never refused, and another account's fiefs don't count. Given a suspended fief of an account whose cash doesn't cover its fiefs, when it is approved again, with a top-up or without, then it is refused, and while another approval on the account is under way it waits for that one.

Amounts and instruments are synthetic.