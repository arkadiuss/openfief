---
title: The rules and use cases of unused links
status: active
sourceFile: internal/identity/app/enrollmentlinks_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T02:06:26.360Z'
id: TEST-identity-unused-links
type: test
---
Table tests of which links end with a passkey or a sign-out, and the use cases over the in-memory store: what each way to shut someone out cancels, with its entries, all or nothing, and the owner's list and cancellation.