---
title: A booked fill reported with other figures is kept apart over PostgreSQL
status: active
sourceFile: cmd/core/budgetledger_keptfills_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-247 and D-294, and the review of alpha.4 on a fill reported again with other figures
  recorded_at: '2027-01-01T17:20:35.000Z'
id: TEST-core-fill-other-figures
type: test
---
Reports a booked fill again with another price, fee or a rebate, and checks that the books don't change, that it is kept once with one event, that its fief is suspended and its order unsettled until the owner answers, and that the answer books nothing.