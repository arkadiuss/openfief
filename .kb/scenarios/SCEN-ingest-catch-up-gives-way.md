---
title: A connector that is catching up lets another one sync
status: active
origin:
  kind: agent
  ref: The review of 2026-12-29 of the change for the author's first real deployment; D-94, D-49 and D-189 in docs/DESIGN.md
  recorded_at: '2026-12-29T23:50:46.000Z'
id: SCEN-ingest-catch-up-gives-way
type: scenario
---
Given one sync worker and an instance that is catching up, when another instance becomes due, then the row ends after the running sync, the other instance syncs at the next tick, and the first goes on after it from its watermark.