---
title: A review keeps the figures of its moment
status: active
sourceFile: cmd/core/reviewrecords_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-320, with the coordinator session's brief on reading the agent's reviews, 2027-01-01
  recorded_at: '2027-01-01T23:20:28.000Z'
id: TEST-core-review-records
type: test
---
On a disposable PostgreSQL: a written review has the fief's holdings, value, fall and drawdown limit as its page's code reads them, they are read back as stored and can't be changed or deleted, and a read of them that fails in the database leaves the review stored with every figure not known.