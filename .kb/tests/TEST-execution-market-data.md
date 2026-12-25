---
title: Market data with parts missing or down
status: active
sourceFile: internal/execution/app/fiefrules_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-243, D-248, D-273, D-277, D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24
  recorded_at: '2026-12-24T15:47:12.103Z'
id: TEST-execution-market-data
type: test
---
Has the price, the calendar, the time and the turnover each missing or down, over fakes, and checks what is told and what fails.