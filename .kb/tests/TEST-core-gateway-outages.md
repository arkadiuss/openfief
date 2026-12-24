---
title: Integration tests of the order gateway against outages and lost answers
status: active
sourceFile: cmd/core/gateway_outage_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T23:34:49.177Z'
id: TEST-core-gateway-outages
type: test
---
A broker that forgets an order, rejects one late, lags in its list, loses events for good, hangs on one account or repeats another order's reference; a database that hangs during a kill; a kill that fails in part, followed by the owner's sale; fills nobody can book; intents that expire while they wait; a difference on both sides of an outage.