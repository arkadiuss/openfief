---
title: A sleeve made under a deleted one's name inherits no grant
status: active
origin:
  kind: agent
  ref: The security review's findings H-1 to H-4, 2026-12-25
  recorded_at: '2026-12-25T04:20:41.742Z'
id: SCEN-identity-failed-grant-end
type: scenario
---
Given a sleeve, an account or a view plugin that was deleted while SpiceDB or the table failed, so that its grant is still in force, when the core repairs SpiceDB, then the grant is ended first and its relationship is not written again.