---
title: An order is approved
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to join the approvals to the fiefs, 2026-12-25
  recorded_at: '2026-12-25T15:19:23.899Z'
id: SCEN-execution-order-approval-taken
type: scenario
---
Given a request to approve an order, when the owner approves it, then the rules and prices are read with nothing locked and the order is routed; and when the prices don't come in time, then the request waits.