---
title: A load that broke off
status: active
origin:
  kind: agent
  ref: Author decisions D-161, D-209 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's review of the demo's reseed, 2026-12-30
  recorded_at: '2026-12-30T17:26:41.000Z'
id: SCEN-demo-broken-load
type: scenario
---
Given a demo whose load ended before the dataset was in, when the loader runs again on that or a later day, then it empties the demo and loads all of it. Given a demo whose marker is from before that was recorded, then the loader leaves it alone.