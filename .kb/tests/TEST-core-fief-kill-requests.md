---
title: A kill ends the requests about its fiefs
status: active
sourceFile: cmd/core/fiefkillrequests_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief on what a kill and a sign-out end, 2026-12-25
  recorded_at: '2026-12-25T16:34:39.989Z'
id: TEST-core-fief-kill-requests
type: test
---
On PostgreSQL, with real passkey ceremonies over a virtual authenticator: a request of each kind about a fief, a kill of each scope before the signature arrives, a fief out of reach, a request to clear another kill, and a request that can't be ended at once, and a request to approve an order.