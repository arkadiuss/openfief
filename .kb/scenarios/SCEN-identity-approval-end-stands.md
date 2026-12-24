---
title: A context that can't let go keeps no approval in force
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-23T22:34:31.111Z'
id: SCEN-identity-approval-end-stands
type: scenario
---
Given an approval for which the context that asked holds something, and a context that fails, panics, hangs, breaks its transaction or is no longer served, when the owner denies or withdraws the approval, signs out everywhere taking approvals back, or removes the passkey that signed it, then the end is stored and nothing can approve or use it, nothing the context wrote stays, and the context is asked again, less and less often, until it lets go, once.