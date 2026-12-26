---
title: The demo's synthetic volumes
status: active
sourceFile: internal/demo/volume_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-68, D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24
  recorded_at: '2026-12-24T18:33:55.206Z'
id: TEST-demo-day-volume
type: test
---
Checks that every price of a year has a volume, that they differ, and those of one day of the demo's seed.