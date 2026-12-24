---
title: A taker that hangs is cut off
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-23T23:41:44.973Z'
id: SCEN-identity-approval-taker-limit
type: scenario
---
Given an approval the owner just signed and a context that hangs as it takes it, when its time is over, then the approval isn't taken, nothing the context wrote stays, whatever it says later, and the passkey that signed can be removed.