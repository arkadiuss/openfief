---
title: What may not get round a rule set
status: active
sourceFile: cmd/core/fiefrulesguards_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-240, D-242, D-248 in section 4 of docs/DESIGN.md, with the review of the pre-trade rules, 2026-12-24
  recorded_at: '2026-12-24T19:49:32.840Z'
id: TEST-core-fief-rules-guards
type: test
---
Changes a rule set the owner didn't see, damages one, voids its approval, submits past its expiry, and counts on PostgreSQL how often the market data is asked for, one intent after another and at once.