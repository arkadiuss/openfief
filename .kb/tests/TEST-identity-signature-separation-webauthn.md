---
title: No signature passes as another at the assertion check
status: active
sourceFile: internal/identity/webauthn/signature_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-24T00:06:23.990Z'
id: TEST-identity-signature-separation-webauthn
type: test
---
The same passkey signs an approval, a new passkey and a link with one nonce, in one session, on one host: each signature is taken for its own thing alone, by the check of approvals and by the check of enrollments.