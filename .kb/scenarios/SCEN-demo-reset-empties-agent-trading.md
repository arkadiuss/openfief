---
title: Given a demo that a core served and agents traded on, when it is reset, then the core's schemas are there and empty
status: active
origin:
  kind: agent
  ref: Author decisions D-161 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T14:36:18.000Z'
id: SCEN-demo-reset-empties-agent-trading
type: scenario
---
Given a demo with the core's schemas, when it is reset, then each is created again and holds nothing of the demo before, neither its audit log nor the owner's passkey. Given a load that isn't a reset, then they stay as they were. Given a demo without them, when it is reset, then none is created. Given a new schema in the code, then it is either dropped by a reset or kept for a written reason.