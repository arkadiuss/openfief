---
title: The wake of a fief that becomes active, over PostgreSQL
status: active
sourceFile: cmd/core/wakes_activation_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212, D-260 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief that becomes active while agents are off, 2026-12-26
  recorded_at: '2026-12-26T03:33:43.000Z'
id: TEST-core-wakes-activation
type: test
---
A fief that becomes active with a cap of none, the same event delivered twice, one after a kill that was cleared, a kill that comes before the first wake or before anybody looked, and one that becomes active while agents are off or their permissions aren't enforced.