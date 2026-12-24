---
title: Given a fief approved without a rule set, when it is activated, then it is refused
status: active
origin:
  kind: agent
  ref: Author decisions D-161, D-239, D-240, D-244, D-265, D-275, D-276 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24
  recorded_at: '2026-12-24T15:46:07.835Z'
id: SCEN-fiefs-rule-set-approved
type: scenario
---
Given a fief approved with a rule set, when it is activated, then it is active; given one approved without, or approved afresh without one after a kill voided the approval that gave it one, then it is refused. Given a used approval, when it comes again with the same rule set, then nothing changes, and with another it is refused. Given an active fief, when the owner tightens its rule set and then loosens it back, then the first needs their session alone and the second an approval, which doesn't work again once a tighter one holds. Given stored versions, when a row is updated or deleted, then the database refuses.

Amounts and instruments are synthetic.