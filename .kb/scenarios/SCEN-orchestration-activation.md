---
title: Given a fief that becomes active, when its agent may be woken, then it wakes once, at once and outside the cap, and never when a kill came first
status: active
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260 as approved on 2026-12-25, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the wake of a fief that becomes active, 2026-12-25
  recorded_at: '2026-12-25T11:52:05.000Z'
id: SCEN-orchestration-activation
type: scenario
---
Given a cap of none, when a fief becomes active, then its agent wakes at once, and the same event delivered again wakes nobody. Given a kill that the owner cleared, when the fief becomes active again, then its agent wakes once more. Given a kill before the wake has started, when the kill is cleared and the fief approved again with no such event, then nobody was woken.