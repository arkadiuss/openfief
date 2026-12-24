---
title: A passkey removed against a use, and against an approval being finished
status: active
sourceFile: internal/identity/postgres/approvalpasskey_test.go
verification_scope: integration
origin:
  kind: agent
  ref: design-decisions:D-276, docs/DESIGN.md at 9c839c5b, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T21:21:55.404Z'
id: TEST-identity-approval-passkey-postgres
type: test
---
Under task test:pg: a consumer uses an approval as the passkey that signed it is removed, each first once, so either the change is made and the approval stands or it is withdrawn and no change is made; and a removal that meets an approval about to commit waits and takes it back.