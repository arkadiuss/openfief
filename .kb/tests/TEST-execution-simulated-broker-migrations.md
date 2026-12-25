---
title: Test of the simulated broker's embedded migrations
status: active
sourceFile: internal/execution/simbroker/postgres/migrations_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-55, D-68, D-233, D-234 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the product's simulated broker, 2026-12-24
  recorded_at: '2026-12-24T16:21:26.353Z'
id: TEST-execution-simulated-broker-migrations
type: test
---
Loads the simulated broker's embedded migrations without a database and checks that their versions run from one with no gap.