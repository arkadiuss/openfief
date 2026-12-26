---
title: Holdings that ended
status: active
sourceFile: internal/ledger/holding_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's findings in the fief's value, 2026-12-25
  recorded_at: '2026-12-25T18:50:05.762Z'
id: TEST-ledger-ended-holdings
type: test
---
Folds entries with a sale of a whole holding, one bought and sold on the same day, one still held and one that ended too long ago, and lists the ended ones with their last held day. Instruments are synthetic.