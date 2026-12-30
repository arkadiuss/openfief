---
title: Given an account without a fee rule, when the owner sets one of zeros, then it reads as set
status: active
origin:
  kind: agent
  ref: D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-30 on fees past the owner's fee rule, as the coordinator session relayed them
  recorded_at: '2026-12-30T10:43:18.292Z'
id: SCEN-valuation-fee-rule-unset
type: scenario
---
Given an account whose fee rule the owner never set, when it is read from the store, over the account service or on its page, then no rule is there and the page says that sales are taken to cost nothing; when the owner saves a commission of 0, then the rule is there with zeros, the page says that nothing is charged, and a later save that names no rule keeps it.