---
title: A passkey removed while a consumer hangs
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T03:51:12.502Z'
id: SCEN-identity-shut-out-waits-for-none
type: scenario
---
Given an approval that a consumer is using, and hangs in the middle of its change. The owner removes the passkey that signed it, or signs out everywhere and takes the approvals back, and either goes through at once. When the consumer goes on, its change does not commit, and the approval is withdrawn. The same holds for a taker that hangs as the owner approves.