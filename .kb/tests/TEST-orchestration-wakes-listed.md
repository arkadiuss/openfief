---
title: A fief's wakes are listed, forgotten ones with a review included
status: active
sourceFile: cmd/core/wakes_listed_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298, with the coordinator session's brief on reading the agent's reviews, 2027-01-01
  recorded_at: '2027-01-01T21:56:04.000Z'
id: TEST-orchestration-wakes-listed
type: test
---
On a disposable PostgreSQL: a fief's wakes come newest first a page at a time, another fief's are none of them, those forgotten that left a review of either install stay under their names, and the review before a wake is found whichever install wrote it.