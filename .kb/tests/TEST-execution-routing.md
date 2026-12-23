---
title: Tests of the second check of the rules when the owner approves an intent
status: active
sourceFile: internal/execution/routing_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Proposals P-82 and P-85 in docs/proposals/control-plane.md (commit e175d54f), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T17:24:41.532Z'
id: TEST-execution-routing
type: test
---
Approves a waiting buy and a waiting sale with nothing moved, with the quote, the agent's intents and another reservation changed and with state missing, and checks the state, the route, both decisions and the reservation; refuses an evaluation that can't be made; and checks that autotrade and manual intents have no second decision.