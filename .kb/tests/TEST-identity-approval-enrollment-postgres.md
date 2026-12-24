---
title: A new passkey, approvals and removals together
status: active
sourceFile: internal/identity/postgres/approvalenrollment_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-24T00:06:25.461Z'
id: TEST-identity-approval-enrollment-postgres
type: test
---
Under task test:pg: a passkey added with a signature is announced and approves; removed, it takes its unused approval along, the first passkey's approval stays, and so does the notice. An enrollment or a link finished while every session is being signed out waits for that and stores nothing.