---
title: An agent finds its wake by a random name, and no other fief's
status: active
sourceFile: cmd/core/wakes_name_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T03:58:11.000Z'
id: TEST-core-wake-name
type: test
---
Over PostgreSQL: two wakes of a fief have a random name each. Its agent finds them by it; asked by another agent, or for a made-up name, an empty one, a number, and text PostgreSQL doesn't take, the answer is the same.