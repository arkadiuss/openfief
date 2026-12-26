---
title: The order gateway in a core that serves, over PostgreSQL
status: active
sourceFile: cmd/core/tradingloop_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-36, D-211, D-245 and D-248 in section 4 of docs/DESIGN.md, with the coordinator session's brief on running the order gateway, 2026-12-26
  recorded_at: '2026-12-26T02:49:16.000Z'
id: TEST-core-trading-loops
type: test
---
A core that serves compares the demo's account with the simulated broker, a gateway that stops with its core, a core started with trading off while an order is open, and a failure each second for ten minutes.