---
title: Which waiting intents nothing can end, and from when a driver says so
status: active
sourceFile: internal/execution/app/stuck_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/dev/code-organization.md, "The composition root", with D-238 and D-285
  recorded_at: '2027-01-02T08:49:04.000Z'
id: TEST-execution-stuck-intents
type: test
---
Table tests: which waiting intents count as unendable, that a stuck fief is told of 15 minutes after the round that first saw it so and not before a first round, and how the orders left open are counted.