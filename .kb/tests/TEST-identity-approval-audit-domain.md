---
title: Each step of an approval has its audit action, which names the approval and nothing else but the passkey
status: active
sourceFile: internal/identity/auditapproval_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:32:34.432Z'
id: TEST-identity-approval-audit-domain
type: test
---
Pure: every state has an action of its own; an entry names the approval alone, one approved names the passkey too, and only a refused approval may be entered as refused; no other text is a state.