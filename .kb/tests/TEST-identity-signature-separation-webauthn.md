---
title: No signature passes as another at the assertion check
status: active
sourceFile: internal/identity/webauthn/signature_test.go
verification_scope: unit
origin:
  kind: agent
  ref: The review of alpha.4 found no test that fails without the check that the user was there
  recorded_at: '2027-01-01T20:07:29.000Z'
id: TEST-identity-signature-separation-webauthn
type: test
---
The same passkey signs an approval, a new passkey and a link with one nonce, in one session, on one host: each signature is taken for its own thing alone, by the check of approvals and by the check of enrollments. None is taken from an authenticator that doesn't say the user was there.