---
title: A price has a volume or none
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to show whether an approval's instruments have prices, 2026-12-25
  recorded_at: '2026-12-25T09:04:44.369Z'
id: SCEN-views-price-volume
type: scenario
---
Given two prices of one listing, one with a volume, when a script lists them, then that one has its volume as a decimal and the other an empty one.