---
title: A demo's visitors read one account's theses
status: active
origin:
  kind: agent
  ref: Author decisions D-297 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's thesis grant, 2026-12-30
  recorded_at: '2026-12-31T11:34:26.000Z'
id: SCEN-identity-demo-thesis-grant
type: scenario
---
Given a demo and a thesis grant of an account to its visitors, when any demo session asks, then it reads the versions that fiefs on that account follow or followed and their agents' reviews, none of another account's, and changes nothing. When the grant ends, then no demo session reads them. Given a database without the demo marker, when the grant is asked for, then it is refused, and one that is stored all the same gives nothing.