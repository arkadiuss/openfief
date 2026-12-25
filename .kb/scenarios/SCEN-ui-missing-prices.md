---
title: Given a used-up quota, when the owner opens the plugins page, then the connector's row says why prices are missing
status: active
origin:
  kind: agent
  ref: Coordinator session's approved plan for missing prices, 2026-12-25
  recorded_at: '2026-12-25T06:06:57.695Z'
id: SCEN-ui-missing-prices
type: scenario
---
Given a market-data connector whose last sync completed without prices, when the owner opens the plugins page or asks about its syncs, then both say that the last sync brought no prices, when the last one that did ended, why prices are missing and that a larger plan raises the limit, and neither says that the sync is working.

Instruments and prices are synthetic.