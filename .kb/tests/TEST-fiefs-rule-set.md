---
title: Table tests of the rule set and its changes
status: active
sourceFile: internal/fiefs/ruleset_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-240, D-242, D-243, D-244, D-265, D-270, D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24
  recorded_at: '2026-12-24T15:47:07.895Z'
id: TEST-fiefs-rule-set
type: test
---
Leaves out or breaks each parameter in turn, pins the canonical text, changes each parameter both ways and checks what is loosened and tightened, and changes an active, a suspended and a proposed fief's rule set with and without an approval.