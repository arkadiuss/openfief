---
title: A passkey is removed after it approved a fief
status: active
sourceFile: cmd/core/fiefvoiding_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief to have the removal of a passkey void the approvals of fiefs, 2026-12-25
  recorded_at: '2026-12-25T01:27:18.944Z'
id: TEST-core-fief-voiding
type: test
---
On PostgreSQL, with real passkey ceremonies over a virtual authenticator: the passkey that approved a new fief is removed while the fief is approved, active, approved again by another passkey, or can't be read.