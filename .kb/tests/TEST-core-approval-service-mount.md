---
title: The core's approval service with and without a kind
status: active
sourceFile: cmd/core/approvals_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the approvals page, 2026-12-24
  recorded_at: '2026-12-24T11:50:03.237Z'
id: TEST-core-approval-service-mount
type: test
---
A core without a kind of approval answers the UI that it has no such service; one with a kind answers the built-in UI alone.