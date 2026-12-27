---
title: The owner revokes a fief with their passkey on PostgreSQL
status: active
sourceFile: cmd/core/fiefrevoking_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-239 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's revoke, 2026-12-27
  recorded_at: '2026-12-27T08:54:14.388Z'
id: TEST-core-owner-revokes
type: test
---
Has an owner with a software passkey sign the revoking of a fief whose order is open at the simulated broker, and verifies the kept signature.