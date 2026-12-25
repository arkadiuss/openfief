---
title: A revocation doesn't wait for a reconcile that hangs
status: active
origin:
  kind: agent
  ref: The security review's findings H-1 to H-4, 2026-12-25
  recorded_at: '2026-12-25T04:20:41.499Z'
id: SCEN-identity-model-write-wait
type: scenario
---
Given a reconcile that reads a locked table or a database that vanished, when the owner revokes a grant, then the revocation ends with its own deadline, and the reconcile within a minute.