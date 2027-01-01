---
title: An agent writes a review and reads it at its next wake
status: active
sourceFile: cmd/core/agentreviews_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T17:28:07.000Z'
id: TEST-core-agent-review-written
type: test
---
On a disposable PostgreSQL and over the served contract: a review is written once per wake, the same again succeeds, another one already exists; reviews over a limit, another agent's and one after the wake are refused; the next wake is handed it, another install isn't; the audit entry names fief, wake and thesis version and no text, and no log line has a word of it.