---
title: Counting lines and branching functions
status: active
sourceFile: tools/corecount/count_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the author''s decision on what cmd/core holds'
  recorded_at: '2027-01-01T19:22:14.000Z'
id: TEST-tooling-core-count
type: test
---
Over files in memory, the counter counts the lines of non-test Go files and the functions with three or more branches or loops, not counting checks of an error against nil.