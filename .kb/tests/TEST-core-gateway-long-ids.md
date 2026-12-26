---
title: Long IDs of a broker stay apart
status: active
sourceFile: cmd/core/gateway_longids_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway's settings and the bounds on what an agent and a broker name, 2026-12-25
  recorded_at: '2026-12-25T14:13:21.215Z'
id: TEST-core-gateway-long-ids
type: test
---
On PostgreSQL and the simulated broker whose IDs have 66,000 letters and differ at their end alone: orders, fills, a direct trade and a cancel are booked, no comparison finds a difference, and no two IDs become one.