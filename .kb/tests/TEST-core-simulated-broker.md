---
title: The simulated broker in PostgreSQL and behind the order gateway
status: active
sourceFile: cmd/core/simbroker_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-55, D-68, D-233, D-234 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the product's simulated broker, 2026-12-24
  recorded_at: '2026-12-24T16:21:26.320Z'
id: TEST-core-simulated-broker
type: test
---
Runs the same contract over PostgreSQL, removes the demo's marker between calls, plays the demo's year a day at a time, and has the gateway trade over both stores with answers lost.