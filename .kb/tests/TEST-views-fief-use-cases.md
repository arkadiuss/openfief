---
title: Tests of the fiefs' use cases over in-memory ports
status: active
sourceFile: internal/views/app/fiefview/fiefview_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-24T19:42:22.853Z'
id: TEST-views-fief-use-cases
type: test
---
Asks every use case without a session and with someone else's, counting that nothing is read, and walks the three lists two rows at a time to their end.