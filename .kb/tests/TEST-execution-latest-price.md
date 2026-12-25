---
title: Table tests of a quote's basis and age
status: active
sourceFile: internal/execution/latestprice_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-243, D-248, D-273, D-277, D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24
  recorded_at: '2026-12-24T15:47:10.774Z'
id: TEST-execution-latest-price
type: test
---
Reads one last close during and after its session, over a weekend and up to six sessions later, and refuses prices and calendars no quote can be made of.