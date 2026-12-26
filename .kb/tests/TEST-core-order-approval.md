---
title: The owner approves an order
status: active
sourceFile: cmd/core/orderapproval_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief to join the approvals to the fiefs, 2026-12-25
  recorded_at: '2026-12-25T15:19:10.067Z'
id: TEST-core-order-approval
type: test
---
On PostgreSQL, with real passkey ceremonies over a virtual authenticator and a simulated broker: an order is asked for once, approved, denied, left unanswered, denied by a rule or not checkable, and its passkey is removed before, while and after it is sent.