---
title: What a failed wake is held against, and what stops an agent, over PostgreSQL
status: active
sourceFile: cmd/core/wakes_blame_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-211, D-212 and D-260 in section 4 of docs/DESIGN.md, with the coordinator session's answers on how long events and wakes are kept, 2026-12-25
  recorded_at: '2026-12-25T01:27:11.089Z'
id: TEST-core-wakes-blame
type: test
---
Wakes that no agent started for and wakes whose core crashed, the owner's feedback in failing wakes, a kill cleared before anybody looked or before the wake started, a fief that is revoked, an agent that ends as it is stopped, and a stop that fails.