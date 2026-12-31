---
title: The demo's agent after its history
status: active
sourceFile: cmd/core/demoyear_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief that the demo's agent keeps trading after its played history, 2026-12-31
  recorded_at: '2026-12-31T23:03:31.000Z'
id: TEST-demo-agent-goes-on
type: test
---
The scripted agent's own script goes on over the demo's prices after the played history, for days over two years the demo could be loaded on: 90 days for each, two years for every sixth. No more than five trading days pass without an order, and the fief is active at the end. With a rule that averages 20 days, or a fee of 5 PLN an order, it fails.