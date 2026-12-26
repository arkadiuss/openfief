---
title: Approved fiefs become active, wait, lapse and are told of, over PostgreSQL
status: active
sourceFile: cmd/core/fiefactivation_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212, D-239 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's review findings on the items of an approved fief, 2026-12-26
  recorded_at: '2026-12-26T14:54:49.000Z'
id: TEST-core-fief-activation
type: test
---
An approved fief that becomes active in a round and a proposed one that doesn't, one that waits while no agent may run, one closed after seven days, an approved and an active fief whose agent is installed again, uninstalled, or not known, and a fief that didn't start, before and after it was closed, with trading on and off, and as a core starts that hasn't read the installed plugins.