---
title: Reading the usage
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25
  recorded_at: '2026-12-25T21:10:20.216Z'
id: SCEN-valuation-eodhd-usage
type: scenario
---
Given an answer of EODHD's usage endpoint,

When it is about today and its numbers make sense,

Then the use and the limit are read, and otherwise there is no usage and the error says nothing of the account or the key.