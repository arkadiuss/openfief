---
title: An approval is refused from its expiry on
status: active
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:23:45.605Z'
id: SCEN-identity-approval-expires
type: scenario
---
Given a request, and an approval not used yet, when the moment of their expiry comes, then neither can be approved, denied or used, whether or not anything marked them expired; until then they can. Given a consumer that names an earlier end than its kind's lifetime, then that end holds, and a kind with no lifetime needs one.