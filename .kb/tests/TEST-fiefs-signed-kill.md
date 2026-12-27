---
title: Signed kills and what a log shows of them
status: active
sourceFile: internal/fiefs/app/signedkills_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-26T18:22:57.652Z'
id: TEST-fiefs-signed-kill
type: test
---
Leaves out each part of a signature, and prints a signed kill as text, JSON and through both log handlers.