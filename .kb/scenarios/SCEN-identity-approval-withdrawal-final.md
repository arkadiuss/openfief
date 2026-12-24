---
title: A withdrawal meets an approval being finished
status: active
origin:
  kind: agent
  ref: Independent review of the approvals at 7d5000fb and the coordinator session's brief for its findings, 2026-12-23
  recorded_at: '2026-12-23T19:47:57.340Z'
id: SCEN-identity-approval-withdrawal-final
type: scenario
---
Given an approval stored and about to commit, when the consumer withdraws it, then the withdrawal waits and ends it, and it can't be used; it never reports that nothing was left while the approval is in force.