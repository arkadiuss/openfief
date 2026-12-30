---
title: The store keeps whether a change's data was still loading
status: active
sourceFile: internal/attention/postgres/store_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: the Inbox said that market data stopped arriving while the treasury-bonds instance was still catching up; D-94 and D-130 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:18:15.000Z'
id: TEST-attention-postgres-loading
type: test
---
Stores a loading and a changed item in PostgreSQL and reads its history back.