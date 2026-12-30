---
title: Deleting an account's only lots clears their market data gap
status: active
sourceFile: cmd/core/catchup_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The review of 2026-12-30 of the change for the author's first real deployment; D-94 and D-130 in docs/DESIGN.md
  recorded_at: '2026-12-30T00:10:24.000Z'
id: TEST-core-deleted-lots-clear-gap
type: test
---
Runs the core on PostgreSQL, lets the connector die while it loads, deletes both lots of the account and reads the Inbox.