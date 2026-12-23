---
title: Integration tests of voided approvals over PostgreSQL
status: active
sourceFile: cmd/core/budgetledger_voided_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T22:05:13.371Z'
id: TEST-core-voided-approvals
type: test
---
Kills at the global, the sleeve's and the agent's scope with two agents' fiefs in two sleeves, and checks that every waiting intent in the scope is released and every fief approved and not yet active is proposed again, with none outside it touched; that such a fief needs a new approval; that a kill is one transaction, seen from another connection and cut off; that a corrupt approved fief holds up none; and that overlapping kills at once never deadlock. Voids the approvals of a removed passkey, in its removal's transaction, and upgrades a database that has a fief in each state.