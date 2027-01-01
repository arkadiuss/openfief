---
title: The demo's history played through the core over PostgreSQL
status: active
sourceFile: cmd/core/playedyear_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on walking the demo's own path, 2026-12-31
  recorded_at: '2026-12-31T19:40:57.000Z'
id: TEST-demo-history-played
type: test
---
The run plays two loading days' years in a loaded demo's database. The fief's value at each day's end is the sketch's, the fief ends active in autotrade, no passkey, session or open Inbox item is left, the audit log names the owner for each narrowed drawdown limit and its chain verifies, the demo's marker says that the history is complete, the agents' account waits to be valued again from the agent's first trade, and a second run does nothing. The run refuses a database that isn't a demo's, one that an earlier run left halfway, and an agent that isn't installed, doesn't run or isn't the scripted one.