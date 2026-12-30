---
title: PostgreSQL test of fee rules stored, unset and zero
status: active
sourceFile: internal/valuation/postgres/terms_test.go
verification_scope: integration
origin:
  kind: agent
  ref: D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-27 on fees past the owner's fee rule, as the coordinator session relayed them
  recorded_at: '2026-12-30T13:17:11.953Z'
id: TEST-valuation-pg-fee-rule-set
type: test
---
Reads an account's fee rule from a fresh database as the zero rule and unset, stores a rule with a USD minimum, one without a minimum and one that charges nothing, and reads each back as stored and set, with the revaluations of a save enqueued in its transaction.