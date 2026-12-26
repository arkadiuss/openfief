---
title: Only a new or changed close queues a revaluation
status: active
sourceFile: internal/valuation/postgres/samepriceagain_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'Coordinator session''s review of 3a9c71b4: revaluations queued for prices that didn''t change, 2026-12-25'
  recorded_at: '2026-12-25T06:04:00.383Z'
id: TEST-valuation-postgres-same-price-again
type: test
---
Records prices as a market-data connector's syncs send them, the last day's again each time, and reads the queue after each.