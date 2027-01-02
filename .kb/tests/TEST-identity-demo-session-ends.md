---
title: A demo visitor's session is refused once the demo is off
status: active
sourceFile: cmd/core/demosessionend_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-68
  recorded_at: '2027-01-02T04:53:57.000Z'
id: TEST-identity-demo-session-ends
type: test
---
On a disposable PostgreSQL, signs a visitor in on a demo, starts the core again without demo sessions over the same database under --authz=policy and under spicedb, and reads the read API with the visitor's session: 401.