---
title: A connector with more to deliver is synced again at once
status: active
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: an EDO0932 lot held the bond account back while CPI arrived four years every six hours; D-104 and D-49 in docs/DESIGN.md'
  recorded_at: '2026-12-29T18:39:37.000Z'
id: SCEN-ingest-catch-up-at-once
type: scenario
---
Given a connector that says it has more to deliver after its first two syncs, when the instance is due, then three syncs run a second apart, each from the watermark of the one before, and the next is due after the usual interval.