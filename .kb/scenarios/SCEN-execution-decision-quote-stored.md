---
title: Given an intent sent on one quote and approved on another, when it is read back, then each decision has its own quote
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T21:20:36.004Z'
id: SCEN-execution-decision-quote-stored
type: scenario
---
Given an intent sent on a last close of 100.50 PLN one trading day old and approved during a session on a last close of 101 PLN two days old, when it is read back, then each decision has its own quote; one the lease refuses keeps the quote its band passed, one sent on a price six days old keeps that price, and one sent with no quote keeps none; and a row with only part of a quote is refused.

Amounts and instruments are synthetic.