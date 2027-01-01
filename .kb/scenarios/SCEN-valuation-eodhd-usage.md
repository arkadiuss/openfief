---
title: Reading the usage
status: active
origin:
  kind: agent
  ref: The review of alpha.4 on EODHD usage answers refused before a day's first request
  recorded_at: '2027-01-01T19:52:01.000Z'
id: SCEN-valuation-eodhd-usage
type: scenario
---
Given an answer of EODHD's usage endpoint,

When it is about today and its numbers make sense, or names no day yet or an earlier one and a positive limit,

Then the use, which is none for no day or an earlier one, and the limit are read, and otherwise there is no usage and the error says nothing of the account or the key.