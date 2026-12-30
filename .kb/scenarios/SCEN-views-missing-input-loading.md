---
title: The status says that a reading is on its way
status: active
origin:
  kind: agent
  ref: 'The author''s answer of 2026-12-29 about the first real deployment: data that wasn''t ready yet should be shown as such; D-36 and D-94 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:31:59.000Z'
id: SCEN-views-missing-input-loading
type: scenario
---
Given an account that waits for the CPI of July 2023, when the CPI's source is still catching up, then the account's status says that this input is loading, and says so no longer once the source has caught up.