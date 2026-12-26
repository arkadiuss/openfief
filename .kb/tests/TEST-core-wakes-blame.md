---
title: What a failed wake is held against, and what stops an agent, over PostgreSQL
status: active
sourceFile: cmd/core/wakes_blame_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on a fief that isn't its agent's, 2026-12-26
  recorded_at: '2026-12-26T14:32:16.000Z'
id: TEST-core-wakes-blame
type: test
---
Wakes that no agent started for and wakes whose core crashed, a kill cleared before anybody looked or before the wake started, a fief that is revoked, one whose agent was replaced or that SpiceDB took away, an agent that ends as it is stopped, and a stop that fails.