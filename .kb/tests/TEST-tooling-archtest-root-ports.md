---
title: The root-ports rule on fixtures and on the repository
status: active
sourceFile: tools/archtest/rules_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the author''s decision on what cmd/core holds'
  recorded_at: '2027-01-01T18:20:25.000Z'
id: TEST-tooling-archtest-root-ports
type: test
---
Over small fixture modules, the rule names each type that answers an app package's port and no other, and a listed break that no longer happens is stale.