---
title: The service of the owner's fief changes
status: active
sourceFile: internal/views/connectapi/fiefchanges_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-239, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T10:54:51.481Z'
id: TEST-views-fief-changes
type: test
---
Calls every method as the owner, a viewer and nobody over a fake core, with values that are none and refusals of every kind.