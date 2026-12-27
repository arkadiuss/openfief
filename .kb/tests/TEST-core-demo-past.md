---
title: The demo's past and the trading's loops
status: active
sourceFile: cmd/core/demohistory_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-68 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's request for the demo's seed run, 2026-12-27
  recorded_at: '2026-12-27T05:33:38.000Z'
id: TEST-core-demo-past
type: test
---
The marker before the demo is loaded, as the loader writes it and with a past that is played; the loops while the past is open, complete, unknown and loaded again; and the simulated broker by the clock of a past. An agent whose fief became active and a wake recorded meanwhile, before and after the past is complete.