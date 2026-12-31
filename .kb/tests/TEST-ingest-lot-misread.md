---
title: Lines of a list that must not be read wrong
status: active
sourceFile: internal/ingest/lotmisread_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-315 and D-98 in section 4 of docs/DESIGN.md, and the coordinator session's brief on the review of lot entry, 2026-12-31
  recorded_at: '2026-12-31T17:50:10.072Z'
id: TEST-ingest-lot-misread
type: test
---
Table tests over numbers whose separator may group thousands, amounts, rates and dates written in other ways, orders with numbers in their row, and a table copied one cell a line whose numbers come before the series: each is read right or needs a fix.