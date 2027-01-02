---
title: An agent proposes a new text of its thesis
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-301, with the coordinator session's brief on proposed theses, 2027-01-02
  recorded_at: '2027-01-02T09:32:54.000Z'
id: SCEN-orchestration-thesis-proposal
type: scenario
---
Given a fief's agent in an open wake
When it writes a review with a whole proposed thesis and why
Then the review is stored with the proposal and handed back with it
And the thesis has the versions it had
And a proposal outside a thesis's parts or limits is refused with the whole review