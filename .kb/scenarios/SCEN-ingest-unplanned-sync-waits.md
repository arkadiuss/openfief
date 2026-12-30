---
title: A connector whose syncs can't be planned doesn't hold back the others
status: active
origin:
  kind: agent
  ref: The review of 2026-12-30 of the change for the author's first real deployment; D-49, D-94 and D-189 in docs/DESIGN.md
  recorded_at: '2026-12-30T01:11:38.000Z'
id: SCEN-ingest-unplanned-sync-waits
type: scenario
---
Given one sync worker, an instance whose accounts can't be read and a second instance, when the scheduler ticks every minute for 13 hours, then the second syncs whenever it is due, and the first syncs once its accounts can be read.