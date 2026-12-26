---
title: Approved fiefs become active, wait, lapse and are told of, over PostgreSQL
status: active
sourceFile: cmd/core/fiefactivation_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212, D-239 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-26
  recorded_at: '2026-12-26T07:35:26.000Z'
id: TEST-core-fief-activation
type: test
---
An approved fief that becomes active in a round and a proposed one that doesn't, one that waits while no agent may run, one closed after seven days, an approved and an active fief whose agent is installed again, uninstalled, or not known, and a fief that didn't start, before and after it was closed, with trading on and off.