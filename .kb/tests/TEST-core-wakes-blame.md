---
title: What a failed wake is held against, and what stops an agent, over PostgreSQL
status: active
sourceFile: cmd/core/wakes_blame_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260 as approved on 2026-12-25, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the wake of a fief that becomes active, 2026-12-25
  recorded_at: '2026-12-25T11:52:05.000Z'
id: TEST-core-wakes-blame
type: test
---
Wakes that no agent started for and wakes whose core crashed, a kill cleared before anybody looked or before the wake started, a fief that is revoked, an agent that ends as it is stopped, and a stop that fails.