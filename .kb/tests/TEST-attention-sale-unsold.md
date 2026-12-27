---
title: What an item says of a sale with units unsold
status: active
sourceFile: internal/attention/app/trading_test.go
verification_scope: unit
origin:
  kind: agent
  ref: D-306 of docs/DESIGN.md as of 2026-12-26, and the coordinator session's brief of that day
  recorded_at: '2026-12-26T22:08:43.315Z'
id: TEST-attention-sale-unsold
type: test
---
Makes an item of each trading check with the longest names there may be, the sale that ended with units unsold among them, and checks that each fits its title and detail and that one check that fails stops no other.