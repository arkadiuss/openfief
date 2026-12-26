---
title: Given a plugin was replaced under its name, when a token of the old one is shown, then it is refused
status: active
origin:
  kind: agent
  ref: Author decisions D-27, D-59 and D-261 in section 4 of docs/DESIGN.md, with the review of the fix for a replaced plugin's token, relayed by the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T17:15:34.000Z'
id: SCEN-operator-installed-again
type: scenario
---
Given a Plugin was deleted and another of its name was created before Kubernetes collected the first one's objects, when the operator reconciles it, then it deletes the old Deployment and ServiceAccount and creates new ones, and no token of the first passes a review any more, but for the seconds the API server remembers its answers, in which the core refuses it by when it was issued and logs that. Given the old ServiceAccount can't go yet, then the new plugin doesn't run.