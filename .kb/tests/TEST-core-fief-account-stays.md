---
title: An account an approved fief named stays
status: active
sourceFile: cmd/core/fiefdeletion_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The security review's findings on the agents' rights, 2026-12-25
  recorded_at: '2026-12-25T17:43:23.484Z'
id: TEST-core-fief-account-stays
type: test
---
Under task test:pg, as the core wires the owner's account entries: an account goes while a fief that names it is only proposed, stays once one was approved, also when that is over, and no fief is approved on it while it is being deleted.