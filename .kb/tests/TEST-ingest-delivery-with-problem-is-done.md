---
title: A sync whose delivery misses prices is done until the usual interval
status: active
sourceFile: internal/ingest/app/scheduler_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief on EODHD's used-up quota, 2026-12-25
  recorded_at: '2026-12-25T04:25:56.768Z'
id: TEST-ingest-delivery-with-problem-is-done
type: test
---
Runs the scheduler over a connector that delivers a price and says that others are missing.