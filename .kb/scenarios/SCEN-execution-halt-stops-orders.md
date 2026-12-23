---
title: Given a call to place an order under way, when its fief is killed, then the order is cancelled
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23
  recorded_at: '2026-12-23T21:13:20.208Z'
id: SCEN-execution-halt-stops-orders
type: scenario
---
Given a routed intent, when its fief is killed or revoked before the attempt, then no order is placed and the intent is released; when that happens during the call, then the order is cancelled; and when the call's answer was lost, then the order is cancelled once it turns up, or the intent released once it can't.