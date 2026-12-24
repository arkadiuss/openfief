---
title: The pause between tries of an owed end, and when it is overdue
status: active
sourceFile: internal/identity/approvalend_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-23T22:34:26.516Z'
id: TEST-identity-approval-owed-end-domain
type: test
---
The pause doubles from a minute to an hour and stays there, and an end owed for fifteen minutes is overdue.