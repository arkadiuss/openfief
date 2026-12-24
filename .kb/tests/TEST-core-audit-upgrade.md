---
title: An upgrade to the audit chain keeps the outbox's waiting entries, and an old core's writes are refused
status: active
sourceFile: cmd/core/auditupgrade_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The coordinator session's brief for landing the audit chain, 2026-12-23
  recorded_at: '2026-12-23T18:30:29.727Z'
id: TEST-core-audit-upgrade
type: test
---
Under task test:pg, from identity's schema before migration 0018: entries waiting in the outbox (never run, failed, written without the job finished) are each in the log once after the upgrade, with the time of their change, in one chain; an old core's direct change after the upgrade is refused whole, its change through the outbox is made and its entry waits until the new core writes it; and an entry it writes during the migration waits for it and is refused.