---
title: A review outlives its wake and is never written over
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T17:07:27.000Z'
id: SCEN-orchestration-review-kept
type: scenario
---
Given a wake in which the agent wrote a review
When another one is stored for the wake, or the review is changed or deleted, or the wake is forgotten
Then the first review stays as it was written.