---
title: Closes stored between two days
status: active
sourceFile: cmd/core/pricedcloses_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's findings in the fief's value, 2026-12-25
  recorded_at: '2026-12-25T18:50:06.904Z'
id: TEST-core-priced-closes
type: test
---
Asks the wired store of prices whether an instrument has a close in some days, for another symbol and with a store that fails.