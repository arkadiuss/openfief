---
title: An acknowledged item about watched instruments hides no holding
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the missing-prices items, 2026-12-25
  recorded_at: '2026-12-25T17:16:27.441Z'
id: SCEN-attention-secondary-missing-prices
type: scenario
---
Given an acknowledged item about a used-up quota that kept no price of a holding,

When a later sync misses a holding for the same reason,

Then an item of its own is raised for it and the acknowledged one clears.