---
title: The tickets are in PostgreSQL, shared by stores and locked per update
status: active
sourceFile: internal/modelrouter/postgres/asktickets_test.go
verification_scope: integration
origin:
  kind: agent
  ref: D-231 hardening brief from the orchestrator (findings S2 of the reviews of main 0bfeb62), 2026-11-27
  recorded_at: '2026-11-27T07:42:49.061Z'
id: TEST-models-ask-tickets-persisted
type: test
---
Against PostgreSQL (task test:pg): two calls through two stores are both counted and the ticket's session, opinions, expiry and caps are kept; a failing change stores nothing; the tool calls handed out are kept by ID with their names; an unknown ticket is ErrNoAskTicket and one that expired before a newer one was issued is forgotten; twenty updates at once pass exactly the seven model calls a question may make.