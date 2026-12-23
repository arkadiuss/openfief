---
title: The core logs the audit chain's head once a day, one line for two replicas
status: active
sourceFile: cmd/core/audithead_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Proposal P-83 in docs/proposals/ (commit 1801253c, not decided), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T16:30:08.471Z'
id: TEST-core-audit-head
type: test
---
The worker's line: the head as --expect-head takes it, a word for an empty log, no line but an error when the log can't be read. Under task test:pg: two replicas' River clients leave one line, with the head the log has; the same UTC day takes no second job, and the next day takes one.