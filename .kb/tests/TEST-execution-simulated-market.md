---
title: Table tests of the simulated broker's market
status: active
sourceFile: internal/execution/brokertest/market_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24
  recorded_at: '2026-12-24T14:21:48.847Z'
id: TEST-execution-simulated-market
type: test
---
Places buys and sales on a made-up week of prices, asked hourly, daily and once, over a weekend, with a price source that is down and with ones it can't use.