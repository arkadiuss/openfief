---
title: Table tests of a fief's policy made of its rule set
status: active
sourceFile: internal/execution/scope_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-240, D-242, D-248 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24
  recorded_at: '2026-12-24T15:47:09.503Z'
id: TEST-execution-scope
type: test
---
Sets each parameter just past an intent every rule allows and checks which rule denies, removes and breaks the parameters of each rule, and checks the version a policy names.