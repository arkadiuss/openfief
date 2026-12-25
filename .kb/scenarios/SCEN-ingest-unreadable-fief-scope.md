---
title: A fief's rule set can't be read
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25
  recorded_at: '2026-12-25T21:10:22.221Z'
id: SCEN-ingest-unreadable-fief-scope
type: scenario
---
Given a market-data connector that may be told what fiefs may trade, and a rule set that can't be read,

When it syncs,

Then it is asked for what the owner holds and targets, and the log says so without an ISIN.