---
title: The evidence of a signed revocation
status: active
sourceFile: internal/identity/webauthn/revocation_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-239 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's revoke, 2026-12-27
  recorded_at: '2026-12-27T08:54:12.523Z'
id: TEST-identity-revocation-evidence
type: test
---
Signs a revocation with the software passkey and verifies the evidence for it and for changed ones.