---
title: Table test of which load continues the demo a database holds
status: active
sourceFile: cmd/demo-seed/guard_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-161 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T14:36:18.000Z'
id: TEST-demo-seed-continued
type: test
---
Compares the marker of a loaded demo with loads of the same, a later and an earlier day, of another seed and of another version: only a later day of the same seed and version continues it.