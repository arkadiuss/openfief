---
title: What a deleted account keeps, and the ID a new one of its name gets
status: active
sourceFile: internal/ledger/removal_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T18:46:03.931Z'
id: TEST-ledger-removal
type: test
---
Table tests of the pure rules: an account with a current transaction is refused with their number, one with history only is hidden, one never named by the log is erased; a name whose ID a removed account had gets the next free number; and the whole-log check counts removed accounts apart. Synthetic accounts and amounts.