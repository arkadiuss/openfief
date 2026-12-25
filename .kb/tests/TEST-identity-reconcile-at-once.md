---
title: A reconcile neither removes a grant given meanwhile nor writes back one that ended
status: active
sourceFile: internal/identity/spicedb/converge_test.go
verification_scope: unit
origin:
  kind: agent
  ref: The security review's finding on grants changed at once, 2026-12-24
  recorded_at: '2026-12-25T01:17:00.505Z'
id: TEST-identity-reconcile-at-once
type: test
---
Over an in-memory SpiceDB, with a Syncer for each process: a grant that another process stores and writes between a reconcile's two reads, or between those and its write, is never deleted; of two reconciles whose writes cross, the newer data stays, for a grant that ended and one given again, whichever write lands last; a write that failed is an error and the next reconcile makes it; and a reconcile with nothing to write loads the grants once.