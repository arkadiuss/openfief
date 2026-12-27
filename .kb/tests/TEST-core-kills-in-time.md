---
title: How soon a kill cancels while the database is held
status: active
sourceFile: cmd/core/killsintime_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-233, D-248 and D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on kills with a full pool, 2026-12-26
  recorded_at: '2026-12-27T00:17:38.650Z'
id: TEST-core-kills-in-time
type: test
---
Holds every connection of the core's pool, a fief's row, the ledger's list and the passkey's row on PostgreSQL, kills, and measures when each cancel was sent.