---
title: The count of jobs that don't get through reads only the unfinished jobs of one kind
status: active
sourceFile: internal/valuation/postgres/changed_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the audit log's writer, after a review of the agents' trading in the audit log, 2026-12-25
  recorded_at: '2026-12-25T14:27:38.374Z'
id: TEST-valuation-postgres-jobs-failed
type: test
---
Under task test:pg: the count of the jobs of a kind that failed at least some attempts, or have waited for some time by the database's clock, and still wait. Jobs that failed fewer, jobs of another kind and finished ones aren't among them.