---
title: Test the fiefs' pages of a reader
status: active
sourceFile: internal/views/ui/fiefreaders_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-297 and D-300 in docs/DESIGN.md, and the coordinator session's brief on who reads a fief, 2026-12-31
  recorded_at: '2026-12-31T20:27:51.644Z'
id: TEST-ui-fief-readers
type: test
---
Opens every page as a viewer with the thesis grant, a demo's visitor without it and a viewer who may see no fief, and puts every word the pages have for a fief into a reader's words.