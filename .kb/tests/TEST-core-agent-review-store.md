---
title: Reviews are kept, one per wake, and never changed
status: active
sourceFile: cmd/core/wakes_review_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T17:07:27.000Z'
id: TEST-core-agent-review-store
type: test
---
On a disposable PostgreSQL: a review is read back as stored, a second one of a wake is refused, UPDATE, DELETE and TRUNCATE are refused, the wake says whether it has one, the latest is that of the install alone, and forgetting the wake leaves it.