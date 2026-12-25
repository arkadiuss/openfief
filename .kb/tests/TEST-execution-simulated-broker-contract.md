---
title: The simulated broker's contract, in memory
status: active
sourceFile: cmd/core/simbrokercontract_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-55, D-68, D-233, D-234 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the product's simulated broker, 2026-12-24
  recorded_at: '2026-12-24T16:49:57.909Z'
id: TEST-execution-simulated-broker-contract
type: test
---
Runs the contract of the simulated broker over its in-memory store: orders on a made-up week, refusals, cancels, cursors, replicas at once and a clock that is behind.