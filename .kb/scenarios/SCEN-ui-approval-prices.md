---
title: An instrument of a request has no price
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to show whether an approval's instruments have prices, 2026-12-25
  recorded_at: '2026-12-25T09:04:40.801Z'
id: SCEN-ui-approval-prices
type: scenario
---
Given an open request that names two instruments, one without a stored price, when the owner opens it, then the page gives the days of the first one's close and volume, warns that the second has none, and still offers the approval.