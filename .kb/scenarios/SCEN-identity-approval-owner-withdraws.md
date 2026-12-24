---
title: The owner takes back an approval that wasn't used
status: active
origin:
  kind: agent
  ref: Independent review of the approvals at 7d5000fb and the coordinator session's brief for its findings, 2026-12-23
  recorded_at: '2026-12-23T20:29:53.238Z'
id: SCEN-identity-approval-owner-withdraws
type: scenario
---
Given an approval the owner gave and nothing used yet, when they withdraw it, or sign out everywhere and ask for that, then it can't be used and the context that asked lets go of what it held in the same transaction. Given a use at the same moment, then either the change is made and the approval stands, or it is withdrawn and no change is made.