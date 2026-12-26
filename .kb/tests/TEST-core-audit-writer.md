---
title: The audit log is written in order, and catches up at once
status: active
sourceFile: cmd/core/auditwriter_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the audit log's writer, after a review of the agents' trading in the audit log, 2026-12-25
  recorded_at: '2026-12-25T14:27:36.799Z'
id: TEST-core-audit-writer
type: test
---
On PostgreSQL with River's own workers: after an outage in which every job failed at least twice the log catches up within seconds and in order, and trading can be rebuilt from it; the entry of a core that died is written by the next; hundreds of entries are written in one go; none overtakes one that fails; one that the log refuses waits and holds up no other; two changes of one record are in their order, and two that share none are told apart by their jobs.