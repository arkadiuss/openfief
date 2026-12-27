---
title: The evidence of a signed kill
status: active
sourceFile: internal/identity/webauthn/kill_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-26T18:23:00.290Z'
id: TEST-identity-kill-evidence
type: test
---
Signs a kill with the software passkey and verifies the evidence for it, and for a kill or a signature changed in each part.