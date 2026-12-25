---
title: Given the order gateway over the simulated broker, when it places, loses answers and kills, then the broker has one order for each intent and both sides agree
status: active
origin:
  kind: agent
  ref: Author decisions D-55, D-68, D-233, D-234 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the product's simulated broker, 2026-12-24
  recorded_at: '2026-12-24T16:21:30.495Z'
id: SCEN-execution-simulated-broker-connection
type: scenario
---
Given a fief that trades by itself, when an order waits, the core restarts and the price falls to its limit, then the fill is booked at the day's price and the order is reconciled. Given an answer or a request that is lost, then the broker has one order in the end. Given a kill, then the order is cancelled even when the first cancel is lost. Given an order the account can't cover, then it is rejected and none is found. Given a trade placed directly, then its fill has no reference and the gateway books it outside any fief.

Amounts and instruments are synthetic.