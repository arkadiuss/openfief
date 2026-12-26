---
title: A reconcile neither removes a grant given meanwhile nor writes back one that ended, and an account's last move stays
status: active
sourceFile: internal/identity/spicedb/converge_test.go
verification_scope: unit
origin:
  kind: agent
  ref: The security review's findings G-2 to G-5 and the race of placements, 2026-12-25
  recorded_at: '2026-12-25T02:53:12.260Z'
id: TEST-identity-reconcile-at-once
type: test
---
Over an in-memory SpiceDB, with a Syncer for each process: a grant that another process stores and writes between a reconcile's two reads, or between those and its write, is never deleted; of two reconciles, or two moves of an account, or a move and a removal, whose writes cross, the newer data stays, whichever write lands last; a write that failed is an error and the next reconcile makes it; a table that changes during every write is an error; and a reconcile with nothing to write loads the grants once.