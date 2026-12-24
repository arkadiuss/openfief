---
title: core audit verify finds one chain after changes at once on two replicas, and names damage
status: active
sourceFile: cmd/core/auditverify_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-250, second sentence, docs/DESIGN.md, with the coordinator session's brief for the audit chain, 2026-12-23
  recorded_at: '2026-12-23T16:06:23.929Z'
id: TEST-core-audit-verify
type: test
---
Under task test:pg: changes through the outbox with the workers of two replicas and direct writes, all at once, leave a log the command calls intact, with its head; a log with its newest entry cut off is damaged only against the kept head; and a changed entry is named with the kind of damage.