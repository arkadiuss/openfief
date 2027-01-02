---
title: Every RPC of the owner alone refuses every other caller
status: active
sourceFile: cmd/core/ownersweep_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'The review of alpha.4 asked for a sweep: every RPC of the owner alone refuses every other caller'
  recorded_at: '2027-01-01T20:29:07.000Z'
id: TEST-identity-owner-only-sweep
type: test
---
Every RPC of the contracts is listed as the owner's alone or as one that others call too, and one in neither list fails. Each of the owner's is called as a viewer, a script token as the session and as the caller, a view plugin without a session, an agent and nobody, on a core with trading on: all are refused as unauthenticated or without permission, and the owner's same call gets further.