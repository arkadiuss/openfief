---
title: Fiefs reach the authorization model with their changes and are repaired both ways
status: active
sourceFile: cmd/core/fiefsync_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The coordinator session's brief on joining the fiefs' parts, 2026-12-26
  recorded_at: '2026-12-26T04:48:21.000Z'
id: TEST-core-fief-projection
type: test
---
Under task test:pg, over the real stores and an in-memory SpiceDB: a fief proposed, rejected, withdrawn, expired, approved, sent back to proposed by a kill or a removed passkey, approved again and revoked; a missing and a left-over fief repaired; a job enqueued only with its change; and the loop that tries again after a failure and logs it once. The core's own parts, in fieffollow_test.go: a fief approved only while its agent's install is known, activated only while agents are on and then written to SpiceDB by its job, one repaired whose job never ran, and nothing enqueued with the policy.