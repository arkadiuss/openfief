---
title: The turnover and the calendar as the core has them
status: active
sourceFile: cmd/core/fiefturnover_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-242, D-248, D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24
  recorded_at: '2026-12-24T18:27:14.154Z'
id: TEST-core-stored-turnover
type: test
---
Stores the demo's prices on PostgreSQL and asks for a turnover, takes one volume away and asks again, and asks for the market data of an instrument the simulated broker doesn't trade.