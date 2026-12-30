---
title: Which connector instances count as catching up
status: active
sourceFile: internal/ingest/postgres/catchingup_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: the Inbox said that market data stopped arriving while the treasury-bonds instance was still catching up; D-94 and D-130 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:18:15.000Z'
id: TEST-ingest-postgres-catching-up
type: test
---
Drives one instance's sync state in PostgreSQL through its first sync, a sync that left more, failures and a sync that left nothing, with fixed times.