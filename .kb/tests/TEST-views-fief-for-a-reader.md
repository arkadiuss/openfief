---
title: Test which of a fief's fields a reader gets
status: active
sourceFile: internal/views/fiefreader_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-297 and D-300 in docs/DESIGN.md, and the coordinator session's brief on who reads a fief, 2026-12-31
  recorded_at: '2026-12-31T20:27:50.381Z'
id: TEST-views-fief-for-a-reader
type: test
---
Goes through every field of a fief, so a new one fails until it is given to readers or named as the owner's, and checks the kills, the names of orders, the voided approvals and the versions of a thesis.