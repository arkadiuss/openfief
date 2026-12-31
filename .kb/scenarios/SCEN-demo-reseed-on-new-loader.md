---
title: Another version of the demo's data reseeds the demo
status: active
origin:
  kind: agent
  ref: Author decisions D-161 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T14:36:18.000Z'
id: SCEN-demo-reseed-on-new-loader
type: scenario
---
Given a demo database marked with a version of the dataset and the agent's history, when a loader of another version runs without --reset-demo, then it empties the demo and loads the dataset again, and the marker names the loader's version. Given a new build of the same version, then the demo keeps its data, the owner's passkey and the settings. Given a database without the marker, then it is refused.