---
title: Table and golden tests of the demo's prices
status: active
sourceFile: internal/demo/prices_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24
  recorded_at: '2026-12-24T14:21:48.628Z'
id: TEST-demo-prices
type: test
---
Compares the market data of datasets made on different days, fixes a few prices of the demo's seed, reads days past a dataset's last one and walks ten years of six seeds.