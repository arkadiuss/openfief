---
title: A proposed fief and its request on PostgreSQL
status: active
sourceFile: cmd/core/fiefproposing_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-239, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T10:54:46.266Z'
id: TEST-core-fief-proposing
type: test
---
Proposes fiefs that a rule refuses and one that fits, sends one twice, and takes one approval back.