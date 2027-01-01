---
title: Given a change of an agent's intent, when its event is published, then it says whether it is the owner's answer
status: active
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": typed kinds for the events'
  recorded_at: '2027-01-01T22:58:45.000Z'
id: SCEN-execution-owners-answer
type: scenario
---
Given an intent of the agent's that is approved, denied, ended by a lower mode, placed or cancelled by hand, or settled on the owner's word, and given the owner's own sale, when the events are published, then each says whether it is the owner's answer.