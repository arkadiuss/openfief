---
title: Given approved fiefs, when the passkey that signed their approvals is removed, then those not yet active are proposed again in the same transaction
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T22:05:19.945Z'
id: SCEN-fiefs-voided-approval-stored
type: scenario
---
Given fiefs approved, active, only proposed, damaged and unknown, when the caller names them for a removed passkey, then the approved ones are proposed again with that cause, the others stay as they are and the damaged and the unknown one are named; the damaged one is voided by a second call once it is repaired; and when the removal fails nothing is voided. Given a database with a fief in each state from before the cause was stored, when it is upgraded, then each reads back as it was and the approved one can be voided.

Amounts and instruments are synthetic.