---
title: No fief becomes active while agents are off
status: active
origin:
  kind: agent
  ref: Author decisions D-212, D-256, D-261, D-300 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's brief on releasing the agents, 2026-12-31, and the author's answer of 2026-12-31 that the demo's played history may turn on the switch and the Ask box's toggle stays the owner's
  recorded_at: '2026-12-31T19:36:13.000Z'
id: SCEN-fiefs-activation-needs-agents-on
type: scenario
---
Given an approved or a suspended fief, when it is activated or reactivated while the switch or the Agents toggle is off or can't be read, then it is refused with a reason and its state stays. Given a core that enforces no agent's permissions, when it is activated with both on, then the reason says so, and not that agents are off. Given an active fief, when the toggle is turned off, then the fief stays active.