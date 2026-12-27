---
title: The hand-over of revoked fiefs
status: active
sourceFile: cmd/core/fiefhandover_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-239 and D-250 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-27T08:38:54.216Z'
id: TEST-core-fief-hand-over
type: test
---
Revokes fiefs with and without an open order on PostgreSQL and makes rounds before and after the order is done.