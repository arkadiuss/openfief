---
title: The simulated broker's fee
status: active
sourceFile: internal/execution/app/simbroker/fee_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-238, D-243, D-248, D-280 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25
  recorded_at: '2026-12-25T06:48:52.000Z'
id: TEST-execution-simbroker-fee
type: test
---
The same fee for any order, and none at a price in another currency.