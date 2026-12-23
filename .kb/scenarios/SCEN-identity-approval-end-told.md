---
title: What was held for a request is let go of as it ends
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decision D-244, docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T20:00:12.990Z'
id: SCEN-identity-approval-end-told
type: scenario
---
Given a request for which the context that asked holds something, when it is denied, expires, is superseded or is withdrawn, then the context lets go of it in the transaction that ends the request; when the context fails, then neither happens, the request ends the next time, and past its expiry it can't be approved meanwhile. Given two replicas that end one expired request at once, or an approval given just before the expiry, then it ends one way, once.