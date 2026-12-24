---
title: Given an intent awaiting the owner and a quote that moved out of its price band, when they approve it, then it is released with its reservation and the rule is stored
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-23T23:32:29.193Z'
id: SCEN-execution-approval-rechecks-rules
type: scenario
---
Given an intent of 2 units awaiting the owner, when they approve it with the quote out of the price band, then it is released, nothing is reserved and the price band is stored as the rule; with the quote in the band it is routed and the allow is stored; with the rules or the market data unreadable, or with no quote, one six trading days old or no turnover, it keeps waiting and no row of the ledger or the outbox is written, and a second approval routes it once the data is there; and eight approvals at the same moment take effect once. Given an intent left reserved in autotrade, when it is routed with the quote out of the price band, then it is released; with the data missing it stays reserved; past its expiry it is refused. Given intents reserved, awaiting the owner, routed and at the broker in several fiefs, when the waiting ones are listed, then those that are no order are, oldest first.

Amounts and instruments are synthetic.