---
title: Integration tests of what the owner's pages read of the fiefs
status: active
sourceFile: cmd/core/fiefpages_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-24T19:42:22.523Z'
id: TEST-core-fief-pages
type: test
---
Opens fiefs in PostgreSQL, trades, breaches, kills and damages rows, then reads the list, a fief, its orders and its history through the ports, page by page.