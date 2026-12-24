---
title: Table test of consuming a fief's lots
status: active
sourceFile: internal/fiefs/app/lots_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T11:55:42.758Z'
id: TEST-fiefs-lots
type: test
---
Consumes part of, exactly and more than the lots of one instrument, oldest first, and checks the cost taken and the lots left.