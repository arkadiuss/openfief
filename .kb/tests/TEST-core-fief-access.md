---
title: Test that only the owner reaches the FiefService
status: active
sourceFile: cmd/core/fiefaccess_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-24T19:42:22.738Z'
id: TEST-core-fief-access
type: test
---
Calls every method through the real core as the owner, a viewer, a demo session, a script token, a wrong caller and nobody, and looks for a fief among the read API's methods.