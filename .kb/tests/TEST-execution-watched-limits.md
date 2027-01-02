---
title: What a watch of the drawdown limits says of what its rounds found
status: active
sourceFile: internal/execution/app/watch_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/dev/code-organization.md, "The composition root", with D-246 and D-272
  recorded_at: '2027-01-02T07:30:52.000Z'
id: TEST-execution-watched-limits
type: test
---
Table tests: which fiefs a watch names unwatched and why, that it says nothing before it has looked at each, that a fief whose checks fail is named after 15 minutes and not before, and that days without a value that follow each other are one gap.