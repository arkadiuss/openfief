---
title: Catching up ends without progress and after ten syncs
status: active
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: an EDO0932 lot held the bond account back while CPI arrived four years every six hours; D-104 and D-49 in docs/DESIGN.md'
  recorded_at: '2026-12-29T18:39:37.000Z'
id: SCEN-ingest-catch-up-ends
type: scenario
---
Given a connector that always says it has more, when a sync leaves the watermark where it was, or ten syncs have run in a row, then no other sync follows at once and the instance waits for the usual interval.