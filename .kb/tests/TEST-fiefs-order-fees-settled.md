---
title: The fees of a settled order are judged against what filled
status: active
sourceFile: internal/fiefs/orderfee_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief after the merge of the approvals with the fiefs' rights, 2026-12-25
  recorded_at: '2026-12-26T01:21:17.993Z'
id: TEST-fiefs-order-fees-settled
type: test
---
Tables: a fee of the whole order whose rest was cancelled, one charged while no schedule could be read, a schedule that still can't be read, and one told of already; and a part of a holding sold on a fully used lease.