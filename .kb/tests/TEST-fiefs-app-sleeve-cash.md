---
title: The cash of a sleeve is read from its accounts and then from what was spent
status: active
sourceFile: internal/fiefs/app/sleevecash_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-238, D-285
  recorded_at: '2027-01-02T04:00:42.000Z'
id: TEST-fiefs-app-sleeve-cash
type: test
---
Over fake ports: the accounts of an offensive sleeve in ID order, none for another, the order of the reads, and each read that fails.