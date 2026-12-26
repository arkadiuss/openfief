---
title: Given somebody else's object has a plugin's name, when the plugin is installed, then it doesn't run and says why
status: active
origin:
  kind: agent
  ref: Author decisions D-27, D-59 and D-261 in section 4 of docs/DESIGN.md, with the review of the fix for a replaced plugin's token, relayed by the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T17:15:34.000Z'
id: SCEN-operator-name-taken
type: scenario
---
Given a ServiceAccount or a Deployment without the operator's labels has the name the operator would give a plugin's, when the plugin is installed or stopped, then the object stays as it is, nothing of the plugin runs, and its status names the object. Given that object is gone, then the plugin runs within a minute.