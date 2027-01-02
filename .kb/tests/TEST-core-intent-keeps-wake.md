---
title: An intent keeps the wake it was sent in
status: active
sourceFile: cmd/core/agentreviews_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T20:48:20.000Z'
id: TEST-core-intent-keeps-wake
type: test
---
On a disposable PostgreSQL and over the served contract: an intent stores the wake it was sent in, which has the review, and the same intent sent again in a later wake keeps the first one.