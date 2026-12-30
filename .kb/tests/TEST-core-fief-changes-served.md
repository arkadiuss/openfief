---
title: Whether a core serves the changes of a fief
status: active
sourceFile: cmd/core/fiefchangesserved_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-239, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T10:54:43.794Z'
id: TEST-core-fief-changes-served
type: test
---
Starts a core with trading off and one with it on, and asks each whether it proposes a fief, clears a kill and kills.