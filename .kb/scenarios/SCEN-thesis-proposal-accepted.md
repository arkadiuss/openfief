---
title: The owner accepts the thesis an agent proposed
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-301, with the coordinator session's brief on proposed theses, 2027-01-02
  recorded_at: '2027-01-02T12:38:20.000Z'
id: SCEN-thesis-proposal-accepted
type: scenario
---
Given a review that proposes a thesis under the latest version
When the owner accepts it in an owner session
Then it is the thesis's next version and every fief on the thesis follows it
And accepting it again changes nothing
And no agent, viewer, demo session or script token can make this call