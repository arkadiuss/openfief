---
title: Handler tests of the FiefService
status: active
sourceFile: internal/views/connectapi/fiefs_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-24T19:42:22.913Z'
id: TEST-views-fief-service
type: test
---
Serves fiefs of which one can't be read and one can't be put in percent, and fails with errors that quote an amount, which neither the answer nor the log may repeat.