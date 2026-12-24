---
title: Invitations are left after signing out everywhere
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T07:00:26.204Z'
id: SCEN-ui-sign-out-says-invites
type: scenario
---
Given invitations of viewers that can still be used, when the owner signs out everywhere, then the page that opens says that they are left and where to cancel them; when there are none, then it says nothing of them.