---
title: A passkey that goes takes back the approvals it signed that weren't used
status: active
sourceFile: internal/identity/app/approvalpasskey_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-23T22:34:28.657Z'
id: TEST-identity-approval-passkey-app
type: test
---
Over an in-memory store: a removal withdraws the unused approvals of that passkey alone, as the owner, also when the context can't let go, which it does later; a used one stands and all evidence still verifies; a passkey disabled with its person does the same; and enrolling another passkey ends no approval.