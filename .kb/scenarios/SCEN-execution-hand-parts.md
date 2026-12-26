---
title: A bank fills an order in two parts
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for orders placed by hand that are filled in parts, 2026-12-26
  recorded_at: '2026-12-26T01:43:43.333Z'
id: SCEN-execution-hand-parts
type: scenario
---
Given an order of ten units marked as placed
When the import brings a purchase of four and one of six from the same day
Then each is a fill of the order at its own price and fee
And nothing stays reserved.