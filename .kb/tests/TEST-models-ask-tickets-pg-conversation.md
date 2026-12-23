---
title: PostgreSQL keeps the conversation a ticket serves
status: active
sourceFile: internal/modelrouter/postgres/asktickets_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'Ask-door follow-ups brief from the orchestrator (item 1: a ticket not bound to its question), after the alpha.2 reviews, 2026-12-22'
  recorded_at: '2026-12-22T23:13:05.494Z'
id: TEST-models-ask-tickets-pg-conversation
type: test
---
On a disposable PostgreSQL (task test:pg), each step through a new Store: the first call binds the ticket, another question is refused, the next round continues it, and the first call's messages alone are then refused, so the digest and count were stored and read back.