---
title: Links and logins against a removal, on PostgreSQL
status: active
sourceFile: internal/identity/postgres/enrollmentlinks_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T05:22:20.308Z'
id: TEST-identity-unused-links-postgres
type: test
---
A link issued, a link used and a login finished at the moment the owner removes a passkey or signs out everywhere: the owner waits for each, ends the session it stored, and neither side waits for the other in a circle. A login or a link in use that can't commit gives up by itself within seconds.