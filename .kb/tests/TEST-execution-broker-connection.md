---
title: Tests of the simulated broker connection and its faults
status: active
sourceFile: internal/execution/brokertest/connection_test.go
verification_scope: unit
origin:
  kind: agent
  ref: The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T23:28:39.349Z'
id: TEST-execution-broker-connection
type: test
---
An order's life as events; a reference taken twice; a lost answer, a lost and a delayed request; events held, reversed and repeated; an over-reported cancel; calls while disconnected, over time and on another account; figures that lag. A late rejection; a list of orders that lags and one that forgets; events lost for good or failing alone; calls that hang, on one account of two.