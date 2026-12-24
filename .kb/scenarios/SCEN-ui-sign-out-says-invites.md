---
title: Invitations are left after signing out everywhere
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T08:24:27.981Z'
id: SCEN-ui-sign-out-says-invites
type: scenario
---
Given invitations of viewers that can still be used, when the owner signs out everywhere, then the page that opens lists each, by who it is for and when it ends, and says where to cancel them, without a link that opens one; when there are none, then it says nothing of them.