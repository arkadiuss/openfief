---
title: The pages say that data is still loading
status: active
origin:
  kind: agent
  ref: 'The author''s answer of 2026-12-29 about the first real deployment: data that wasn''t ready yet should be shown as such; D-36 and D-94 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:31:59.000Z'
id: SCEN-ui-data-still-loading
type: scenario
---
Given a fresh install whose pl-treasury-bonds instance is still loading CPI, when the owner opens the account and the Inbox, then the account says that inflation data is still loading and through which day it is valued for now, and the Inbox item is titled that market data is still loading.