---
title: The ApprovalService gives the page the bytes that are signed, and refuses another content and another caller
status: active
sourceFile: internal/identity/connectapi/approvals_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T18:35:54.525Z'
id: TEST-identity-approval-connectapi
type: test
---
Over Connect and a store in memory: a request arrives with its exact content and hash, and without its evidence; a hash of another content, a decided or unknown request, no passkey on the host and a ceremony never begun each have their code; a caller the port refuses gets nothing, even with the owner's session.