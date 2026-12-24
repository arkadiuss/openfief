---
title: A context that asks without end doesn't bury the others
status: active
origin:
  kind: agent
  ref: Independent review of the approvals at 7d5000fb and the coordinator session's brief for its findings, 2026-12-23
  recorded_at: '2026-12-23T20:29:54.901Z'
id: SCEN-identity-approval-requests-bounded
type: scenario
---
Given a kind with as many pending requests as it may have, when its context asks for one more, then it is refused; when it asks anew for a subject that has one pending, then the new one takes its place. Given more approvals than a page holds, then the list gives them in pages, without their content.