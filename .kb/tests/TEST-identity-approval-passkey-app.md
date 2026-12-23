---
title: A passkey that goes takes back the approvals it signed that weren't used
status: active
sourceFile: internal/identity/app/approvalpasskey_test.go
verification_scope: unit
origin:
  kind: agent
  ref: design-decisions:D-276, docs/DESIGN.md at 9c839c5b, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T21:21:54.560Z'
id: TEST-identity-approval-passkey-app
type: test
---
Over an in-memory store: a removal withdraws the unused approvals of that passkey alone, as the owner, with the context letting go, or fails whole and keeps the passkey; a used one stands and all evidence still verifies; a passkey disabled with its person does the same; and enrolling another passkey ends no approval.