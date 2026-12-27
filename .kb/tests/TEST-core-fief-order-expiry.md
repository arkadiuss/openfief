---
title: When intents, orders and the owner's sale end
status: active
sourceFile: cmd/core/fiefexpiry_test.go
verification_scope: integration
origin:
  kind: agent
  ref: D-306 of docs/DESIGN.md as of 2026-12-26 and the coordinator session's brief of that day
  recorded_at: '2026-12-26T21:57:30.675Z'
id: TEST-core-fief-order-expiry
type: test
---
Intents of a manual fief before and after the next session opens, marked and not, with a calendar that can't be read and an opening that moved; an order routed or working whose intent expires; the owner's sale at its session's close, sold in no, some or all units, one the broker never got, one whose placement nobody knows, and one the owner cancelled.