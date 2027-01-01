---
title: The root-amounts rule on fixtures and on the repository
status: active
sourceFile: tools/archtest/rules_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the author''s decision on what cmd/core holds'
  recorded_at: '2027-01-01T18:20:25.000Z'
id: TEST-tooling-archtest-root-amounts
type: test
---
Over small fixture modules, the rule names each function that computes with or compares an amount and none that only reads one, and a listed break that no longer happens is stale.