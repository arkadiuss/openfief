---
title: A late placement puts back no agent
status: active
sourceFile: internal/identity/spicedb/fiefs_test.go
verification_scope: unit
origin:
  kind: agent
  ref: The security review's finding on placing a fief, 2026-12-24
  recorded_at: '2026-12-25T13:27:44.786Z'
id: TEST-identity-fief-placed-late
type: test
---
Over an in-memory SpiceDB: a fief ended by another process after this one read it, and before its write, has no agent once the placement is done, and one fief's links are never written for another.