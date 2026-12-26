---
title: An intent expires while it waits for the owner
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the trading audit, 2026-12-25
  recorded_at: '2026-12-26T01:25:07.748Z'
id: SCEN-core-trading-audit-expiry-cause
type: scenario
---
Given an intent that waits for the owner
When its fief's scope ends and the intent is released
Then its entry has the cause expire.