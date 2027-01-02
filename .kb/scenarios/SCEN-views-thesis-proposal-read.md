---
title: A reader of a review is given what it proposes
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-301, with the coordinator session's brief on proposed theses, 2027-01-02
  recorded_at: '2027-01-02T13:45:15.000Z'
id: SCEN-views-thesis-proposal-read
type: scenario
---
Given a review that proposes a thesis
When the owner or a holder of the thesis grant reads the wake
Then they are given the proposal and the version it was accepted as, if any
And a reader without the grant learns nothing of it