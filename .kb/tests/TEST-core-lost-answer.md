---
title: An intent whose commit's answer is lost
status: active
sourceFile: cmd/core/lostanswer_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-240 and D-242 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's fixes after the review of the agent's service, 2026-12-27
  recorded_at: '2026-12-27T08:35:12.000Z'
id: TEST-core-lost-answer
type: test
---
Over PostgreSQL and through the contract's client: a connection that breaks once the server has answered the commit of an intent, the same intent sent again, and the orders that come of it; and a time that is up, a lost connection, a busy fief and a check that can't be made, each with what the agent is told.