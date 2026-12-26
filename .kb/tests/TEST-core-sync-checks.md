---
title: The sync checks go by the installed plugins
status: active
sourceFile: cmd/core/syncchecks_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's review of the missing-prices items, 2026-12-25
  recorded_at: '2026-12-25T13:07:41.607Z'
id: TEST-core-sync-checks
type: test
---
Runs both checks over the syncs of an installed and an uninstalled instance, before the installed plugins are known, and outside a cluster.