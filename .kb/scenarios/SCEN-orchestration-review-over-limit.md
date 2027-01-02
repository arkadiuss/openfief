---
title: An agent writes a review over a limit
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T16:49:26.000Z'
id: SCEN-orchestration-review-over-limit
type: scenario
---
Given a review with a text longer than its limit
When it is checked
Then it is refused with a text that says which part is over, and quotes none of it.