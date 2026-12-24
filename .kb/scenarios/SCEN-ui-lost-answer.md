---
title: The connection breaks as the owner approves
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the approvals page, 2026-12-24
  recorded_at: '2026-12-24T12:59:19.784Z'
id: SCEN-ui-lost-answer
type: scenario
---
Given a request that waits, when the owner approves, denies or takes back and no answer comes, then the request's page opens again, says that nobody knows yet whether it counts, and shows what the core says now.