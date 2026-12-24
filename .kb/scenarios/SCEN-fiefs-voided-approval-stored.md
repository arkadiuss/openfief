---
title: Given approved fiefs, when the passkey that signed their approvals is removed, then those not yet active are proposed again in the same transaction
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-23T23:32:36.888Z'
id: SCEN-fiefs-voided-approval-stored
type: scenario
---
Given fiefs approved, active, only proposed, damaged and unknown, when the caller names them for a removed passkey, then the approved ones are proposed again with that cause, the others stay as they are and the damaged and the unknown one are named; the damaged one is voided by a second call once it is repaired; and when the removal fails nothing is voided. Given a core that doesn't know the column of the cause, when it stores a fief, then it is stored without one.

Amounts and instruments are synthetic.