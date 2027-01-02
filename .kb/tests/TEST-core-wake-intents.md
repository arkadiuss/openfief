---
title: The intents of a wake are read and counted
status: active
sourceFile: cmd/core/fiefwakeorders_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298, with the coordinator session's brief on reading the agent's reviews, 2027-01-01
  recorded_at: '2027-01-02T00:39:55.000Z'
id: TEST-core-wake-intents
type: test
---
On a disposable PostgreSQL: a fief's agent sends intents in two wakes; those of a wake are named, those of several counted in one query as allowed, denied or unreadable, and the denies, ends and fills of a span of time are named, of no other fief.