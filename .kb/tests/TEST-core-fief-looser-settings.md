---
title: The owner approves looser settings on PostgreSQL
status: active
sourceFile: cmd/core/fiefsettingsapproval_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-244 and D-265 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-27T09:26:59.415Z'
id: TEST-core-fief-looser-settings
type: test
---
Asks for looser settings and approves them with a software passkey, asks for settings that need no approval or break a rule, and lets the fief fall and its lease grow between the request and the approval.