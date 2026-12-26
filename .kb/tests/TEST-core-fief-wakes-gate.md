---
title: The wakes are told whether an active fief is its agent's
status: active
sourceFile: cmd/core/fiefwakes_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on a fief that isn't its agent's, 2026-12-26
  recorded_at: '2026-12-26T14:32:16.000Z'
id: TEST-core-fief-wakes-gate
type: test
---
An active fief before and after SpiceDB lets its agent act, with its agent gone or replaced, and while either can't be asked, which alone is an error; and a suspended one that is told of all the same.