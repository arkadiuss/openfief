---
title: A context takes back what a used approval did
status: active
sourceFile: internal/identity/app/approvalvoiding_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief to have the removal of a passkey void the approvals of fiefs, 2026-12-25
  recorded_at: '2026-12-25T01:27:21.753Z'
id: TEST-identity-approval-voiding-app
type: test
---
Over the in-memory store: a passkey that signed used approvals of two kinds is removed while the context that asked can't take them back, and that context is asked again later.