---
title: Unit tests of an order's fee under an account's fee rule
status: active
sourceFile: internal/jurisdiction/fee_test.go
verification_scope: unit
origin:
  kind: agent
  ref: D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-27 on fees past the owner's fee rule, as the coordinator session relayed them
  recorded_at: '2026-12-30T13:17:06.395Z'
id: TEST-jurisdiction-order-fee
type: test
---
Estimates the fee of an order under a fee rule: a rate above the minimum, the minimum, a minimum in the order's own foreign currency with the conversion added, a rule that charges nothing and a conversion alone, each with the exact expected amount; a rule whose minimum is in another currency than the order is refused with ErrFeeCurrency.