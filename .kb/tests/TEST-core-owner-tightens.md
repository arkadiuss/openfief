---
title: The audit entry of the owner's tightening
status: active
sourceFile: cmd/core/ownertightening_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-239, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T10:54:48.687Z'
id: TEST-core-owner-tightens
type: test
---
Lowers a mode and tightens rules and settings on PostgreSQL and reads the entries in the audit log.