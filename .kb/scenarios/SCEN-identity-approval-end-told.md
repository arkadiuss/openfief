---
title: What was held for a request is let go of once, however it ends
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-23T22:34:30.282Z'
id: SCEN-identity-approval-end-told
type: scenario
---
Given a request for which the context that asked holds something, when it is denied, expires, is superseded or is withdrawn, then the context lets go of it once. Given two replicas that end one expired request at once, or an approval given just before the expiry, then it ends one way, once.