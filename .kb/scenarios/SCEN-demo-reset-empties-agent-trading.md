---
title: Given a demo that agents traded on, when it is reset, then the schemas of their trading are there and empty
status: active
origin:
  kind: agent
  ref: Author decisions D-18, D-68, D-161, D-233, D-260 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's findings of the reviews of the simulated broker and the wakes, 2026-12-25
  recorded_at: '2026-12-25T07:42:24.000Z'
id: SCEN-demo-reset-empties-agent-trading
type: scenario
---
Given a demo with the schemas of the fiefs, the order gateway, the simulated broker and the agents' wakes, when it is reset, then each is created again and holds nothing. Given a load that isn't a reset, then they stay as they were. Given a demo without them, when it is reset, then none is created. Given a new schema in the code, then it is either dropped by a reset or kept for a written reason.