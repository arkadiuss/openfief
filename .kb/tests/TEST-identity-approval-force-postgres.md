---
title: An owner who shuts someone out waits for no consumer
status: active
sourceFile: internal/identity/postgres/approvalforce_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T03:51:10.970Z'
id: TEST-identity-approval-force-postgres
type: test
---
On PostgreSQL, with a consumer that hangs in the middle of a use, a taker or a lock: removing a passkey, signing out everywhere and a login go through at once, and what the consumer then tries to commit is refused.