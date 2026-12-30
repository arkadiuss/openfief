---
title: PostgreSQL tests of a manual fief approved and charged by its account's fee rule
status: active
sourceFile: cmd/core/fieffeerule_test.go
verification_scope: integration
origin:
  kind: agent
  ref: D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-27 on fees past the owner's fee rule, as the coordinator session relayed them
  recorded_at: '2026-12-30T13:16:43.987Z'
id: TEST-core-fief-fee-rule
type: test
---
On a real PostgreSQL store, approves a fief on an account without a trading connection: refused with fee_rule while no rule is stored, with fee_rule_currency for a minimum in another currency than the lease, left waiting while the rule can't be read, and taken by a stored rule that charges nothing; a fief on a connected account needs none. Then the owner places an order by hand at a used lease and the import shows its fee: above the rule, a grosz above it, above a rule set to zero, or while the rule can't be read, the fill is booked with the import's fee, the fief stays active past its lease, its next buy is rejected and one fees-past-rule item tells the owner to check the rule; a fee the rule explains opens no item.