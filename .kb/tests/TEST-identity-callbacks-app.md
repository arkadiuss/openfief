---
title: The bound over takers' and enders' calls
status: active
sourceFile: internal/identity/app/callbacks_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T03:51:11.714Z'
id: TEST-identity-callbacks-app
type: test
---
Counts the calls that run at once while the owner decides many requests and the job lets go of others, and checks that a kind whose calls hang leaves room for another kind's.