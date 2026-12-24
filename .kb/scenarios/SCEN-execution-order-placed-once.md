---
title: Given an order whose answer was lost, when the gateway goes on, then the broker has one order
status: active
origin:
  kind: agent
  ref: The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T23:34:51.138Z'
id: SCEN-execution-order-placed-once
type: scenario
---
Given a routed intent, when the broker's answer, or the request, is lost, or the process ends right after the call, and two replicas go on at once, then the broker has exactly one order for it and the ledger has that order. When the broker rejects the first attempt late, that ends no later one. When the broker may have forgotten the order, no other is placed and the intent keeps its reservation.