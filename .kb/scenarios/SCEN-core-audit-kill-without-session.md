---
title: A kill comes from what is no session
status: active
origin:
  kind: agent
  ref: Coordinator session's brief of small corrections after a review of the order gateway, 2026-12-25
  recorded_at: '2026-12-25T07:48:50.707Z'
id: SCEN-core-audit-kill-without-session
type: scenario
---
Given a kill asked for with a text that is no session's ID
When it is recorded
Then it stands
And its audit entry names the core.