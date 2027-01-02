---
title: Table test of a fill reported again with other figures
status: active
sourceFile: internal/execution/intent_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-247 and D-294, and the review of alpha.4 on a fill reported again with other figures
  recorded_at: '2027-01-01T17:20:35.000Z'
id: TEST-execution-fill-other-figures
type: test
---
Reports a booked fill again with the same figures, written otherwise or at another time, and with other units, price, total and fee, and checks which are a repeat and which are told apart, and that none changes the order.