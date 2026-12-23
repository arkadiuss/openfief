---
title: Given an order whose answer was lost, when the gateway goes on, then the broker has one order
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23
  recorded_at: '2026-12-23T21:13:15.084Z'
id: SCEN-execution-order-placed-once
type: scenario
---
Given a routed intent, when the broker's answer, or the request, is lost, or the process ends right after the call, and two replicas go on at once, then the broker has exactly one order for it and the ledger has that order.