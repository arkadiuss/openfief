---
title: Signing a kill in an owner session
status: active
sourceFile: internal/identity/app/killsignature_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-26T18:23:01.710Z'
id: TEST-identity-kill-signature
type: test
---
Begins and hands in kills over an in-memory store, as the owner, a viewer and a demo visitor, with each thing that refuses a signature, and with a store that fails.