---
title: One ticker of a fief fails
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25
  recorded_at: '2026-12-25T21:10:18.472Z'
id: SCEN-plugins-eodhd-later-answers
type: scenario
---
Given a holding and the instruments of a fief, one of which EODHD answers with an error,

When a sync runs,

Then the holding and the others are priced, and the one is counted among the missing prices.