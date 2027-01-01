---
title: Pages that change a fief once it changed or lacks something
status: active
sourceFile: internal/views/ui/fiefstale_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-236, D-241, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on the review of the fief pages, 2026-12-30
  recorded_at: '2026-12-30T16:53:34.531Z'
id: TEST-ui-fief-stale
type: test
---
Sends rules and settings of an old page, approves again a fief whose exit-fee reserve is short, and opens a fief whose account lost its trading connection, over a fake core.