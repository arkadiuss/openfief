---
title: CreateEnrollmentLink and InviteViewer in a fresh session fail closed over Connect
status: active
sourceFile: internal/identity/connectapi/enrollment_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-183 as reworded in docs/DESIGN.md (2fed043f), with the coordinator session's brief for the enrolment signature, 2026-12-23
  recorded_at: '2026-12-23T20:33:13.851Z'
id: TEST-identity-enrollment-connectapi
type: test
---
Calls the AuthService's old RPCs with a session fresh from its sign-in, a viewer's and none, and checks the codes, the message to update the UI and that no link is stored.