---
title: A history starts from a fresh load
status: active
sourceFile: cmd/demo-seed/load_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-161 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T14:36:18.000Z'
id: TEST-demo-seed-history
type: test
---
On PostgreSQL: a load that a history follows marks it as not complete and empties a demo whose history isn't complete; one whose history is complete is left alone; a load that no history follows says nothing of one.