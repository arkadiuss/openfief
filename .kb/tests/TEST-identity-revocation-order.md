---
title: The challenge of a revocation
status: active
sourceFile: internal/identity/revocation_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-239 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's revoke, 2026-12-27
  recorded_at: '2026-12-27T08:54:11.674Z'
id: TEST-identity-revocation-order
type: test
---
Changes each part of a revocation and compares the challenges, and asks for one of an incomplete revocation.