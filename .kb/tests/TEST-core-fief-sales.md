---
title: What a fief may sell under a narrower scope
status: active
sourceFile: cmd/core/fiefsales_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-51, D-240, D-242, D-249, D-250 and D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on sales, the scope's expiry and the rate limit, 2026-12-25
  recorded_at: '2026-12-25T09:59:47.857Z'
id: TEST-core-fief-sales
type: test
---
Takes the instrument of a fief's holding off its list and lowers its maximum notional on PostgreSQL, and then buys, sells too much, sells the whole holding in one order, and approves a sale that waited. Has routed orders go out after the scope expired.