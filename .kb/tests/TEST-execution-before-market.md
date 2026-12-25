---
title: The rules that need no market data
status: active
sourceFile: internal/execution/beforemarket_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-242 in section 4 of docs/DESIGN.md, with the review of the pre-trade rules, 2026-12-24
  recorded_at: '2026-12-24T19:49:35.695Z'
id: TEST-execution-before-market
type: test
---
Judges an intent by the part of a policy that needs no market data, with and without the rate limit.