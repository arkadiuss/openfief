---
title: The latest price from the market-data connector
status: active
sourceFile: cmd/core/fiefprices_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-243, D-248, D-273, D-277, D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24
  recorded_at: '2026-12-24T15:47:13.427Z'
id: TEST-core-connector-prices
type: test
---
Has a fake lookup answer with closes, none, another ISIN, several listings and errors, and checks the price, its day and its source.