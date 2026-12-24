---
title: A WebAuthn signature approves its own request only, and verifies again from the record alone
status: active
sourceFile: internal/identity/webauthn/approval_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:32:31.795Z'
id: TEST-identity-approval-webauthn
type: test
---
Over go-webauthn and a software authenticator: the options ask for the owner's passkeys on the host and for user verification; an assertion for another request, content, nonce, origin or host, without user verification, from a cross-origin page, by a stranger's passkey or made for a login is refused; and the kept evidence verifies as a pure function, and not once any part of it or of the request is changed.