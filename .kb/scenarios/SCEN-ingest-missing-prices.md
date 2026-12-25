---
title: Given a sync that got no new prices of some instruments, when its batch completes, then the instance's status says why and of how many
status: active
origin:
  kind: agent
  ref: Coordinator session's approved plan for missing prices, 2026-12-25
  recorded_at: '2026-12-25T06:06:32.815Z'
id: SCEN-ingest-missing-prices
type: scenario
---
Given a market-data connector whose source refuses one of the day's syncs, when that sync completes without prices, then the instance's status names the reason with its count for the next 24 hours of syncs, and when the last sync that brought prices ended. Given a connector or a core from before the field, when they sync with a newer one, then the sync completes as before. Given a reason this core doesn't know, when a connector sends it, then it counts as another reason.

Instruments and prices are synthetic.