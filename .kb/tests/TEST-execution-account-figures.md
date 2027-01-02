---
title: An account's cash is told from its ledger and then the booked fills
status: active
sourceFile: internal/execution/app/accountfigures_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-238, D-285
  recorded_at: '2027-01-02T04:00:42.000Z'
id: TEST-execution-account-figures
type: test
---
Over fake ports: an account's cash with and without a trading connection, the ledger read before the booked fills, booked fills without a connection, and each read that fails.