---
title: Given a change of an agent's intent, when its event is published, then it says whether it is the owner's answer
status: active
origin:
  kind: agent
  ref: D-260, row "Approval decided", with the coordinator session's brief on what counts as the owner's answer, 2027-01-02
  recorded_at: '2027-01-02T02:12:39.000Z'
id: SCEN-execution-owners-answer
type: scenario
---
Given an intent of the agent's that is approved, also when the rules then refuse it, denied, or marked as placed by hand, when the events are published, then they say it is the owner's answer and the agent is woken. Given it ends by a lower mode, a revocation, a kill, an expired request, a cancel or a settling, and given the owner's own sale, then they say no answer.