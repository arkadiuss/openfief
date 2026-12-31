---
title: The demo before and after its agent is switched on
status: active
origin:
  kind: agent
  ref: Author decisions D-300, D-307, D-256, D-184 and D-17 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T16:25:30.000Z'
id: SCEN-demo-agent-layer-off
type: scenario
---
Given the committed manifests, when the live demo is built, then it has no part of the agent's layer. When the demo is built with the layer, then the loader runs before the history, one digest names the agent's image everywhere, and only the history's container can reach the API server, to read the agent's Plugin.