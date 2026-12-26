---
title: A day's syncs miss only what the owner doesn't hold
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the missing-prices items, 2026-12-25
  recorded_at: '2026-12-25T17:15:34.764Z'
id: SCEN-ingest-secondary-missing-prices
type: scenario
---
Given a sync that missed three secondary instruments, the status says that nothing held is missing. When a later sync of the day misses a holding too, then the status no longer says so, until a day of syncs passed without one.