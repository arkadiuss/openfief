---
title: A visitor's session ends with the demo
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-68
  recorded_at: '2027-01-02T04:53:57.000Z'
id: SCEN-identity-demo-session-ends
type: scenario
---
Given a visitor signed in on a demo, when demo sessions are switched off or the demo marker is gone, then the next use of the session is refused, whatever --authz is.