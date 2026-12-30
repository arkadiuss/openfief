---
title: Unit tests of a fief's fills and settling by a fee rule its owner set
status: active
sourceFile: internal/fiefs/orderfee_test.go
verification_scope: unit
origin:
  kind: agent
  ref: D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-30 on fees past the owner's fee rule, as the coordinator session relayed them
  recorded_at: '2026-12-30T10:43:01.650Z'
id: TEST-fiefs-owners-fee-rule
type: test
---
Books the last of three parts of a buy and of a sale on a lease used whole, under a schedule that says the owner set it: a fee the rule explains, one a grosz past it and one nine times it leave the fief active, with past_fee_rule for what the rule doesn't explain, and so does a fee booked while the rule can't be read; a fill priced past its limit still suspends the fief. Books parts after one whose fee used the reservation up, with the rule read and not, and checks that none of them suspends the fief; settles an order whose rest was cancelled twice and checks that past_fee_rule is told of once.