---
title: Agent trading's items stay while what they tell of does
status: active
sourceFile: cmd/core/fiefattention_stays_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-245, D-247 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a core that starts with trading off while orders are open, 2026-12-26
  recorded_at: '2026-12-26T02:35:05.000Z'
id: TEST-core-fief-attention-stays
type: test
---
A comparison whose failing side changes, reports without a reference, a difference that outlives its account's last fief, a fief whose value isn't known, and an order at an account the core has no connection to, over PostgreSQL.