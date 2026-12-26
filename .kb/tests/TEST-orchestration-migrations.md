---
title: The orchestration migrations load in order
status: active
sourceFile: internal/orchestration/postgres/migrations_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T15:44:52.936Z'
id: TEST-orchestration-migrations
type: test
---
Every embedded migration has a version number, with no gap and none twice.