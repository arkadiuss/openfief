---
title: A review is entered in the audit log
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T17:28:07.000Z'
id: SCEN-identity-agent-review-audit
type: scenario
---
Given a fief's agent in its wake
When it writes its review
Then the audit log gets one entry that names the fief, the wake and the thesis version, and no word of the review.