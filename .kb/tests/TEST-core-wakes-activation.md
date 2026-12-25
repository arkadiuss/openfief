---
title: The wake of a fief that becomes active, over PostgreSQL
status: active
sourceFile: cmd/core/wakes_activation_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260 as approved on 2026-12-25, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the wake of a fief that becomes active, 2026-12-25
  recorded_at: '2026-12-25T11:52:05.000Z'
id: TEST-core-wakes-activation
type: test
---
A fief that becomes active with a cap of none, the same event delivered twice, one after a kill that was cleared, and a kill that comes before the first wake or before anybody looked.