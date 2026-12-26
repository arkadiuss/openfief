---
title: What fiefs may trade over their life
status: active
sourceFile: cmd/core/fieftradable_test.go
verification_scope: integration
origin:
  kind: agent
  ref: D-93 and D-123 in the longer texts that the coordinator session reports as approved, 2026-12-25
  recorded_at: '2026-12-25T19:31:07.520Z'
id: TEST-core-fief-tradable
type: test
---
Follows fiefs on PostgreSQL from proposed to closed and revoked, with a changed, a tightened and a voided list, and reads a fief's page with a priced and an unpriced instrument.