---
title: A fief is activated only while the passkey behind it works
status: active
sourceFile: cmd/core/fiefsigner_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the voided approvals, 2026-12-25
  recorded_at: '2026-12-25T10:28:09.115Z'
id: TEST-core-fief-signer
type: test
---
On PostgreSQL, with real passkey ceremonies over a virtual authenticator: a removal and an activation held at their ends in both orders, a voiding that fails for a while, a disabled passkey, an approval nobody signed, and signing out everywhere.