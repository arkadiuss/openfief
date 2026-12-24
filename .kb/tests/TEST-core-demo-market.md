---
title: Test of the simulated broker's market on the demo's prices
status: active
sourceFile: cmd/core/demomarket_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24
  recorded_at: '2026-12-24T14:21:48.899Z'
id: TEST-core-demo-market
type: test
---
Buys one of the demo's instruments under its price and passes days until it fills, at the price a later dataset has for that day.