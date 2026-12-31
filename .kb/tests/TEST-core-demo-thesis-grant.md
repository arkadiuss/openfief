---
title: A demo's visitors read theses only by their grant
status: active
sourceFile: cmd/core/thesisaccess_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-297 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's thesis grant, 2026-12-30
  recorded_at: '2026-12-31T11:34:26.000Z'
id: TEST-core-demo-thesis-grant
type: test
---
In the core's own wiring over PostgreSQL: without the demo marker the grant is refused and a stored one reaches the model as nothing; with the marker it is in the model at once, stays through a sweep and a reconcile, and is gone from the model at once when it ends. Under task test:authz every demo session reads the theses and reviews of the granted account and no other's, and changes nothing.