---
title: Table tests of OwnerActor, and of who revokes and closes a fief
status: active
sourceFile: internal/fiefs/owner_test.go
verification_scope: unit
origin:
  kind: agent
  ref: D-235, D-236, D-239, D-246, D-247, D-249, D-265 and D-267 to D-274 in docs/DESIGN.md as c35f7ad2 adopts them, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T14:16:35.125Z'
id: TEST-fiefs-owner
type: test
---
Checks that only a session's ID names the owner and that a revoke and a close without them are refused.