---
title: When an intent without an end is too late
status: active
sourceFile: cmd/core/fiefclose_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the end of an agent's order without an end date, 2026-12-26
  recorded_at: '2026-12-26T02:08:54.022Z'
id: TEST-core-intent-close
type: test
---
On PostgreSQL: a routed order that waited through an outage, the end stored with an intent in every mode, and an intent whose session's close isn't known.