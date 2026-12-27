---
title: Which change of a fief needs a signed revocation
status: active
sourceFile: internal/fiefs/app/signedrevocations_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-239 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's revoke, 2026-12-27
  recorded_at: '2026-12-27T08:54:10.727Z'
id: TEST-fiefs-signed-revocation
type: test
---
Hands a store changes that revoke with a whole signature, a part of one, another fief's and none, and changes that don't revoke.