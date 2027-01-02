---
title: The demo's two conditions are asked at each use of a demo session
status: active
sourceFile: internal/identity/app/auth_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-68
  recorded_at: '2027-01-02T04:53:57.000Z'
id: TEST-identity-app-demo-session-ends
type: test
---
With demo sessions off, without the marker, and without either, a session issued on the demo is refused by the read API's authentication and by WhoAmI.