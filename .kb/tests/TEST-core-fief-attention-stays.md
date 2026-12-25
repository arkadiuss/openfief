---
title: Agent trading's items stay while what they tell of does
status: active
sourceFile: cmd/core/fiefattention_stays_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-260, D-272 and D-281 in section 4 of docs/DESIGN.md, with the coordinator session's findings of the second review of agent trading's attention items, 2026-12-25
  recorded_at: '2026-12-25T03:16:01.915Z'
id: TEST-core-fief-attention-stays
type: test
---
A comparison whose failing side changes, reports without a reference, a difference that outlives its account's last fief, and a fief whose value isn't known, over PostgreSQL.