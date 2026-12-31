---
title: Test who reads the fiefs through the real core
status: active
sourceFile: cmd/core/fiefaccess_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-297 and D-300 in docs/DESIGN.md, and the coordinator session's brief on who reads a fief, 2026-12-31
  recorded_at: '2026-12-31T20:27:47.699Z'
id: TEST-core-fief-access
type: test
---
Calls every method through the real core, over PostgreSQL, as the owner, a viewer, a demo's visitor, a script token, a wrong caller and nobody, with and without the thesis grant and after a grant ended, reads every page of the fiefs and the orders, has the grants unreadable, and looks for a fief among the read API's methods.