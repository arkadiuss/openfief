---
title: No fief becomes active while agents are off
status: active
origin:
  kind: agent
  ref: The coordinator session's brief on wiring the agents' rights, 2026-12-24
  recorded_at: '2026-12-25T13:28:26.157Z'
id: SCEN-fiefs-activation-needs-agents-on
type: scenario
---
Given an approved or a suspended fief, when it is activated or reactivated while the switch or the Agents toggle is off or can't be read, then it is refused with a reason and its state stays. Given an active fief, when the toggle is turned off, then the fief stays active.