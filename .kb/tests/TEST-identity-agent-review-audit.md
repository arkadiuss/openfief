---
title: The entry of a review names records alone
status: active
sourceFile: cmd/core/agentreviews_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T17:28:07.000Z'
id: TEST-identity-agent-review-audit
type: test
---
On a disposable PostgreSQL, writing a review queues exactly one review_written entry of the agent, naming the fief, agent, thesis, thesis version and wake, and no text.