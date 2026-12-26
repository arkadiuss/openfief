---
title: What ended is over while the plugins are unknown
status: active
sourceFile: cmd/core/fiefsync_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The security review's findings on the agents' rights, 2026-12-25
  recorded_at: '2026-12-25T17:43:16.113Z'
id: TEST-core-fief-ends-without-plugins
type: test
---
Under task test:pg, over the real stores and an in-memory SpiceDB, with the plugins unread: a fief that ended loses its agent by its job and by the repair, a leased one keeps it, and a new one gets none until the plugins are known.