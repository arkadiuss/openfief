---
title: The Inbox says that market data stopped soon after a connector dies while loading
status: active
sourceFile: cmd/core/catchup_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The review of 2026-12-29 of the change for the author's first real deployment; D-94, D-49 and D-189 in docs/DESIGN.md
  recorded_at: '2026-12-29T23:50:46.000Z'
id: TEST-core-catch-up-dies
type: test
---
Runs the core on PostgreSQL with a connector that delivers two batches and then fails for good, and one run of the attention checks after each failure.