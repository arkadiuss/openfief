---
title: The demo's history sketched over two years of loading days
status: active
sourceFile: cmd/core/demoyear_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-300 and D-305 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T11:38:34.000Z'
id: TEST-demo-history-sketched
type: test
---
The scripted agent's own script and a simple book play the history over the demo's prices for days over two years. On each, every step has its turn, the agent breaks each rule it can, at least ten orders fill and the fief ends in autotrade.