---
title: Table tests of the simulated broker's market rules
status: active
sourceFile: internal/execution/app/simbroker/market_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-55, D-68, D-233, D-234 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the product's simulated broker, 2026-12-24
  recorded_at: '2026-12-24T16:21:26.135Z'
id: TEST-execution-simulated-market
type: test
---
Finds the first day of a made-up week that reaches a limit, has a day begin where the clock is, and gives the broker closes it can't use.