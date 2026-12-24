---
title: Table test of which load continues the demo a database holds
status: active
sourceFile: cmd/demo-seed/guard_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24
  recorded_at: '2026-12-24T15:00:25.287Z'
id: TEST-demo-seed-continued
type: test
---
Compares the marker of a loaded demo with loads of the same, a later and an earlier day, of another seed and of another or an unknown build: only a later day of the same seed and build continues it.