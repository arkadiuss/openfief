---
title: The owner's changes of a fief on PostgreSQL
status: active
sourceFile: cmd/core/fiefchanges_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-239, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T10:54:41.032Z'
id: TEST-core-fief-changes
type: test
---
Proposes, changes, re-approves, closes and revokes fiefs through the service's port with a software passkey, and puts a core together without the kills.