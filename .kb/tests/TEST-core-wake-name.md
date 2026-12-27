---
title: An agent finds its wake by a random name, and no other fief's
status: active
sourceFile: cmd/core/wakes_name_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-253 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T21:23:34.000Z'
id: TEST-core-wake-name
type: test
---
Over PostgreSQL: two wakes of a fief have a random name each. The fief finds its own by it; asked by another fief, or for a made-up name, an empty one, a number, and text PostgreSQL doesn't take, the answer is the same.