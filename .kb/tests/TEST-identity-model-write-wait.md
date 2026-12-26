---
title: A write to SpiceDB ends with its caller while a reconcile hangs
status: active
sourceFile: internal/identity/spicedb/converge_test.go
verification_scope: unit
origin:
  kind: agent
  ref: The security review's findings H-1 to H-4, 2026-12-25
  recorded_at: '2026-12-25T04:20:41.440Z'
id: TEST-identity-model-write-wait
type: test
---
Over an in-memory SpiceDB, with a reconcile whose read of the tables hangs: a revocation, a grant, a placement and another reconcile each end with their own deadline, and a revocation succeeds once the hanging one has ended.