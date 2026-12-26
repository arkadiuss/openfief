---
title: The passkey of a used approval is held
status: active
sourceFile: internal/identity/postgres/approvalsigner_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the voided approvals, 2026-12-25
  recorded_at: '2026-12-25T10:28:13.645Z'
id: TEST-identity-approval-signer
type: test
---
On PostgreSQL: a removal waits while the passkey of a used approval is held, and none is held for an approval not used, unknown, or signed with one that is gone.