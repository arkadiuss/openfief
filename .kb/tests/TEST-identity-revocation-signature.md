---
title: Signing a revocation in an owner session
status: active
sourceFile: internal/identity/app/revocationsignature_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-239 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's revoke, 2026-12-27
  recorded_at: '2026-12-27T08:54:13.433Z'
id: TEST-identity-revocation-signature
type: test
---
Begins and hands in revocations over an in-memory store, as the owner, a viewer and a demo visitor, with every signature that must be refused.