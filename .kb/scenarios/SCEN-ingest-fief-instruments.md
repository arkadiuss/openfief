---
title: A fief's instrument is priced before its first order
status: active
origin:
  kind: agent
  ref: D-93 and D-123 in the longer texts that the coordinator session reports as approved, 2026-12-25
  recorded_at: '2026-12-25T19:31:09.078Z'
id: SCEN-ingest-fief-instruments
type: scenario
---
Given an approved fief whose list has an instrument the owner doesn't hold,

When a market-data connector that may be told what fiefs may trade syncs,

Then the request has the instrument, marked as a fief's, until the fief is closed or revoked; a connector that may not be told gets no word of it.