---
title: The gap item of a source that catches up says so
status: active
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: the Inbox said that market data stopped arriving while the treasury-bonds instance was still catching up; D-94 and D-130 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:18:15.000Z'
id: SCEN-valuation-gap-item-says-loading
type: scenario
---
Given a series a holding needs whose source's latest value is older than the threshold, when the source is still catching up on its history, then the revaluation raises the market-data-gap item saying that the data is still loading, without a date; when the source no longer is and the gap remains, the same item changes to the gap.