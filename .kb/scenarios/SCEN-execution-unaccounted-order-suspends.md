---
title: Given an order without an answer, when the broker has forgotten it, then its fief is suspended in the same step
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T13:39:31.027Z'
id: SCEN-execution-unaccounted-order-suspends
type: scenario
---
Given an order whose placing was never answered, when the broker has forgotten that day by the time the gateway can ask, then the run that finds it marks the order, suspends its fief, has its other orders cancelled and tells the owner once; the order is never placed again and its money stays reserved.