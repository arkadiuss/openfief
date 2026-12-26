---
title: The owner's sale of a fief's holdings, over PostgreSQL
status: active
sourceFile: cmd/core/fiefsale_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-245, D-246, D-266, D-271, D-276 and D-282 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25
  recorded_at: '2026-12-25T07:04:42.000Z'
id: TEST-core-fief-sale
type: test
---
A holding without a price beside one with, the same approval again, ten confirmations at once, each refusal with nothing stored, a late fill during the sale, and an account the owner trades by hand.